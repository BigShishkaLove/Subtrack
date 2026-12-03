package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/httperr"
	"subtrack/internal/domain"
)

const readyTimeout = 2 * time.Second

type Pinger interface {
	PingContext(ctx context.Context) error
}

type ChannelChecker interface {
	Configured(ch domain.Channel) bool
}

type HealthHandler struct {
	db       Pinger
	cache    Pinger
	channels ChannelChecker
}

func NewHealthHandler(db, cache Pinger, channels ChannelChecker) *HealthHandler {
	return &HealthHandler{db: db, cache: cache, channels: channels}
}

// Health сообщает о живости API и о том, какие каналы напоминаний настроены.
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":       true,
		"email":    h.channels.Configured(domain.ChannelEmail),
		"telegram": h.channels.Configured(domain.ChannelTelegram),
		"whatsapp": h.channels.Configured(domain.ChannelWhatsApp),
	})
}

// Ready проверяет доступность PostgreSQL и Redis.
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
	defer cancel()

	for _, p := range []Pinger{h.db, h.cache} {
		if err := p.PingContext(ctx); err != nil {
			httperr.Abort(c, domain.Unavailable("Зависимость недоступна").WithCause(err))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
