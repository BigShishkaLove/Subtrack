package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"
	"subtrack/internal/api/http/httperr"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			x := recover()
			if x == nil {
				return
			}
			if err, ok := x.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(x)
			}
			httperr.Abort(c, &httperr.PanicError{Value: x, Stack: debug.Stack()})
		}()
		c.Next()
	}
}
