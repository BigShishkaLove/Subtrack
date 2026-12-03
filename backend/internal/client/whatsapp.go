package client

import (
	"context"
	"strings"

	"subtrack/internal/config"
	"subtrack/internal/domain"
)

type WhatsApp struct {
	cfg config.WhatsApp
}

func NewWhatsApp(cfg config.WhatsApp) *WhatsApp { return &WhatsApp{cfg: cfg} }

func (w *WhatsApp) Configured() bool {
	return w.cfg.AccessToken != "" && w.cfg.PhoneID != "" && w.cfg.Template != ""
}

func (w *WhatsApp) Send(ctx context.Context, to string, r domain.Reminder) error {
	endpoint := "https://graph.facebook.com/v23.0/" + w.cfg.PhoneID + "/messages"

	params := make([]map[string]string, 0, 3)
	for _, p := range []string{r.Name, r.Amount, r.Date} {
		params = append(params, map[string]string{"type": "text", "text": p})
	}
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"to":                strings.TrimPrefix(to, "+"),
		"type":              "template",
		"template": map[string]any{
			"name":       w.cfg.Template,
			"language":   map[string]string{"code": w.cfg.Language},
			"components": []any{map[string]any{"type": "body", "parameters": params}},
		},
	}
	return postJSON(ctx, endpoint, payload, map[string]string{"Authorization": "Bearer " + w.cfg.AccessToken})
}
