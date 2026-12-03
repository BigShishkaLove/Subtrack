package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const SessionCookie = "subtrack_session"

type Cookie struct {
	Secure bool
	MaxAge int
}

func SetSession(c *gin.Context, token string, opts Cookie) {
	setCookie(c, token, opts.MaxAge, opts.Secure)
}

func ClearSession(c *gin.Context, opts Cookie) {
	setCookie(c, "", -1, opts.Secure)
}

func setCookie(c *gin.Context, value string, maxAge int, secure bool) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(SessionCookie, value, maxAge, "/", "", secure, true)
}
