package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"subtrack/internal/config"
	"subtrack/internal/domain"
	"sync"
	"time"
)

const (
	telegramAPI         = "https://api.telegram.org"
	pollTimeoutSec      = 30
	telegramHTTPTimeout = (pollTimeoutSec + 10) * time.Second
)

type Telegram struct {
	cfg     config.Telegram
	baseURL string
	http    *http.Client

	mu       sync.Mutex
	username string
}

func NewTelegram(cfg config.Telegram) *Telegram {
	return &Telegram{
		cfg:      cfg,
		baseURL:  telegramAPI,
		http:     &http.Client{Timeout: telegramHTTPTimeout},
		username: strings.TrimPrefix(cfg.BotUsername, "@"),
	}
}

func (t *Telegram) Configured() bool { return t.cfg.BotToken != "" }

func (t *Telegram) Send(ctx context.Context, to string, r domain.Reminder) error {
	endpoint := t.baseURL + "/bot" + t.cfg.BotToken + "/sendMessage"
	return postJSON(ctx, endpoint, map[string]any{"chat_id": to, "text": r.Text()}, nil)
}

func (t *Telegram) Username(ctx context.Context) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.username != "" {
		return t.username, nil
	}
	var me struct {
		Username string `json:"username"`
	}
	if err := t.call(ctx, "getMe", nil, &me); err != nil {
		return "", err
	}
	if me.Username == "" {
		return "", errors.New("telegram getMe: empty username")
	}
	t.username = me.Username
	return t.username, nil
}

func (t *Telegram) Updates(ctx context.Context, offset int64) ([]domain.TelegramUpdate, error) {
	var raw []struct {
		ID      int64 `json:"update_id"`
		Message *struct {
			Text string `json:"text"`
			Chat struct {
				ID   int64  `json:"id"`
				Type string `json:"type"`
			} `json:"chat"`
		} `json:"message"`
	}
	payload := map[string]any{"offset": offset, "timeout": pollTimeoutSec, "allowed_updates": []string{"message"}}
	if err := t.call(ctx, "getUpdates", payload, &raw); err != nil {
		return nil, err
	}

	out := make([]domain.TelegramUpdate, 0, len(raw))
	for _, u := range raw {
		upd := domain.TelegramUpdate{ID: u.ID}
		if u.Message != nil {
			upd.ChatID = u.Message.Chat.ID
			upd.Private = u.Message.Chat.Type == "private"
			upd.Text = u.Message.Text
		}
		out = append(out, upd)
	}
	return out, nil
}

func (t *Telegram) Reply(ctx context.Context, chatID int64, text string) error {
	return t.call(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": text}, nil)
}

func (t *Telegram) DeleteWebhook(ctx context.Context) error {
	return t.call(ctx, "deleteWebhook", nil, nil)
}

func (t *Telegram) call(ctx context.Context, method string, payload, out any) error {
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return fmt.Errorf("telegram %s: encode: %w", method, err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/bot"+t.cfg.BotToken+"/"+method, &body)
	if err != nil {
		return fmt.Errorf("telegram %s: %w", method, stripURL(err))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram %s: %w", method, stripURL(err))
	}
	defer resp.Body.Close()

	var envelope struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
	}
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)

	switch {
	case resp.StatusCode == http.StatusConflict:
		return fmt.Errorf("telegram %s: HTTP 409: %w", method, domain.ErrBotConflict)
	case resp.StatusCode/100 != 2 || (decodeErr == nil && !envelope.OK):
		return fmt.Errorf("telegram %s: HTTP %d", method, resp.StatusCode)
	case decodeErr != nil:
		return fmt.Errorf("telegram %s: decode response: %w", method, decodeErr)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return fmt.Errorf("telegram %s: decode result: %w", method, err)
	}
	return nil
}

func stripURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
