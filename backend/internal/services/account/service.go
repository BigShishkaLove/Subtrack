package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"subtrack/internal/domain"
	"subtrack/pkg/token"
	"subtrack/pkg/validate"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxNameRunes    = 80
	maxNotifyDays   = 30
	verifyTTL       = 15 * time.Minute
	resendCooldown  = 60 * time.Second
	attemptWindow   = 5 * time.Minute
	maxAttempts     = 10
	maxCodeTries    = 5
	codeMod         = 1_000_000
	emailPrefix     = "account:email:"
	rateLimitPrefix = "account:rl:"
)

var codeRE = regexp.MustCompile(`^[0-9]{6}$`)

type Repository interface {
	Account(ctx context.Context, id int64) (domain.Account, error)
	LockAccount(ctx context.Context, id int64) (domain.AccountLock, error)
	Update(ctx context.Context, id int64, a domain.Account, passHash, tokenHash string) error
	UpdateEmail(ctx context.Context, id int64, email string) error
}

type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type RateLimiter interface {
	Hit(ctx context.Context, key string, window time.Duration) (int, error)
}

type ChallengeStore interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type CodeMailer interface {
	Configured() bool
	SendVerificationCode(ctx context.Context, to, name, code string, ttlMinutes int) error
}

type emailChallenge struct {
	UserID       int64  `json:"userId"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	CodeHash     string `json:"codeHash"`
	Attempts     int    `json:"attempts"`
	NextResendAt int64  `json:"nextResendAt"`
	ExpiresAt    int64  `json:"expiresAt"`
}

type Service struct {
	repo    Repository
	tx      TxManager
	limiter RateLimiter
	store   ChallengeStore
	mailer  CodeMailer
}

func NewService(repo Repository, tx TxManager, limiter RateLimiter, store ChallengeStore, mailer CodeMailer) *Service {
	return &Service{repo: repo, tx: tx, limiter: limiter, store: store, mailer: mailer}
}

func (s *Service) Get(ctx context.Context, id int64) (domain.Account, error) {
	return s.repo.Account(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in domain.AccountUpdate) (*domain.Session, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)

	var session *domain.Session
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		cur, err := s.repo.LockAccount(ctx, id)
		if err != nil {
			return err
		}
		if in.Email == "" {
			in.Email = cur.Email
		}
		if !strings.EqualFold(in.Email, cur.Email) {
			return domain.NewFieldError("email", "Для смены почты подтвердите новый адрес кодом")
		}
		if err := validateAccount(in.Account, cur.HasTelegram); err != nil {
			return err
		}

		hash, raw, tokenHash, change, err := prepareCredentials(cur, in)
		if err != nil {
			return err
		}
		if err := s.repo.Update(ctx, id, in.Account, hash, tokenHash); err != nil {
			return err
		}
		if change {
			session = &domain.Session{UserID: id, Token: raw}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (s *Service) RequestEmailChange(ctx context.Context, id int64, newEmail string) (domain.AuthChallenge, error) {
	newEmail = strings.TrimSpace(newEmail)
	if !validate.Email(newEmail) {
		return domain.AuthChallenge{}, domain.NewFieldError("email", "Некорректный адрес почты")
	}
	if err := s.throttle(ctx, "req", id); err != nil {
		return domain.AuthChallenge{}, err
	}
	if !s.mailer.Configured() {
		return domain.AuthChallenge{}, domain.ErrUnavailable
	}

	acc, err := s.repo.Account(ctx, id)
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	if strings.EqualFold(newEmail, acc.Email) {
		return domain.AuthChallenge{}, domain.NewFieldError("email", "Этот адрес уже указан в профиле")
	}

	return s.startEmailChallenge(ctx, id, acc.Name, newEmail)
}

func (s *Service) ConfirmEmailChange(ctx context.Context, id int64, in domain.EmailVerification) (domain.Account, error) {
	code := strings.TrimSpace(in.Code)
	if !codeRE.MatchString(code) {
		return domain.Account{}, domain.NewFieldError("code", "Введите 6-значный код")
	}
	if err := s.throttle(ctx, "confirm", id); err != nil {
		return domain.Account{}, err
	}

	key, cHash, ch, err := s.loadEmailChallenge(ctx, id, in.ChallengeToken)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.checkEmailCode(ctx, key, cHash, code, &ch); err != nil {
		return domain.Account{}, err
	}
	if err := s.repo.UpdateEmail(ctx, id, ch.Email); err != nil {
		return domain.Account{}, err
	}
	_ = s.store.Delete(ctx, key)
	return s.repo.Account(ctx, id)
}

func (s *Service) ResendEmailChange(ctx context.Context, id int64, challengeToken string) (domain.AuthChallenge, error) {
	if err := s.throttle(ctx, "resend", id); err != nil {
		return domain.AuthChallenge{}, err
	}
	if !s.mailer.Configured() {
		return domain.AuthChallenge{}, domain.ErrUnavailable
	}

	key, cHash, ch, err := s.loadEmailChallenge(ctx, id, challengeToken)
	if err != nil {
		return domain.AuthChallenge{}, err
	}

	now := time.Now().Unix()
	if now < ch.NextResendAt {
		return domain.AuthChallenge{}, domain.ErrTooManyRequests
	}

	code, err := generateCode()
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	ch.CodeHash = token.Hash(code + ":" + cHash)
	ch.Attempts = 0
	ch.NextResendAt = now + int64(resendCooldown.Seconds())
	ch.ExpiresAt = now + int64(verifyTTL.Seconds())

	b, err := json.Marshal(ch)
	if err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("marshal email challenge: %w", err)
	}
	if err := s.store.Set(ctx, key, b, verifyTTL); err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if err := s.mailer.SendVerificationCode(ctx, ch.Email, ch.Name, code, int(verifyTTL.Minutes())); err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	return domain.AuthChallenge{
		ChallengeToken: challengeToken,
		Email:          maskEmail(ch.Email),
		ExpiresIn:      int(verifyTTL.Seconds()),
		RetryAfter:     int(resendCooldown.Seconds()),
	}, nil
}

func (s *Service) startEmailChallenge(ctx context.Context, id int64, name, email string) (domain.AuthChallenge, error) {
	raw, cHash, err := token.New()
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	code, err := generateCode()
	if err != nil {
		return domain.AuthChallenge{}, err
	}

	now := time.Now().Unix()
	ch := emailChallenge{
		UserID:       id,
		Name:         name,
		Email:        email,
		CodeHash:     token.Hash(code + ":" + cHash),
		NextResendAt: now + int64(resendCooldown.Seconds()),
		ExpiresAt:    now + int64(verifyTTL.Seconds()),
	}
	b, err := json.Marshal(ch)
	if err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("marshal email challenge: %w", err)
	}
	key := emailPrefix + cHash
	if err := s.store.Set(ctx, key, b, verifyTTL); err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if err := s.mailer.SendVerificationCode(ctx, email, name, code, int(verifyTTL.Minutes())); err != nil {
		_ = s.store.Delete(ctx, key)
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	return domain.AuthChallenge{
		ChallengeToken: raw,
		Email:          maskEmail(email),
		ExpiresIn:      int(verifyTTL.Seconds()),
		RetryAfter:     int(resendCooldown.Seconds()),
	}, nil
}

func (s *Service) loadEmailChallenge(ctx context.Context, id int64, challengeToken string) (string, string, emailChallenge, error) {
	var ch emailChallenge
	if len(challengeToken) != 64 {
		return "", "", ch, domain.ErrCodeExpired
	}
	cHash := token.Hash(challengeToken)
	key := emailPrefix + cHash
	rawJSON, err := s.store.Get(ctx, key)
	if errors.Is(err, domain.ErrNotFound) {
		return "", "", ch, domain.ErrCodeExpired
	}
	if err != nil {
		return "", "", ch, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if err := json.Unmarshal(rawJSON, &ch); err != nil || ch.UserID != id {
		return "", "", ch, domain.ErrCodeExpired
	}
	if ch.Attempts >= maxCodeTries {
		_ = s.store.Delete(ctx, key)
		return "", "", ch, domain.ErrTooManyRequests
	}
	return key, cHash, ch, nil
}

func (s *Service) checkEmailCode(ctx context.Context, key, cHash, code string, ch *emailChallenge) error {
	expected := token.Hash(code + ":" + cHash)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(ch.CodeHash)) == 1 {
		return nil
	}
	ch.Attempts++
	if ch.Attempts >= maxCodeTries {
		_ = s.store.Delete(ctx, key)
		return domain.NewFieldError("code", "Слишком много неверных попыток. Запросите новый код")
	}
	if b, err := json.Marshal(ch); err == nil {
		if rem := time.Until(time.Unix(ch.ExpiresAt, 0)); rem > 0 {
			_ = s.store.Set(ctx, key, b, rem)
		}
	}
	return domain.NewFieldError("code", "Неверный код подтверждения")
}

func (s *Service) throttle(ctx context.Context, action string, id int64) error {
	n, err := s.limiter.Hit(ctx, rateLimitPrefix+action+":"+strconv.FormatInt(id, 10), attemptWindow)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if n > maxAttempts {
		return domain.ErrTooManyRequests
	}
	return nil
}

func prepareCredentials(cur domain.AccountLock, in domain.AccountUpdate) (hash, raw, tokenHash string, change bool, err error) {
	hash = cur.PassHash
	change = cur.Login != in.Login || in.NewPassword != ""
	if !change {
		return hash, "", "", false, nil
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.CurrentPassword)) != nil {
		return "", "", "", false, domain.ErrWrongPassword
	}
	if in.NewPassword != "" {
		if !validate.Password(in.NewPassword) {
			return "", "", "", false, domain.NewFieldError("newPassword", "Пароль должен содержать от 8 символов и до 72 байт")
		}
		h, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return "", "", "", false, fmt.Errorf("hash password: %w", err)
		}
		hash = string(h)
	}
	raw, tokenHash, err = token.New()
	if err != nil {
		return "", "", "", false, err
	}
	return hash, raw, tokenHash, true, nil
}

func validateAccount(a domain.Account, hasTelegram bool) error {
	switch {
	case !validate.Login(a.Login):
		return domain.NewFieldError("login", "От 3 до 80 допустимых символов")
	case a.Name == "", len([]rune(a.Name)) > maxNameRunes:
		return domain.NewFieldError("name", "Укажите имя (до 80 символов)")
	case a.NotifyDays < 0, a.NotifyDays > maxNotifyDays:
		return domain.NewFieldError("days", "Допустимое значение: от 0 до 30")
	case (a.EmailOn || a.Email != "") && !validate.Email(a.Email):
		return domain.NewFieldError("email", "Некорректный адрес почты")
	case a.TelegramOn && !hasTelegram:
		return domain.NewFieldError("telegram", "Подключите Telegram через бота")
	case (a.WhatsappOn || a.Whatsapp != "") && !validate.WhatsApp(a.Whatsapp):
		return domain.NewFieldError("whatsapp", "Укажите номер с кодом страны")
	}
	return nil
}

func generateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(codeMod))
	if err != nil {
		return "", fmt.Errorf("generate verification code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func maskEmail(email string) string {
	local, domainPart, ok := strings.Cut(email, "@")
	if !ok {
		return email
	}
	r := []rune(local)
	prefix := string(r[:min(2, len(r))])
	return prefix + "***@" + domainPart
}
