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

type AuthService interface {
	Register(ctx context.Context, ip string, in domain.Registration) (domain.Session, error)
	Login(ctx context.Context, ip string, in domain.Credentials) (domain.Session, error)
	Logout(ctx context.Context, userID int64, token string) error
}

type AuthHandler struct {
	auth     AuthService
	accounts AccountReader
	cookie   httpx.Cookie
}

func NewAuthHandler(auth AuthService, accounts AccountReader, cookie httpx.Cookie) *AuthHandler {
	return &AuthHandler{auth: auth, accounts: accounts, cookie: cookie}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.AuthRequest
	if c.ShouldBindJSON(&req) != nil {
		httperr.Fail(c, http.StatusBadRequest, "Проверьте данные")
		return
	}
	session, err := h.auth.Register(c.Request.Context(), c.ClientIP(), req.ToRegistration())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	h.respond(c, session)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.AuthRequest
	if c.ShouldBindJSON(&req) != nil {
		httperr.Fail(c, http.StatusBadRequest, "Проверьте данные")
		return
	}
	session, err := h.auth.Login(c.Request.Context(), c.ClientIP(), req.ToCredentials())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	h.respond(c, session)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token, _ := c.Cookie(httpx.SessionCookie)
	if err := h.auth.Logout(c.Request.Context(), httpx.UserID(c), token); err != nil {
		httperr.Abort(c, err)
		return
	}
	httpx.ClearSession(c, h.cookie)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) respond(c *gin.Context, session domain.Session) {
	httpx.SetSession(c, session.Token, h.cookie)

	account, err := h.accounts.Get(c.Request.Context(), session.UserID)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewAccountResponse(account))
}
