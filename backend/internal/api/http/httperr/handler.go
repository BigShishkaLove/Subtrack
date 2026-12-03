package httperr

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

var (
	errRouteNotFound    = New(http.StatusNotFound, CodeNotFound, "Маршрут не найден")
	errMethodNotAllowed = New(http.StatusMethodNotAllowed, CodeMethodNotAllowed, "Метод не поддерживается")
)

func Abort(c *gin.Context, err error) {
	if err == nil {
		err = New(http.StatusInternalServerError, CodeInternal, "Не удалось выполнить операцию")
	}
	_ = c.Error(err)
	c.Abort()
}

func NoRoute(c *gin.Context)  { Abort(c, errRouteNotFound) }
func NoMethod(c *gin.Context) { Abort(c, errMethodNotAllowed) }

func Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		e := Resolve(c.Errors.Last().Err)
		logServerError(c, e)
		JSONRenderer.Render(c, e)
	}
}

func logServerError(c *gin.Context, e *Error) {
	if e.Status < http.StatusInternalServerError {
		return
	}
	var p *PanicError
	if errors.As(e.Cause, &p) {
		slog.ErrorContext(c.Request.Context(), "panic in http handler",
			"method", c.Request.Method, "route", c.FullPath(), "panic", p.Value, "stack", string(p.Stack))
		return
	}
	slog.ErrorContext(c.Request.Context(), "unhandled error in http handler",
		"method", c.Request.Method, "route", c.FullPath(), "code", e.Code, "err", e.Cause)
}
