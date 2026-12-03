package middleware

import (
	"context"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/domain"

	"github.com/gin-gonic/gin"
)

const (
	sessionTokenLen = 64
	userIDKey       = "uid"
)

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (int64, error)
}

func RequireAccount(a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(httpx.SessionCookie)
		if err != nil || len(token) != sessionTokenLen {
			httperr.Abort(c, domain.ErrUnauthorized)
			return
		}
		id, err := a.Authenticate(c.Request.Context(), token)
		if err != nil {
			httperr.Abort(c, err)
			return
		}
		c.Set(userIDKey, id)
		c.Next()
	}
}

func UserIDFromContext(c *gin.Context) (int64, bool) {
	v, ok := c.Get(userIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}
