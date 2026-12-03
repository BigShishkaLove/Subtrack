package httpx

import (
	"strconv"
	"subtrack/internal/api/http/httperr"

	"github.com/gin-gonic/gin"
)

func PathID(c *gin.Context, param, errMsg string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id < 1 {
		httperr.Abort(c, httperr.BadRequest(errMsg))
		return 0, false
	}
	return id, true
}
