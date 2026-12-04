package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"subtrack/internal/domain"
	"subtrack/pkg/token"
	"subtrack/pkg/validate"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxAttempts     = 15
	attemptWindow   = 5 * time.Minute
	maxNameRunes    = 80
	unavailable     = "unavailable-account"
	verifyTTL       = 15 * time.Minute
	resendCooldown  = 60 * time.Second
	maxCodeTries    = 5
	codeMod         = 1_000_000
	challengePrefix = "auth:verify:"
)

var codeRE = regexp.MustCompile(`^[0-9]{6}$`)

type Repository interface {
	IDByToken(ctx context.Context, tokenHash string) (int64, error)
	LoginExists(ctx context.Context, login string) (bool, error)
	Create(ctx context.Context, reg domain.Registration, passHash, tokenHash string, ttlDays int) (int64, error)
	AuthUserByLogin(ctx context.Context, login string) (domain.AuthUser, error)
	RotateToken(ctx context.Context, id int64, passHash, tokenHash string, ttlDays int) (bool, error)
	VerifyAndRotateToken(ctx context.Context, id int64, tokenHash string, ttlDays int) error
	ClearToken(ctx context.Context, id int64, tokenHash string) error
}

type RateLimiter interface {
	Hit(ctx context.Context, key string, window time.Duration) (int, error)
	Reset(ctx context.Context, key string) error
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

type authChallenge struct {
	Kind         string `json:"kind"`
	UserID       int64  `json:"userId,omitempty"`
	Name         string `json:"name"`
	Login        string `json:"login"`
	Email        string `json:"email"`
	PassHash     string `json:"passHash,omitempty"`
	CodeHash     string `json:"codeHash"`
	Attempts     int    `json:"attempts"`
	NextResendAt int64  `json:"nextResendAt"`
	ExpiresAt    int64  `json:"expiresAt"`
}

type Service struct {
	repo      Repository
	limiter   RateLimiter
	store     ChallengeStore
	mailer    CodeMailer
	ttlDays   int
	dummyHash []byte
}

func NewService(repo Repository, limiter RateLimiter, store ChallengeStore, mailer CodeMailer, ttlDays int) (*Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte(unavailable), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("init dummy hash: %w", err)
	}
	return &Service{
		repo:      repo,
		limiter:   limiter,
		store:     store,
		mailer:    mailer,
		ttlDays:   ttlDays,
		dummyHash: dummy,
	}, nil
}

func (s *Service) Register(ctx context.Context, ip string, in domain.Registration) (domain.AuthChallenge, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)

	if !validate.Login(in.Login) {
		return domain.AuthChallenge{}, domain.NewFieldError("login", "От 3 до 80 допустимых символов")
	}
	if validate.PasswordTooLong(in.Password) {
		return domain.AuthChallenge{}, domain.NewFieldError("password", "Пароль должен содержать до 72 байт")
	}
	if _, err := s.throttle(ctx, "auth:"+token.Hash(in.Login)+":"+ip); err != nil {
		return domain.AuthChallenge{}, err
	}
	switch {
	case in.Name == "" || len([]rune(in.Name)) > maxNameRunes:
		return domain.AuthChallenge{}, domain.NewFieldError("name", "Укажите имя (до 80 символов)")
	case !validate.Email(in.Email):
		return domain.AuthChallenge{}, domain.NewFieldError("email", "Некорректный адрес почты")
	case !validate.Password(in.Password):
		return domain.AuthChallenge{}, domain.NewFieldError("password", "Пароль должен содержать от 8 символов и до 72 байт")
	}

	exists, err := s.repo.LoginExists(ctx, in.Login)
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	if exists {
		return domain.AuthChallenge{}, domain.ErrLoginTaken
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("hash password: %w", err)
	}

	return s.startChallenge(ctx, authChallenge{
		Kind:     "register",
		Name:     in.Name,
		Login:    in.Login,
		Email:    in.Email,
		PassHash: string(passHash),
	})
}

func (s *Service) Login(ctx context.Context, ip string, in domain.Credentials) (domain.AuthResult, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))

	if !validate.Login(in.Login) {
		return domain.AuthResult{}, domain.NewFieldError("login", "От 3 до 80 допустимых символов")
	}
	if validate.PasswordTooLong(in.Password) {
		return domain.AuthResult{}, domain.NewFieldError("password", "Пароль должен содержать до 72 байт")
	}
	key, err := s.throttle(ctx, "auth:"+token.Hash(in.Login)+":"+ip)
	if err != nil {
		return domain.AuthResult{}, err
	}

	u, err := s.repo.AuthUserByLogin(ctx, in.Login)
	if errors.Is(err, domain.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return domain.AuthResult{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.AuthResult{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PassHash), []byte(in.Password)) != nil {
		return domain.AuthResult{}, domain.ErrInvalidCredentials
	}

	if !u.EmailVerified {
		ch, err := s.startChallenge(ctx, authChallenge{
			Kind:   "login",
			UserID: u.ID,
			Name:   u.Name,
			Login:  u.Login,
			Email:  u.Email,
		})
		if err != nil {
			return domain.AuthResult{}, err
		}
		return domain.AuthResult{Challenge: &ch}, nil
	}

	raw, hash, err := token.New()
	if err != nil {
		return domain.AuthResult{}, err
	}
	rotated, err := s.repo.RotateToken(ctx, u.ID, u.PassHash, hash, s.ttlDays)
	if err != nil {
		return domain.AuthResult{}, err
	}
	if !rotated {
		return domain.AuthResult{}, domain.ErrConflict
	}

	_ = s.limiter.Reset(ctx, key)
	return domain.AuthResult{Session: &domain.Session{UserID: u.ID, Token: raw}}, nil
}

func (s *Service) VerifyEmail(ctx context.Context, ip string, in domain.EmailVerification) (domain.Session, error) {
	code := strings.TrimSpace(in.Code)
	if !codeRE.MatchString(code) {
		return domain.Session{}, domain.NewFieldError("code", "Введите 6-значный код")
	}
	if _, err := s.throttle(ctx, "verify:"+ip); err != nil {
		return domain.Session{}, err
	}

	key, cHash, ch, err := s.loadChallenge(ctx, in.ChallengeToken)
	if err != nil {
		return domain.Session{}, err
	}
	if err := s.checkChallengeCode(ctx, key, cHash, code, &ch); err != nil {
		return domain.Session{}, err
	}
	return s.completeChallenge(ctx, ip, key, ch)
}

func (s *Service) ResendCode(ctx context.Context, ip, challengeToken string) (domain.AuthChallenge, error) {
	if _, err := s.throttle(ctx, "resend:"+ip); err != nil {
		return domain.AuthChallenge{}, err
	}
	if !s.mailer.Configured() {
		return domain.AuthChallenge{}, domain.ErrUnavailable
	}

	key, cHash, ch, err := s.loadChallenge(ctx, challengeToken)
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
		return domain.AuthChallenge{}, fmt.Errorf("marshal challenge: %w", err)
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

func (s *Service) loadChallenge(ctx context.Context, challengeToken string) (string, string, authChallenge, error) {
	var ch authChallenge
	if len(challengeToken) != 64 {
		return "", "", ch, domain.ErrCodeExpired
	}

	cHash := token.Hash(challengeToken)
	key := challengePrefix + cHash
	rawJSON, err := s.store.Get(ctx, key)
	if errors.Is(err, domain.ErrNotFound) {
		return "", "", ch, domain.ErrCodeExpired
	}
	if err != nil {
		return "", "", ch, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if err := json.Unmarshal(rawJSON, &ch); err != nil {
		_ = s.store.Delete(ctx, key)
		return "", "", ch, domain.ErrCodeExpired
	}
	if ch.Attempts >= maxCodeTries {
		_ = s.store.Delete(ctx, key)
		return "", "", ch, domain.ErrTooManyRequests
	}
	return key, cHash, ch, nil
}

func (s *Service) checkChallengeCode(ctx context.Context, key, cHash, code string, ch *authChallenge) error {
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

func (s *Service) completeChallenge(ctx context.Context, ip, key string, ch authChallenge) (domain.Session, error) {
	rawSession, sessionHash, err := token.New()
	if err != nil {
		return domain.Session{}, err
	}

	var uid int64
	switch ch.Kind {
	case "register":
		uid, err = s.repo.Create(ctx, domain.Registration{
			Name: ch.Name, Login: ch.Login, Email: ch.Email,
		}, ch.PassHash, sessionHash, s.ttlDays)
		if err != nil {
			if errors.Is(err, domain.ErrLoginTaken) {
				_ = s.store.Delete(ctx, key)
			}
			return domain.Session{}, err
		}
	case "login":
		uid = ch.UserID
		if err := s.repo.VerifyAndRotateToken(ctx, uid, sessionHash, s.ttlDays); err != nil {
			return domain.Session{}, err
		}
	default:
		_ = s.store.Delete(ctx, key)
		return domain.Session{}, domain.ErrCodeExpired
	}

	_ = s.store.Delete(ctx, key)
	_ = s.limiter.Reset(ctx, "auth:"+token.Hash(ch.Login)+":"+ip)
	return domain.Session{UserID: uid, Token: rawSession}, nil
}

func (s *Service) Authenticate(ctx context.Context, raw string) (int64, error) {
	id, err := s.repo.IDByToken(ctx, token.Hash(raw))
	if errors.Is(err, domain.ErrNotFound) {
		return 0, domain.ErrSessionExpired
	}
	return id, err
}

func (s *Service) Logout(ctx context.Context, userID int64, raw string) error {
	return s.repo.ClearToken(ctx, userID, token.Hash(raw))
}

func (s *Service) startChallenge(ctx context.Context, ch authChallenge) (domain.AuthChallenge, error) {
	if !s.mailer.Configured() {
		return domain.AuthChallenge{}, domain.ErrUnavailable
	}
	rawChallenge, cHash, err := token.New()
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	code, err := generateCode()
	if err != nil {
		return domain.AuthChallenge{}, err
	}

	now := time.Now().Unix()
	ch.CodeHash = token.Hash(code + ":" + cHash)
	ch.NextResendAt = now + int64(resendCooldown.Seconds())
	ch.ExpiresAt = now + int64(verifyTTL.Seconds())

	b, err := json.Marshal(ch)
	if err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("marshal challenge: %w", err)
	}
	key := challengePrefix + cHash
	if err := s.store.Set(ctx, key, b, verifyTTL); err != nil {
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if err := s.mailer.SendVerificationCode(ctx, ch.Email, ch.Name, code, int(verifyTTL.Minutes())); err != nil {
		_ = s.store.Delete(ctx, key)
		return domain.AuthChallenge{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	return domain.AuthChallenge{
		ChallengeToken: rawChallenge,
		Email:          maskEmail(ch.Email),
		ExpiresIn:      int(verifyTTL.Seconds()),
		RetryAfter:     int(resendCooldown.Seconds()),
	}, nil
}

func (s *Service) throttle(ctx context.Context, key string) (string, error) {
	n, err := s.limiter.Hit(ctx, key, attemptWindow)
	if err != nil {
		return "", fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if n > maxAttempts {
		return "", domain.ErrTooManyRequests
	}
	return key, nil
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
