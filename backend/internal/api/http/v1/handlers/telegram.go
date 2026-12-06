package handlers

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/v1/middleware"
	"subtrack/internal/domain"

	"github.com/gin-gonic/gin"

	telegramdto "subtrack/internal/api/http/v1/dto/telegram"
)

type TelegramLinker interface {
	Link(ctx context.Context, userID int64) (domain.TelegramLink, error)
	Unlink(ctx context.Context, userID int64) error
}

type TelegramHandler struct {
	svc TelegramLinker
}

func NewTelegramHandler(svc TelegramLinker) *TelegramHandler {
	return &TelegramHandler{svc: svc}
}

// Link выдаёт ссылку на бота для привязки Telegram к текущему аккаунту.
func (h *TelegramHandler) Link(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	link, err := h.svc.Link(c.Request.Context(), uid)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, telegramdto.NewLinkResponse(link))
}

func (h *TelegramHandler) Unlink(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	if err := h.svc.Unlink(c.Request.Context(), uid); err != nil {
		httperr.Abort(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
