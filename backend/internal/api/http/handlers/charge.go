package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/domain"
)

type ChargeService interface {
	Monthly(ctx context.Context, userID int64, year int) (domain.MonthlyTotals, error)
}

type ChargeHandler struct {
	svc ChargeService
}

func NewChargeHandler(svc ChargeService) *ChargeHandler {
	return &ChargeHandler{svc: svc}
}

func (h *ChargeHandler) Monthly(c *gin.Context) {
	year, err := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(time.Now().UTC().Year())))
	if err != nil {
		httperr.Fail(c, http.StatusBadRequest, "Некорректный год")
		return
	}

	totals, err := h.svc.Monthly(c.Request.Context(), httpx.UserID(c), year)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, totals)
}
