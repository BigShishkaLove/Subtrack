// Package httpx содержит общие помощники HTTP-слоя.
package httpx

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	SessionCookie = "subtrack_session"
	userIDKey     = "uid"
)

// Cookie описывает параметры сессионной cookie.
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

func SetUserID(c *gin.Context, id int64) { c.Set(userIDKey, id) }

func UserID(c *gin.Context) int64 { return c.MustGet(userIDKey).(int64) }

// ParamID разбирает числовой параметр пути; при ошибке возвращает 0 (запись не найдётся).
func ParamID(c *gin.Context, name string) int64 {
	id, _ := strconv.ParseInt(c.Param(name), 10, 64)
	return id
}
