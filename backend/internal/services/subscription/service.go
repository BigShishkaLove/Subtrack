package subscription

import (
	"context"
	"errors"
	"strings"
	"time"

	"subtrack/internal/domain"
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

func errNotFound() error { return domain.NotFound("Подписка не найдена") }

func normalize(sub *domain.Subscription) error {
	sub.Name = strings.TrimSpace(sub.Name)
	_, firstErr := time.Parse(time.DateOnly, sub.FirstDue)
	_, startedErr := time.Parse(time.DateOnly, sub.Started)

	if sub.Name == "" || len([]rune(sub.Name)) > maxNameRunes ||
		sub.Amount < minAmount || sub.Amount > maxAmount ||
		sub.Months < minMonths || sub.Months > maxMonths ||
		sub.Category == "" || len([]rune(sub.Category)) > maxCategoryRunes ||
		firstErr != nil || startedErr != nil || sub.Started > sub.FirstDue {
		return domain.Invalid("Проверьте стоимость, период и даты подписки")
	}
	return nil
}
