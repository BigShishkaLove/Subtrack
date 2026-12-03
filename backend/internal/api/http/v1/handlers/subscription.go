package handlers

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/api/http/v1/middleware"
	"subtrack/internal/domain"

	"github.com/gin-gonic/gin"

	subdto "subtrack/internal/api/http/v1/dto/subscription"
)

type SubscriptionService interface {
	List(ctx context.Context, userID int64) ([]domain.Subscription, error)
	Create(ctx context.Context, userID int64, s domain.Subscription) (domain.Subscription, error)
	Update(ctx context.Context, userID, id int64, s domain.Subscription) (domain.Subscription, error)
	Delete(ctx context.Context, userID, id int64) error
}

type SubscriptionHandler struct{ svc SubscriptionService }

func NewSubscriptionHandler(svc SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	list, err := h.svc.List(c.Request.Context(), uid)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, subdto.NewSubscriptions(list))
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	req, ok := httpx.BindJSON[subdto.Subscription](c)
	if !ok {
		return
	}
	sub, err := h.svc.Create(c.Request.Context(), uid, req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, subdto.NewSubscription(sub))
}

func (h *SubscriptionHandler) Update(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	id, ok := httpx.PathID(c, "id", "Некорректный id подписки")
	if !ok {
		return
	}
	req, ok := httpx.BindJSON[subdto.Subscription](c)
	if !ok {
		return
	}
	sub, err := h.svc.Update(c.Request.Context(), uid, id, req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, subdto.NewSubscription(sub))
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	id, ok := httpx.PathID(c, "id", "Некорректный id подписки")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), uid, id); err != nil {
		httperr.Abort(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
