package handlers

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/api/http/v1/middleware"
	"subtrack/internal/domain"
	"time"

	"github.com/gin-gonic/gin"

	chargedto "subtrack/internal/api/http/v1/dto/charge"
)

type ChargeService interface {
	Monthly(ctx context.Context, userID int64, year int) (domain.MonthlyTotals, error)
}

type ChargeHandler struct{ svc ChargeService }

func NewChargeHandler(svc ChargeService) *ChargeHandler { return &ChargeHandler{svc: svc} }

func (h *ChargeHandler) Monthly(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	q, ok := httpx.BindQuery[chargedto.MonthlyQuery](c)
	if !ok {
		return
	}
	year := time.Now().UTC().Year()
	if q.Year != nil {
		year = *q.Year
	}
	totals, err := h.svc.Monthly(c.Request.Context(), uid, year)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, totals)
}
