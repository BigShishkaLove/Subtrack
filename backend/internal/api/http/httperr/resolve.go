package httperr

import (
	"context"
	"errors"
	"net/http"
	"subtrack/internal/domain"
)

const statusClientClosed = 499

type rule struct {
	target  error
	status  int
	code    string
	message string
}

var sentinelRules = []rule{
	{domain.ErrInvalidCredentials, http.StatusUnauthorized, CodeInvalidCreds, "Неверный логин или пароль"},
	{domain.ErrSessionExpired, http.StatusUnauthorized, CodeUnauthorized, "Сессия истекла"},
	{domain.ErrUnauthorized, http.StatusUnauthorized, CodeUnauthorized, "Войдите в аккаунт"},
	{domain.ErrWrongPassword, http.StatusForbidden, CodeForbidden, "Проверьте текущий пароль"},
	{domain.ErrForbidden, http.StatusForbidden, CodeForbidden, "Недостаточно прав"},
	{domain.ErrSubscriptionNotFound, http.StatusNotFound, CodeNotFound, "Подписка не найдена"},
	{domain.ErrNotFound, http.StatusNotFound, CodeNotFound, "Не найдено"},
	{domain.ErrLoginTaken, http.StatusConflict, CodeLoginTaken, "Этот логин уже занят"},
	{domain.ErrConflict, http.StatusConflict, CodeConflict, "Повторите вход"},
	{domain.ErrServiceNotFound, http.StatusUnprocessableEntity, CodeValidationFailed, "Сервис не найден"},
	{domain.ErrTooManyRequests, http.StatusTooManyRequests, CodeTooManyRequests, "Слишком много попыток. Попробуйте через 5 минут"},
	{domain.ErrUnavailable, http.StatusServiceUnavailable, CodeUnavailable, "Сервис временно недоступен"},
	{domain.ErrCodeExpired, http.StatusBadRequest, CodeBadRequest, "Срок действия кода истёк. Запросите новый код"},
}

func Resolve(err error) *Error {
	var (
		he       *Error
		fieldErr *domain.FieldError
		tooLarge *http.MaxBytesError
	)

	switch {
	case errors.As(err, &he):
		return he
	case errors.As(err, &fieldErr):
		return Field(fieldErr.Field, fieldErr.Message).WithCause(err)
	}

	for _, r := range sentinelRules {
		if errors.Is(err, r.target) {
			return New(r.status, r.code, r.message).WithCause(err)
		}
	}

	switch {
	case errors.As(err, &tooLarge):
		return New(http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Слишком большое тело запроса").WithCause(err)
	case errors.Is(err, context.DeadlineExceeded):
		return New(http.StatusGatewayTimeout, CodeTimeout, "Превышено время обработки запроса").WithCause(err)
	case errors.Is(err, context.Canceled):
		return New(statusClientClosed, CodeClientClosed, "Запрос отменён клиентом").WithCause(err)
	}

	return New(http.StatusInternalServerError, CodeInternal, "Не удалось выполнить операцию").WithCause(err)
}
