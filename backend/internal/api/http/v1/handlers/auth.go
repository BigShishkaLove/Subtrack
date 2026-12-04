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

type AuthService interface {
	Register(ctx context.Context, ip string, in domain.Registration) (domain.AuthChallenge, error)
	Login(ctx context.Context, ip string, in domain.Credentials) (domain.AuthResult, error)
	VerifyEmail(ctx context.Context, ip string, in domain.EmailVerification) (domain.Session, error)
	ResendCode(ctx context.Context, ip, challengeToken string) (domain.AuthChallenge, error)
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
	req, ok := httpx.BindJSON[authdto.RegisterRequest](c)
	if !ok {
		return
	}
	ch, err := h.auth.Register(c.Request.Context(), c.ClientIP(), req.ToRegistration())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, authdto.NewAuthChallengeResponse(ch))
}

func (h *AuthHandler) Login(c *gin.Context) {
	req, ok := httpx.BindJSON[authdto.LoginRequest](c)
	if !ok {
		return
	}
	res, err := h.auth.Login(c.Request.Context(), c.ClientIP(), req.ToCredentials())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	if res.Challenge != nil {
		c.JSON(http.StatusOK, authdto.NewAuthChallengeResponse(*res.Challenge))
		return
	}
	h.respond(c, *res.Session)
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	req, ok := httpx.BindJSON[authdto.VerifyEmailRequest](c)
	if !ok {
		return
	}
	session, err := h.auth.VerifyEmail(c.Request.Context(), c.ClientIP(), req.ToDomain())
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	h.respond(c, session)
}

func (h *AuthHandler) ResendCode(c *gin.Context) {
	req, ok := httpx.BindJSON[authdto.ResendCodeRequest](c)
	if !ok {
		return
	}
	ch, err := h.auth.ResendCode(c.Request.Context(), c.ClientIP(), req.ChallengeToken)
	if err != nil {
		httperr.Abort(c, err)
		return
	}
	c.JSON(http.StatusOK, authdto.NewAuthChallengeResponse(ch))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	uid, ok := middleware.UserIDFromContext(c)
	if !ok {
		httperr.Abort(c, domain.ErrUnauthorized)
		return
	}
	token, _ := c.Cookie(httpx.SessionCookie)
	if err := h.auth.Logout(c.Request.Context(), uid, token); err != nil {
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
	c.JSON(http.StatusOK, accountdto.NewAccountResponse(account))
}
