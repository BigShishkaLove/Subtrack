package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"subtrack/internal/config"
	"subtrack/internal/domain"
	"testing"
)

const testToken = "123456:SECRET-token"

func newTestTelegram(t *testing.T, h http.HandlerFunc) *Telegram {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	tg := NewTelegram(config.Telegram{BotToken: testToken})
	tg.baseURL = srv.URL
	return tg
}

func TestTelegramUpdates(t *testing.T) {
	tg := newTestTelegram(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bot"+testToken+"/getUpdates" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":[
			{"update_id":5,"message":{"text":"/start abc","chat":{"id":99,"type":"private"}}},
			{"update_id":6,"message":{"text":"hi","chat":{"id":-5,"type":"group"}}},
			{"update_id":7,"edited_message":{}}]}`))
	})

	got, err := tg.Updates(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.TelegramUpdate{
		{ID: 5, ChatID: 99, Private: true, Text: "/start abc"},
		{ID: 6, ChatID: -5, Private: false, Text: "hi"},
		{ID: 7},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("update %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestTelegramConflict(t *testing.T) {
	tg := newTestTelegram(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":409,"description":"Conflict"}`))
	})

	if _, err := tg.Updates(context.Background(), 0); !errors.Is(err, domain.ErrBotConflict) {
		t.Fatalf("err = %v, want ErrBotConflict", err)
	}
}

func TestTelegramUsernameCachedAndConfigured(t *testing.T) {
	calls := 0
	tg := newTestTelegram(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"ok":true,"result":{"username":"subtrack_event_bot"}}`))
	})
	for range 3 {
		if name, err := tg.Username(context.Background()); err != nil || name != "subtrack_event_bot" {
			t.Fatalf("Username() = %q, %v", name, err)
		}
	}
	if calls != 1 {
		t.Fatalf("getMe called %d times, want 1", calls)
	}

	fromConfig := NewTelegram(config.Telegram{BotToken: testToken, BotUsername: "@my_bot"})
	if name, _ := fromConfig.Username(context.Background()); name != "my_bot" {
		t.Fatalf("Username() = %q, want my_bot", name)
	}
}

func TestTelegramErrorsDoNotLeakToken(t *testing.T) {
	// Закрытый сервер даёт сетевую ошибку, в которой стандартный клиент называет весь URL.
	srv := httptest.NewServer(http.NotFoundHandler())
	tg := NewTelegram(config.Telegram{BotToken: testToken})
	tg.baseURL = srv.URL
	srv.Close()

	err := tg.Reply(context.Background(), 1, "x")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), testToken) || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("error leaks the token: %v", err)
	}

	bad := newTestTelegram(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":401}`))
	})
	if err := bad.DeleteWebhook(context.Background()); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("err = %v", err)
	}
}
