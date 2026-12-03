package client

import (
	"subtrack/internal/config"
	"subtrack/internal/domain"
)

type Notifiers struct {
	Email    *Mailer
	Telegram *Telegram
	WhatsApp *WhatsApp
}

func NewNotifiers(cfg *config.Notify) *Notifiers {
	return &Notifiers{
		Email:    NewMailer(cfg.SMTP),
		Telegram: NewTelegram(cfg.Telegram),
		WhatsApp: NewWhatsApp(cfg.WhatsApp),
	}
}

func (n *Notifiers) Configured(ch domain.Channel) bool {
	switch ch {
	case domain.ChannelEmail:
		return n.Email.Configured()
	case domain.ChannelTelegram:
		return n.Telegram.Configured()
	case domain.ChannelWhatsApp:
		return n.WhatsApp.Configured()
	}
	return false
}
