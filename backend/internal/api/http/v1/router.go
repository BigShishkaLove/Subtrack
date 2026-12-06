package v1

import (
	"subtrack/internal/api/http/v1/handlers"
	"subtrack/internal/api/http/v1/middleware"

	"github.com/gin-gonic/gin"
)

const Prefix = "/v1"

type Deps struct {
	Health        *handlers.HealthHandler
	Auth          *handlers.AuthHandler
	Account       *handlers.AccountHandler
	Telegram      *handlers.TelegramHandler
	Catalog       *handlers.CatalogHandler
	Subscriptions *handlers.SubscriptionHandler
	Charges       *handlers.ChargeHandler
	Authenticator middleware.Authenticator
}

func Register(rg *gin.RouterGroup, d Deps) {
	rg.GET("/health", d.Health.Get)
	rg.POST("/register", d.Auth.Register)
	rg.POST("/login", d.Auth.Login)
	rg.POST("/verify-email", d.Auth.VerifyEmail)
	rg.POST("/resend-code", d.Auth.ResendCode)
	rg.GET("/catalog", d.Catalog.Search)

	secured := rg.Group("", middleware.RequireAccount(d.Authenticator))
	secured.POST("/logout", d.Auth.Logout)
	secured.GET("/me", d.Account.Get)
	secured.PUT("/me", d.Account.Save)
	secured.POST("/me/email", d.Account.RequestEmailChange)
	secured.POST("/me/email/confirm", d.Account.ConfirmEmailChange)
	secured.POST("/me/email/resend", d.Account.ResendEmailChange)
	secured.POST("/telegram/link", d.Telegram.Link)
	secured.DELETE("/telegram/link", d.Telegram.Unlink)
	secured.GET("/charges", d.Charges.Monthly)
	secured.GET("/subscriptions", d.Subscriptions.List)
	secured.POST("/subscriptions", d.Subscriptions.Create)
	secured.PUT("/subscriptions/:id", d.Subscriptions.Update)
	secured.DELETE("/subscriptions/:id", d.Subscriptions.Delete)
}
