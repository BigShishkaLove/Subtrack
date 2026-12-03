package httptransport

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"time"

	"github.com/gin-gonic/gin"
)

const readyTimeout = 2 * time.Second

type Pinger interface {
	PingContext(ctx context.Context) error
}

type HealthHandler struct {
	db    Pinger
	cache Pinger
}

func NewHealthHandler(db, cache Pinger) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) Register(r gin.IRoutes) {
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Ready)
}

func (*HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *HealthHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
	defer cancel()

	for _, p := range []Pinger{h.db, h.cache} {
		if err := p.PingContext(ctx); err != nil {
			httperr.Abort(c, httperr.Unavailable("Зависимость недоступна").WithCause(err))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
