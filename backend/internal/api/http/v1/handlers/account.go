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
	authdto "subtrack/internal/api/http/v1/dto/auth"
)

type AccountReader interface {
	Get(ctx context.Context, id int64) (domain.Account, error)
}

type AccountService interface {
	AccountReader
	Update(ctx context.Context, id int64, in domain.AccountUpdate) (*domain.Session, error)
	RequestEmailChange(ctx context.Context, id int64, newEmail string) (domain.AuthChallenge, error)
	ConfirmEmailChange(ctx context.Context, id int64, in domain.EmailVerification) (domain.Account, error)
	ResendEmailChange(ctx context.Context, id int64, challengeToken string) (domain.AuthChallenge, error)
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

func (h *AccountHandler) RequestEmailChange(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	req, ok := httpx.BindJSON[accountdto.EmailChangeRequest](c)
	if !ok {
		return
	}
	ch, err := h.svc.RequestEmailChange(c.Request.Context(), uid, req.Email)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, authdto.NewAuthChallengeResponse(ch))
}

func (h *AccountHandler) ConfirmEmailChange(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	req, ok := httpx.BindJSON[authdto.VerifyEmailRequest](c)
	if !ok {
		return
	}
	acc, err := h.svc.ConfirmEmailChange(c.Request.Context(), uid, req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, accountdto.NewAccountResponse(acc))
}

func (h *AccountHandler) ResendEmailChange(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	req, ok := httpx.BindJSON[authdto.ResendCodeRequest](c)
	if !ok {
		return
	}
	ch, err := h.svc.ResendEmailChange(c.Request.Context(), uid, req.ChallengeToken)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, authdto.NewAuthChallengeResponse(ch))
}

func (h *AccountHandler) write(c *gin.Context, id int64) {
	account, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, accountdto.NewAccountResponse(account))
}
