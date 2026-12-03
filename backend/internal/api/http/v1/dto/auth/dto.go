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
