package httptransport

import (
	"fmt"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/middleware"
	"subtrack/internal/api/http/validation"

	"github.com/gin-gonic/gin"

	v1 "subtrack/internal/api/http/v1"
)

const maxBodyBytes = 16000

type Deps struct {
	Health         *HealthHandler
	V1             v1.Deps
	SwaggerEnabled bool
	TrustedProxies []string
}

func NewRouter(d Deps) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)
	validation.Install()

	r := gin.New()
	r.HandleMethodNotAllowed = true
	if err := r.SetTrustedProxies(d.TrustedProxies); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
	r.Use(
		middleware.AccessLog(),
		httperr.Handler(),
		middleware.Recovery(),
		middleware.BodyLimit(maxBodyBytes),
		middleware.Security(),
	)
	r.NoRoute(httperr.NoRoute)
	r.NoMethod(httperr.NoMethod)

	if d.SwaggerEnabled {
		registerDocs(r)
	}

	api := r.Group("/api")
	d.Health.Register(api)
	v1.Register(api.Group(v1.Prefix), d.V1)

	return r, nil
}
