package middleware

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/httperr"
)

// Security ограничивает размер тела, проверяет Origin у изменяющих запросов
// (защита от CSRF) и запрещает кэширование ответов.
func Security(maxBodyBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

		if !safeMethod(c.Request.Method) {
			if origin := c.GetHeader("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != c.Request.Host {
					httperr.Fail(c, http.StatusForbidden, "Недопустимый источник")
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
