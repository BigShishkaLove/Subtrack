package handlers

import (
	"net/http"
	"subtrack/internal/domain"

	"github.com/gin-gonic/gin"
)

type ChannelChecker interface {
	Configured(ch domain.Channel) bool
}

type HealthHandler struct{ channels ChannelChecker }

func NewHealthHandler(channels ChannelChecker) *HealthHandler {
	return &HealthHandler{channels: channels}
}

func (h *HealthHandler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":       true,
		"email":    h.channels.Configured(domain.ChannelEmail),
		"telegram": h.channels.Configured(domain.ChannelTelegram),
		"whatsapp": h.channels.Configured(domain.ChannelWhatsApp),
	})
}
