package subscription

import (
	"context"
	"errors"
	"strings"
	"subtrack/internal/domain"
	"time"
)

const (
	maxNameRunes     = 100
	maxCategoryRunes = 60
	minAmount        = 0.01
	maxAmount        = 1e9
	minMonths        = 1
	maxMonths        = 120
)

type Repository interface {
	List(ctx context.Context, userID int64) ([]domain.Subscription, error)
	Create(ctx context.Context, userID int64, s domain.Subscription) (int64, error)
	Update(ctx context.Context, userID, id int64, s domain.Subscription) (int64, error)
	Delete(ctx context.Context, userID, id int64) (bool, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID int64) ([]domain.Subscription, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Create(ctx context.Context, userID int64, sub domain.Subscription) (domain.Subscription, error) {
	if err := normalize(&sub); err != nil {
		return sub, err
	}
	id, err := s.repo.Create(ctx, userID, sub)
	if err != nil {
		return sub, err
	}
	sub.ID = id
	return sub, nil
}

func (s *Service) Update(ctx context.Context, userID, id int64, sub domain.Subscription) (domain.Subscription, error) {
	if err := normalize(&sub); err != nil {
		return sub, err
	}
	updated, err := s.repo.Update(ctx, userID, id, sub)
	if errors.Is(err, domain.ErrNotFound) {
		return sub, errNotFound()
	}
	if err != nil {
		return sub, err
	}
	sub.ID = updated
	return sub, nil
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	deleted, err := s.repo.Delete(ctx, userID, id)
	if err != nil {
		return err
	}
	if !deleted {
		return errNotFound()
	}
	return nil
}

func errNotFound() error { return domain.ErrSubscriptionNotFound }

func normalize(sub *domain.Subscription) error {
	sub.Name = strings.TrimSpace(sub.Name)

	switch {
	case sub.Name == "" || len([]rune(sub.Name)) > maxNameRunes:
		return domain.NewFieldError("name", "Укажите название (до 100 символов)")
	case sub.Category == "" || len([]rune(sub.Category)) > maxCategoryRunes:
		return domain.NewFieldError("category", "Укажите категорию (до 60 символов)")
	case sub.Amount < minAmount || sub.Amount > maxAmount:
		return domain.NewFieldError("amount", "Укажите сумму от 0.01 до 1 000 000 000")
	case sub.Months < minMonths || sub.Months > maxMonths:
		return domain.NewFieldError("months", "Укажите период от 1 до 120 месяцев")
	}

	if _, err := time.Parse(time.DateOnly, sub.Started); err != nil {
		return domain.NewFieldError("started", "Формат даты: YYYY-MM-DD")
	}
	if _, err := time.Parse(time.DateOnly, sub.FirstDue); err != nil {
		return domain.NewFieldError("firstDue", "Формат даты: YYYY-MM-DD")
	}
	if sub.Started > sub.FirstDue {
		return domain.NewFieldError("firstDue", "Дата списания не может быть раньше начала учёта")
	}
	return nil
}
