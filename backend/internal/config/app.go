package config

import "subtrack/pkg/env"

const (
	defaultHTTPAddr           = ":8080"
	defaultSwaggerEnabled     = true
	defaultShutdownTimeoutSec = 15
)

type App struct {
	HTTPAddr           string
	SwaggerEnabled     bool
	ShutdownTimeoutSec int
	TrustedProxies     []string
}

func NewAppConfig() *App {
	return &App{
		HTTPAddr:           env.String("HTTP_ADDR", defaultHTTPAddr),
		SwaggerEnabled:     env.Bool("SWAGGER_ENABLED", defaultSwaggerEnabled),
		ShutdownTimeoutSec: env.Int("SHUTDOWN_TIMEOUT_SEC", defaultShutdownTimeoutSec),
		TrustedProxies:     env.List("TRUSTED_PROXIES"),
	}
}
