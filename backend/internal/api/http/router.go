package httptransport

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/handlers"
	"subtrack/internal/api/http/middleware"
)

const maxBodyBytes = 16000

type Deps struct {
	Health         *handlers.HealthHandler
	Auth           *handlers.AuthHandler
	Account        *handlers.AccountHandler
	Catalog        *handlers.CatalogHandler
	Subscriptions  *handlers.SubscriptionHandler
	Charges        *handlers.ChargeHandler
	Authenticator  middleware.Authenticator
	OpenAPIPath    string
	TrustedProxies []string
}

func NewRouter(d Deps) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	if err := r.SetTrustedProxies(d.TrustedProxies); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
	r.Use(middleware.AccessLog(), middleware.Recovery(), middleware.Security(maxBodyBytes))

	api := r.Group("/api")
	api.GET("/health", d.Health.Health)
	api.GET("/readyz", d.Health.Ready)
	api.StaticFile("/openapi.yaml", d.OpenAPIPath)

	api.POST("/register", d.Auth.Register)
	api.POST("/login", d.Auth.Login)
	api.GET("/catalog", d.Catalog.Search)

	private := api.Group("", middleware.RequireAccount(d.Authenticator))
	private.GET("/me", d.Account.Get)
	private.PUT("/me", d.Account.Save)
	private.POST("/logout", d.Auth.Logout)
	private.GET("/charges", d.Charges.Monthly)
	private.GET("/subscriptions", d.Subscriptions.List)
	private.POST("/subscriptions", d.Subscriptions.Create)
	private.PUT("/subscriptions/:id", d.Subscriptions.Update)
	private.DELETE("/subscriptions/:id", d.Subscriptions.Delete)

	return r, nil
}
