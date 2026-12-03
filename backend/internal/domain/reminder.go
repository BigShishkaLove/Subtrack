package domain

import (
	"fmt"
	"time"
)

type Channel string

const (
	ChannelEmail    Channel = "email"
	ChannelTelegram Channel = "telegram"
	ChannelWhatsApp Channel = "whatsapp"
)

// Reminder — содержимое напоминания о списании.
type Reminder struct {
	Name   string
	Amount string
	Date   string // DD.MM.YYYY
}

func (r Reminder) Text() string {
	return fmt.Sprintf("Subtrack · %s\nСледующее списание %s ₽ запланировано на %s.", r.Name, r.Amount, r.Date)
}

type Contact struct {
	To string
	On bool
}

type Bill struct {
	ID       int64
	Name     string
	Amount   string
	Anchor   time.Time
	Months   int
	Days     int
	Email    Contact
	Telegram Contact
	WhatsApp Contact
}

func (b Bill) Contact(ch Channel) Contact {
	switch ch {
	case ChannelEmail:
		return b.Email
	case ChannelTelegram:
		return b.Telegram
	case ChannelWhatsApp:
		return b.WhatsApp
	}
	return Contact{}
}
