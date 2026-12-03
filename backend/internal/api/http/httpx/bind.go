package httpx

import (
	"errors"
	"net/http"
	"subtrack/internal/api/http/httperr"

	"github.com/gin-gonic/gin"
)

func BindJSON[T any](c *gin.Context) (T, bool) {
	var v T
	if err := c.ShouldBindJSON(&v); err != nil {
		httperr.Abort(c, bindError(err, "Проверьте данные запроса"))
		return v, false
	}
	return v, true
}

func BindQuery[T any](c *gin.Context) (T, bool) {
	var v T
	if err := c.ShouldBindQuery(&v); err != nil {
		httperr.Abort(c, bindError(err, "Некорректные параметры запроса"))
		return v, false
	}
	return v, true
}

func bindError(err error, message string) error {
	var (
		he       *httperr.Error
		tooLarge *http.MaxBytesError
	)
	if errors.As(err, &he) || errors.As(err, &tooLarge) {
		return err
	}
	return httperr.BadRequest(message).WithCause(err)
}
