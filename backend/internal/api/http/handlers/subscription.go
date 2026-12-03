package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/dto"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/domain"
)

type SubscriptionService interface {
	List(ctx context.Context, userID int64) ([]domain.Subscription, error)
	Create(ctx context.Context, userID int64, s domain.Subscription) (domain.Subscription, error)
	Update(ctx context.Context, userID, id int64, s domain.Subscription) (domain.Subscription, error)
	Delete(ctx context.Context, userID, id int64) error
}

type SubscriptionHandler struct {
	svc SubscriptionService
}

func NewSubscriptionHandler(svc SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewSubscriptions(list))
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	req, ok := bindSubscription(c)
	if !ok {
		return
	}
	sub, err := h.svc.Create(c.Request.Context(), httpx.UserID(c), req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewSubscription(sub))
}

func (h *SubscriptionHandler) Update(c *gin.Context) {
	req, ok := bindSubscription(c)
	if !ok {
		return
	}
	sub, err := h.svc.Update(c.Request.Context(), httpx.UserID(c), httpx.ParamID(c, "id"), req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewSubscription(sub))
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), httpx.UserID(c), httpx.ParamID(c, "id")); err != nil {
		httperr.Abort(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindSubscription(c *gin.Context) (dto.Subscription, bool) {
	var req dto.Subscription
	if c.ShouldBindJSON(&req) != nil {
		httperr.Fail(c, http.StatusBadRequest, "Проверьте параметры подписки")
		return req, false
	}
	return req, true
}
