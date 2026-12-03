package httptransport

import (
	"net/http"
	"subtrack/api"
	"subtrack/internal/api/http/httperr"

	"github.com/gin-gonic/gin"
)

var bundledSpecs = map[string]string{
	"/docs/openapi-v1.json": "generated/openapi-v1.json",
}

func registerDocs(r gin.IRoutes) {
	for route, file := range bundledSpecs {
		f := file
		r.GET(route, func(c *gin.Context) {
			data, err := api.GeneratedFS.ReadFile(f)
			if err != nil {
				httperr.Abort(c, httperr.New(http.StatusNotFound, httperr.CodeNotFound, "Спецификация не найдена").WithCause(err))
				return
			}
			c.Data(http.StatusOK, "application/json; charset=utf-8", data)
		})
	}
}
