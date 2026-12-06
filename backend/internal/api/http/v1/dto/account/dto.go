package account

import "subtrack/internal/domain"

type AccountResponse struct {
	Name           string `json:"name"`
	Login          string `json:"login"`
	Email          string `json:"email"`
	TelegramLinked bool   `json:"telegramLinked"`
	Whatsapp       string `json:"whatsapp"`
	Days           int    `json:"days"`
	EmailOn        bool   `json:"emailOn"`
	TelegramOn     bool   `json:"telegramOn"`
	WhatsappOn     bool   `json:"whatsappOn"`
	Onboarded      bool   `json:"onboarded"`
}

func NewAccountResponse(a domain.Account) AccountResponse {
	return AccountResponse{
		Name: a.Name, Login: a.Login, Email: a.Email, TelegramLinked: a.TelegramLinked, Whatsapp: a.Whatsapp,
		Days: a.NotifyDays, EmailOn: a.EmailOn, TelegramOn: a.TelegramOn, WhatsappOn: a.WhatsappOn,
		Onboarded: a.Onboarded,
	}
}

type AccountUpdateRequest struct {
	AccountResponse
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (r AccountUpdateRequest) ToDomain() domain.AccountUpdate {
	return domain.AccountUpdate{
		Account: domain.Account{
			Name: r.Name, Login: r.Login, Email: r.Email, Whatsapp: r.Whatsapp,
			NotifyDays: r.Days, EmailOn: r.EmailOn, TelegramOn: r.TelegramOn, WhatsappOn: r.WhatsappOn,
			Onboarded: r.Onboarded,
		},
		CurrentPassword: r.CurrentPassword,
		NewPassword:     r.NewPassword,
	}
}

type EmailChangeRequest struct {
	Email string `json:"email" binding:"required"`
}
