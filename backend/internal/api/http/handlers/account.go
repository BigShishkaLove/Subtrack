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

type AccountReader interface {
	Get(ctx context.Context, id int64) (domain.Account, error)
}

type AccountService interface {
	AccountReader
	Update(ctx context.Context, id int64, in domain.AccountUpdate) (*domain.Session, error)
}

type AccountHandler struct {
	svc    AccountService
	cookie httpx.Cookie
}

func NewAccountHandler(svc AccountService, cookie httpx.Cookie) *AccountHandler {
	return &AccountHandler{svc: svc, cookie: cookie}
}

func (h *AccountHandler) Get(c *gin.Context) {
	h.write(c, httpx.UserID(c))
}

func (h *AccountHandler) Save(c *gin.Context) {
	var req dto.AccountRequest
	if c.ShouldBindJSON(&req) != nil {
		httperr.Fail(c, http.StatusBadRequest, "Проверьте данные")
		return
	}

	id := httpx.UserID(c)
	session, err := h.svc.Update(c.Request.Context(), id, req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	if session != nil {
		httpx.SetSession(c, session.Token, h.cookie)
	}
	h.write(c, id)
}

func (h *AccountHandler) write(c *gin.Context, id int64) {
	account, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewAccountResponse(account))
}
