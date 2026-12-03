// Package httperr преобразует ошибки сервисов в JSON-ответы вида {"error": "..."}.
package httperr

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"subtrack/internal/domain"
)

const internalMessage = "Не удалось выполнить операцию"

// Fail прерывает запрос с заданным статусом и сообщением.
func Fail(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

// Abort выбирает статус по виду ошибки; неизвестные ошибки логируются и дают 500.
func Abort(c *gin.Context, err error) {
	var de *domain.Error
	if !errors.As(err, &de) {
		slog.ErrorContext(c.Request.Context(), "request failed", "err", err, "route", c.FullPath())
		Fail(c, http.StatusInternalServerError, internalMessage)
		return
	}

	status := statusOf(de.Kind)
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(c.Request.Context(), "request failed", "err", err, "route", c.FullPath())
	}
	Fail(c, status, de.Message)
}

func statusOf(k domain.Kind) int {
	switch k {
	case domain.KindInvalid:
		return http.StatusBadRequest
	case domain.KindUnauthorized:
		return http.StatusUnauthorized
	case domain.KindForbidden:
		return http.StatusForbidden
	case domain.KindNotFound:
		return http.StatusNotFound
	case domain.KindConflict:
		return http.StatusConflict
	case domain.KindTooManyRequests:
		return http.StatusTooManyRequests
	case domain.KindUnavailable:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}
