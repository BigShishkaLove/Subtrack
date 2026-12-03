package handlers

import (
	"context"
	"net/http"
	"subtrack/internal/api/http/httperr"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/api/http/v1/middleware"
	"subtrack/internal/domain"

	"github.com/gin-gonic/gin"

	accountdto "subtrack/internal/api/http/v1/dto/account"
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
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	h.write(c, uid)
}

func (h *AccountHandler) Save(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	req, ok := httpx.BindJSON[accountdto.AccountUpdateRequest](c)
	if !ok {
		return
	}
	session, err := h.svc.Update(c.Request.Context(), uid, req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	if session != nil {
		httpx.SetSession(c, session.Token, h.cookie)
	}
	h.write(c, uid)
}

func (h *AccountHandler) write(c *gin.Context, id int64) {
	account, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, accountdto.NewAccountResponse(account))
}
