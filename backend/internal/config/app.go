package config

import "subtrack/pkg/env"

const (
	defaultHTTPAddr           = ":8080"
	defaultOpenAPIPath        = "/app/api/openapi.yaml"
	defaultShutdownTimeoutSec = 15
)

type App struct {
	HTTPAddr           string
	OpenAPIPath        string
	ShutdownTimeoutSec int
	TrustedProxies     []string
}

func NewAppConfig() *App {
	return &App{
		HTTPAddr:           env.String("HTTP_ADDR", defaultHTTPAddr),
		OpenAPIPath:        env.String("OPENAPI_PATH", defaultOpenAPIPath),
		ShutdownTimeoutSec: env.Int("SHUTDOWN_TIMEOUT_SEC", defaultShutdownTimeoutSec),
		TrustedProxies:     env.List("TRUSTED_PROXIES"),
	}
}
