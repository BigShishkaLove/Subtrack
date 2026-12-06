package config

import "subtrack/pkg/env"

const (
	defaultSMTPPort     = "587"
	defaultWhatsAppLang = "ru"
)

type SMTP struct {
	Host     string
	Port     string
	From     string
	User     string
	Password string
}

type Telegram struct {
	BotToken    string
	BotUsername string
	APIBaseURL  string
}

type WhatsApp struct {
	PhoneID     string
	AccessToken string
	Template    string
	Language    string
}

// Notify — настройки каналов отправки напоминаний.
type Notify struct {
	SMTP     SMTP
	Telegram Telegram
	WhatsApp WhatsApp
}

func NewNotifyConfig() *Notify {
	return &Notify{
		SMTP: SMTP{
			Host:     env.String("SMTP_HOST", ""),
			Port:     env.String("SMTP_PORT", defaultSMTPPort),
			From:     env.String("SMTP_FROM", ""),
			User:     env.String("SMTP_USER", ""),
			Password: env.String("SMTP_PASSWORD", ""),
		},
		Telegram: Telegram{
			BotToken:    env.String("TELEGRAM_BOT_TOKEN", ""),
			BotUsername: env.String("TELEGRAM_BOT_USERNAME", ""),
			APIBaseURL:  env.String("TELEGRAM_API_BASE_URL", "https://api.telegram.org"),
		},
		WhatsApp: WhatsApp{
			PhoneID:     env.String("WHATSAPP_PHONE_ID", ""),
			AccessToken: env.String("WHATSAPP_ACCESS_TOKEN", ""),
			Template:    env.String("WHATSAPP_TEMPLATE", ""),
			Language:    env.String("WHATSAPP_LANGUAGE", defaultWhatsAppLang),
		},
	}
}
