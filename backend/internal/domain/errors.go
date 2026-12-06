package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound             = errors.New("not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrSessionExpired       = errors.New("session expired")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrForbidden            = errors.New("forbidden")
	ErrWrongPassword        = errors.New("wrong current password")
	ErrConflict             = errors.New("conflict")
	ErrLoginTaken           = errors.New("login already taken")
	ErrServiceNotFound      = errors.New("service not found")
	ErrTooManyRequests      = errors.New("too many requests")
	ErrUnavailable          = errors.New("service unavailable")
	ErrCodeExpired          = errors.New("verification code expired")
	ErrBotConflict          = errors.New("telegram bot is polled elsewhere")
)

type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

func NewFieldError(field, msg string) *FieldError { return &FieldError{Field: field, Message: msg} }
