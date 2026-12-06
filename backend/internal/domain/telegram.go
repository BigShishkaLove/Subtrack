package domain

// TelegramUpdate — входящее сообщение боту в упрощённом виде.
type TelegramUpdate struct {
	ID      int64
	ChatID  int64
	Private bool // личный чат: только в нём ID чата совпадает с ID пользователя
	Text    string
}

// TelegramLink — одноразовая ссылка на бота для привязки аккаунта.
type TelegramLink struct {
	URL       string
	ExpiresIn int // секунды
}
