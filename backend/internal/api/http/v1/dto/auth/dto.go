package auth

import "subtrack/internal/domain"

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Login    string `json:"login" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required,max_bytes_72"`
}

func (r RegisterRequest) ToRegistration() domain.Registration {
	return domain.Registration{Name: r.Name, Login: r.Login, Email: r.Email, Password: r.Password}
}

type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required,max_bytes_72"`
}

func (r LoginRequest) ToCredentials() domain.Credentials {
	return domain.Credentials{Login: r.Login, Password: r.Password}
}

type VerifyEmailRequest struct {
	ChallengeToken string `json:"challengeToken" binding:"required"`
	Code           string `json:"code" binding:"required,len=6,numeric"`
}

func (r VerifyEmailRequest) ToDomain() domain.EmailVerification {
	return domain.EmailVerification{ChallengeToken: r.ChallengeToken, Code: r.Code}
}

type ResendCodeRequest struct {
	ChallengeToken string `json:"challengeToken" binding:"required"`
}

type AuthChallengeResponse struct {
	VerificationRequired bool   `json:"verificationRequired"`
	ChallengeToken       string `json:"challengeToken"`
	Email                string `json:"email"`
	ExpiresIn            int    `json:"expiresIn"`
	RetryAfter           int    `json:"retryAfter"`
}

func NewAuthChallengeResponse(c domain.AuthChallenge) AuthChallengeResponse {
	return AuthChallengeResponse{
		VerificationRequired: true,
		ChallengeToken:       c.ChallengeToken,
		Email:                c.Email,
		ExpiresIn:            c.ExpiresIn,
		RetryAfter:           c.RetryAfter,
	}
}
