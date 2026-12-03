package handlers

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"

	"github.com/gin-gonic/gin"

	catalogdto "subtrack/internal/api/http/v1/dto/catalog"
)

type CatalogService interface {
	Search(ctx context.Context, q string) ([]byte, error)
}

type CatalogHandler struct{ svc CatalogService }

func NewCatalogHandler(svc CatalogService) *CatalogHandler { return &CatalogHandler{svc: svc} }

func (h *CatalogHandler) Search(c *gin.Context) {
	q, ok := httpx.BindQuery[catalogdto.SearchQuery](c)
	if !ok {
		return
	}
	body, err := h.svc.Search(c.Request.Context(), q.Q)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json", body)
}
