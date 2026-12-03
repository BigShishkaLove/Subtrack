package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
)

const sessionTokenLen = 64

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (int64, error)
}

// RequireAccount пускает только запросы с действующей сессионной cookie.
func RequireAccount(a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(httpx.SessionCookie)
		if err != nil || len(token) != sessionTokenLen {
			httperr.Fail(c, http.StatusUnauthorized, "Войдите в аккаунт")
			return
		}

		id, err := a.Authenticate(c.Request.Context(), token)
		if err != nil {
			httperr.Abort(c, err)
			return
		}

		httpx.SetUserID(c, id)
		c.Next()
	}
}
