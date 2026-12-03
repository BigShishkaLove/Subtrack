package reminder

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"subtrack/internal/domain"
)

const scanInterval = 5 * time.Minute

type Repository interface {
	Bills(ctx context.Context) ([]domain.Bill, error)
	Claim(ctx context.Context, subscriptionID int64, due time.Time, channel domain.Channel) (bool, error)
	MarkSent(ctx context.Context, subscriptionID int64, due time.Time, channel domain.Channel) error
}

type Sender interface {
	Configured() bool
	Send(ctx context.Context, to string, r domain.Reminder) error
}

// Channel связывает канал напоминаний с его отправителем.
type Channel struct {
	Name   domain.Channel
	Sender Sender
}

type Service struct {
	repo     Repository
	channels []Channel
}

func NewService(repo Repository, channels []Channel) *Service {
	return &Service{repo: repo, channels: channels}
}

// Run проверяет сроки при запуске и затем каждые пять минут до отмены ctx.
func (s *Service) Run(ctx context.Context) {
	for {
		if err := s.scan(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "reminder scan failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(scanInterval):
		}
	}
}

func (s *Service) scan(ctx context.Context) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	bills, err := s.repo.Bills(ctx)
	if err != nil {
		return err
	}
	for _, b := range bills {
		due := nextDate(b.Anchor, today, b.Months)
		if due.After(today.AddDate(0, 0, b.Days)) {
			continue
		}
		for _, ch := range s.channels {
			if err := s.deliver(ctx, b, due, ch); err != nil {
				return err
			}
		}
	}
	return nil
}

// deliver отправляет напоминание по одному каналу. Ошибка провайдера не прерывает
// проверку: попытка повторится после окончания аренды (10 минут).
func (s *Service) deliver(ctx context.Context, b domain.Bill, due time.Time, ch Channel) error {
	contact := b.Contact(ch.Name)
	if !contact.On || contact.To == "" || !ch.Sender.Configured() {
		return nil
	}

	claimed, err := s.repo.Claim(ctx, b.ID, due, ch.Name)
	if err != nil {
		return err
	}
	if !claimed {
		return nil
	}

	msg := domain.Reminder{Name: b.Name, Amount: b.Amount, Date: due.Format("02.01.2006")}
	if err := ch.Sender.Send(ctx, contact.To, msg); err != nil {
		// Текст ошибки не пишем: он может содержать адрес получателя или токен.
		slog.WarnContext(ctx, "reminder delivery failed", "subscription", b.ID, "channel", ch.Name)
		return nil
	}

	if err := s.repo.MarkSent(ctx, b.ID, due, ch.Name); err != nil {
		return fmt.Errorf("mark sent: %w", err)
	}
	return nil
}
