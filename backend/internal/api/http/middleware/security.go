package middleware

import (
	"net/http"
	"net/url"
	"subtrack/internal/api/http/httperr"

	"github.com/gin-gonic/gin"
)

func Security() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !safeMethod(c.Request.Method) {
			if origin := c.GetHeader("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != c.Request.Host {
					httperr.Abort(c, httperr.Forbidden("Недопустимый источник"))
					return
				}
			}
		}

		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}
