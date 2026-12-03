package domain

type Account struct {
	Name       string
	Login      string
	Email      string
	Telegram   string
	Whatsapp   string
	NotifyDays int
	EmailOn    bool
	TelegramOn bool
	WhatsappOn bool
	Onboarded  bool
}

type Registration struct {
	Name     string
	Login    string
	Email    string
	Password string
}

type Credentials struct {
	Login    string
	Password string
}

type AccountUpdate struct {
	Account
	CurrentPassword string
	NewPassword     string
}

// Session — результат входа: пользователь и «сырой» токен для cookie.
type Session struct {
	UserID int64
	Token  string
}
