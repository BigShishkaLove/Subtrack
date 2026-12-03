// Package dto описывает JSON-представления запросов и ответов API.
package dto

import "subtrack/internal/domain"

type AuthRequest struct {
	Name     string `json:"name"`
	Login    string `json:"login"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func (r AuthRequest) ToRegistration() domain.Registration {
	return domain.Registration{Name: r.Name, Login: r.Login, Email: r.Email, Password: r.Password}
}

func (r AuthRequest) ToCredentials() domain.Credentials {
	return domain.Credentials{Login: r.Login, Password: r.Password}
}

type AccountResponse struct {
	Name       string `json:"name"`
	Login      string `json:"login"`
	Email      string `json:"email"`
	Telegram   string `json:"telegram"`
	Whatsapp   string `json:"whatsapp"`
	Days       int    `json:"days"`
	EmailOn    bool   `json:"emailOn"`
	TelegramOn bool   `json:"telegramOn"`
	WhatsappOn bool   `json:"whatsappOn"`
	Onboarded  bool   `json:"onboarded"`
}

func NewAccountResponse(a domain.Account) AccountResponse {
	return AccountResponse{
		Name: a.Name, Login: a.Login, Email: a.Email, Telegram: a.Telegram, Whatsapp: a.Whatsapp,
		Days: a.NotifyDays, EmailOn: a.EmailOn, TelegramOn: a.TelegramOn, WhatsappOn: a.WhatsappOn,
		Onboarded: a.Onboarded,
	}
}

type AccountRequest struct {
	AccountResponse
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (r AccountRequest) ToDomain() domain.AccountUpdate {
	return domain.AccountUpdate{
		Account: domain.Account{
			Name: r.Name, Login: r.Login, Email: r.Email, Telegram: r.Telegram, Whatsapp: r.Whatsapp,
			NotifyDays: r.Days, EmailOn: r.EmailOn, TelegramOn: r.TelegramOn, WhatsappOn: r.WhatsappOn,
			Onboarded: r.Onboarded,
		},
		CurrentPassword: r.CurrentPassword,
		NewPassword:     r.NewPassword,
	}
}

type Subscription struct {
	ID       int64   `json:"id"`
	Service  string  `json:"service"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Months   int     `json:"months"`
	FirstDue string  `json:"firstDue"`
	Started  string  `json:"started"`
}

func (s Subscription) ToDomain() domain.Subscription {
	return domain.Subscription{
		ID: s.ID, Service: s.Service, Name: s.Name, Category: s.Category,
		Amount: s.Amount, Months: s.Months, FirstDue: s.FirstDue, Started: s.Started,
	}
}

func NewSubscription(s domain.Subscription) Subscription {
	return Subscription{
		ID: s.ID, Service: s.Service, Name: s.Name, Category: s.Category,
		Amount: s.Amount, Months: s.Months, FirstDue: s.FirstDue, Started: s.Started,
	}
}

func NewSubscriptions(list []domain.Subscription) []Subscription {
	out := make([]Subscription, 0, len(list))
	for _, s := range list {
		out = append(out, NewSubscription(s))
	}
	return out
}
