package telegram

import "subtrack/internal/domain"

type LinkResponse struct {
	URL       string `json:"url"`
	ExpiresIn int    `json:"expiresIn"`
}

func NewLinkResponse(l domain.TelegramLink) LinkResponse {
	return LinkResponse{URL: l.URL, ExpiresIn: l.ExpiresIn}
}
