// Package validate содержит проверки пользовательских данных.
package validate

import (
	"net/mail"
	"regexp"
)

const (
	maxEmailLen    = 254
	minPasswordLen = 8
	maxPasswordLen = 72 // ограничение bcrypt в байтах
)

var (
	loginRE = regexp.MustCompile(`^[\pL\pN_.@-]{3,80}$`)
	tgRE    = regexp.MustCompile(`^-?[0-9]{1,20}$`)
	waRE    = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
)

func Login(s string) bool    { return loginRE.MatchString(s) }
func Telegram(s string) bool { return tgRE.MatchString(s) }
func WhatsApp(s string) bool { return waRE.MatchString(s) }

func Email(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= maxEmailLen
}

// Password проверяет длину в символах (от 8) и в байтах (до 72).
func Password(s string) bool {
	return len([]rune(s)) >= minPasswordLen && len([]byte(s)) <= maxPasswordLen
}

// PasswordTooLong — защита входа от слишком длинных паролей (bcrypt).
func PasswordTooLong(s string) bool { return len(s) > maxPasswordLen }
