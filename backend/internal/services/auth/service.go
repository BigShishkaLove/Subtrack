package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"subtrack/internal/domain"
	"subtrack/pkg/token"
	"subtrack/pkg/validate"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxAttempts   = 15
	attemptWindow = 5 * time.Minute
	maxNameRunes  = 80
	unavailable   = "unavailable-account"
)

type Repository interface {
	IDByToken(ctx context.Context, tokenHash string) (int64, error)
	Create(ctx context.Context, reg domain.Registration, passHash, tokenHash string, ttlDays int) (int64, error)
	PasswordByLogin(ctx context.Context, login string) (int64, string, error)
	RotateToken(ctx context.Context, id int64, passHash, tokenHash string, ttlDays int) (bool, error)
	ClearToken(ctx context.Context, id int64, tokenHash string) error
}

type RateLimiter interface {
	Hit(ctx context.Context, key string, window time.Duration) (int, error)
	Reset(ctx context.Context, key string) error
}

type Service struct {
	repo      Repository
	limiter   RateLimiter
	ttlDays   int
	dummyHash []byte
}

func NewService(repo Repository, limiter RateLimiter, ttlDays int) (*Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte(unavailable), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("init dummy hash: %w", err)
	}
	return &Service{repo: repo, limiter: limiter, ttlDays: ttlDays, dummyHash: dummy}, nil
}

func (s *Service) Register(ctx context.Context, ip string, in domain.Registration) (domain.Session, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)

	if !validate.Login(in.Login) {
		return domain.Session{}, domain.NewFieldError("login", "От 3 до 80 допустимых символов")
	}
	if validate.PasswordTooLong(in.Password) {
		return domain.Session{}, domain.NewFieldError("password", "Пароль должен содержать до 72 байт")
	}
	key, err := s.throttle(ctx, in.Login, ip)
	if err != nil {
		return domain.Session{}, err
	}
	switch {
	case in.Name == "" || len([]rune(in.Name)) > maxNameRunes:
		return domain.Session{}, domain.NewFieldError("name", "Укажите имя (до 80 символов)")
	case !validate.Email(in.Email):
		return domain.Session{}, domain.NewFieldError("email", "Некорректный адрес почты")
	case !validate.Password(in.Password):
		return domain.Session{}, domain.NewFieldError("password", "Пароль должен содержать от 8 символов и до 72 байт")
	}

	raw, hash, err := token.New()
	if err != nil {
		return domain.Session{}, err
	}
	passHash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.Session{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := s.repo.Create(ctx, in, string(passHash), hash, s.ttlDays)
	if err != nil {
		return domain.Session{}, err
	}

	_ = s.limiter.Reset(ctx, key)
	return domain.Session{UserID: id, Token: raw}, nil
}

func (s *Service) Login(ctx context.Context, ip string, in domain.Credentials) (domain.Session, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))

	if !validate.Login(in.Login) {
		return domain.Session{}, domain.NewFieldError("login", "От 3 до 80 допустимых символов")
	}
	if validate.PasswordTooLong(in.Password) {
		return domain.Session{}, domain.NewFieldError("password", "Пароль должен содержать до 72 байт")
	}
	key, err := s.throttle(ctx, in.Login, ip)
	if err != nil {
		return domain.Session{}, err
	}

	raw, hash, err := token.New()
	if err != nil {
		return domain.Session{}, err
	}

	id, passHash, err := s.repo.PasswordByLogin(ctx, in.Login)
	if errors.Is(err, domain.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return domain.Session{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(passHash), []byte(in.Password)) != nil {
		return domain.Session{}, domain.ErrInvalidCredentials
	}

	rotated, err := s.repo.RotateToken(ctx, id, passHash, hash, s.ttlDays)
	if err != nil {
		return domain.Session{}, err
	}
	if !rotated {
		return domain.Session{}, domain.ErrConflict
	}

	_ = s.limiter.Reset(ctx, key)
	return domain.Session{UserID: id, Token: raw}, nil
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

func (s *Service) throttle(ctx context.Context, login, ip string) (string, error) {
	key := "auth:" + token.Hash(login) + ":" + ip

	n, err := s.limiter.Hit(ctx, key, attemptWindow)
	if err != nil {
		return "", fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	if n > maxAttempts {
		return "", domain.ErrTooManyRequests
	}
	return key, nil
}
