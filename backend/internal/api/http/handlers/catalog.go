package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"subtrack/internal/api/http/httperr"
)

type CatalogService interface {
	Search(ctx context.Context, q string) ([]byte, error)
}

type CatalogHandler struct {
	svc CatalogService
}

func NewCatalogHandler(svc CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

func (h *CatalogHandler) Search(c *gin.Context) {
	body, err := h.svc.Search(c.Request.Context(), c.Query("q"))
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json", body)
}
