package charge

import (
	"context"

	"subtrack/internal/domain"
)

const (
	minYear = 1900
	maxYear = 2200
)

type Repository interface {
	Record(ctx context.Context, userID int64) error
	Monthly(ctx context.Context, userID int64, year int) (domain.MonthlyTotals, error)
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

// Monthly фиксирует прошедшие начисления (они переживают правку и удаление подписки)
// и возвращает суммы списаний по месяцам года.
func (s *Service) Monthly(ctx context.Context, userID int64, year int) (domain.MonthlyTotals, error) {
	var totals domain.MonthlyTotals
	if year < minYear || year > maxYear {
		return totals, domain.Invalid("Некорректный год")
	}

	err := s.tx.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.Record(ctx, userID); err != nil {
			return err
		}
		t, err := s.repo.Monthly(ctx, userID, year)
		if err != nil {
			return err
		}
		totals = t
		return nil
	})
	return totals, err
}
