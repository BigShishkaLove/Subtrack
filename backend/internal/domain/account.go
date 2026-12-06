package domain

type Account struct {
	Name           string
	Login          string
	Email          string
	Telegram       string
	TelegramLinked bool
	Whatsapp       string
	NotifyDays     int
	EmailOn        bool
	TelegramOn     bool
	WhatsappOn     bool
	Onboarded      bool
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

type AccountLock struct {
	Login       string
	Email       string
	HasTelegram bool
	PassHash    string
}

// Session — результат входа: пользователь и «сырой» токен для cookie.
type Session struct {
	UserID int64
	Token  string
}

// AuthChallenge — состояние подтверждения почты по одноразовому коду.
type AuthChallenge struct {
	ChallengeToken string
	Email          string
	ExpiresIn      int
	RetryAfter     int
}

// AuthResult — результат входа: готовая сессия или запрос кода подтверждения.
type AuthResult struct {
	Session   *Session
	Challenge *AuthChallenge
}

type EmailVerification struct {
	ChallengeToken string
	Code           string
}

type AuthUser struct {
	ID            int64
	Name          string
	Login         string
	Email         string
	PassHash      string
	EmailVerified bool
}
