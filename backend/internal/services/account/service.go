package account

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"subtrack/internal/domain"
	"subtrack/pkg/token"
	"subtrack/pkg/validate"
)

const (
	maxNameRunes  = 80
	maxNotifyDays = 30
)

type Repository interface {
	Account(ctx context.Context, id int64) (domain.Account, error)
	LockCredentials(ctx context.Context, id int64) (string, string, error)
	Update(ctx context.Context, id int64, a domain.Account, passHash, tokenHash string) error
}

type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repo Repository
	tx   TxManager
}

func NewService(repo Repository, tx TxManager) *Service {
	return &Service{repo: repo, tx: tx}
}

func (s *Service) Get(ctx context.Context, id int64) (domain.Account, error) {
	return s.repo.Account(ctx, id)
}

// Update сохраняет профиль. При смене логина или пароля требует текущий пароль
// и возвращает новую сессию (прежняя заменяется); иначе возвращает nil.
func (s *Service) Update(ctx context.Context, id int64, in domain.AccountUpdate) (*domain.Session, error) {
	in.Login = strings.ToLower(strings.TrimSpace(in.Login))
	in.Name = strings.TrimSpace(in.Name)

	if !validContacts(in.Account) {
		return nil, domain.Invalid("Проверьте контактные данные и срок уведомления")
	}

	var session *domain.Session
	err := s.tx.Do(ctx, func(ctx context.Context) error {
		oldLogin, hash, err := s.repo.LockCredentials(ctx, id)
		if err != nil {
			return err
		}

		change := oldLogin != in.Login || in.NewPassword != ""
		var raw, tokenHash string
		if change {
			if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.CurrentPassword)) != nil {
				return domain.Forbidden("Проверьте текущий пароль")
			}
			if in.NewPassword != "" {
				if !validate.Password(in.NewPassword) {
					return domain.Invalid("Пароль должен содержать от 8 символов и до 72 байт")
				}
				h, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
				if err != nil {
					return fmt.Errorf("hash password: %w", err)
				}
				hash = string(h)
			}
			if raw, tokenHash, err = token.New(); err != nil {
				return err
			}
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

func validContacts(a domain.Account) bool {
	switch {
	case !validate.Login(a.Login), a.Name == "", len([]rune(a.Name)) > maxNameRunes:
		return false
	case a.NotifyDays < 0, a.NotifyDays > maxNotifyDays:
		return false
	case (a.EmailOn || a.Email != "") && !validate.Email(a.Email):
		return false
	case (a.TelegramOn || a.Telegram != "") && !validate.Telegram(a.Telegram):
		return false
	case (a.WhatsappOn || a.Whatsapp != "") && !validate.WhatsApp(a.Whatsapp):
		return false
	}
	return true
}
