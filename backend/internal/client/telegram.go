package client

import (
	"context"

	"subtrack/internal/config"
	"subtrack/internal/domain"
)

type Telegram struct {
	cfg config.Telegram
}

func NewTelegram(cfg config.Telegram) *Telegram { return &Telegram{cfg: cfg} }

func (t *Telegram) Configured() bool { return t.cfg.BotToken != "" }

func (t *Telegram) Send(ctx context.Context, to string, r domain.Reminder) error {
	endpoint := "https://api.telegram.org/bot" + t.cfg.BotToken + "/sendMessage"
	return postJSON(ctx, endpoint, map[string]any{"chat_id": to, "text": r.Text()}, nil)
}
