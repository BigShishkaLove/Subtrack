package telegramlink

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"subtrack/internal/domain"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu sync.Mutex
	m  map[string][]byte
}

func newMemStore() *memStore { return &memStore{m: map[string][]byte{}} }

func (s *memStore) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return v, nil
}

func (s *memStore) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
	return nil
}

func (s *memStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
	return nil
}

type fakeLimiter struct{ hits int }

func (l *fakeLimiter) Hit(context.Context, string, time.Duration) (int, error) {
	l.hits++
	return l.hits, nil
}

type fakeUsers struct {
	linked   map[int64]string
	disabled int64
	err      error
}

func (u *fakeUsers) LinkTelegram(_ context.Context, id int64, chatID string) error {
	if u.err != nil {
		return u.err
	}
	if u.linked == nil {
		u.linked = map[int64]string{}
	}
	u.linked[id] = chatID
	return nil
}

func (u *fakeUsers) DisableTelegram(context.Context, string) (int64, error) { return u.disabled, nil }

func (u *fakeUsers) UnlinkTelegram(context.Context, int64) error { return nil }

type sent struct {
	chat int64
	text string
}

type fakeBot struct {
	configured bool
	username   string
	replies    []sent
}

func (b *fakeBot) Configured() bool                         { return b.configured }
func (b *fakeBot) Username(context.Context) (string, error) { return b.username, nil }
func (*fakeBot) DeleteWebhook(context.Context) error        { return nil }
func (*fakeBot) Updates(context.Context, int64) ([]domain.TelegramUpdate, error) {
	return nil, nil
}

func (b *fakeBot) Reply(_ context.Context, chatID int64, text string) error {
	b.replies = append(b.replies, sent{chatID, text})
	return nil
}

func newTestService() (*Service, *fakeUsers, *fakeBot) {
	users, bot := &fakeUsers{}, &fakeBot{configured: true, username: "subtrack_event_bot"}
	return NewService(users, newMemStore(), &fakeLimiter{}, bot), users, bot
}

func tokenFromLink(t *testing.T, url string) string {
	t.Helper()
	const prefix = "https://t.me/subtrack_event_bot?start="
	if !strings.HasPrefix(url, prefix) {
		t.Fatalf("unexpected link %q", url)
	}
	return strings.TrimPrefix(url, prefix)
}

func TestLinkAndStart(t *testing.T) {
	ctx := context.Background()
	svc, users, bot := newTestService()

	link, err := svc.Link(ctx, 42)
	if err != nil {
		t.Fatal(err)
	}
	raw := tokenFromLink(t, link.URL)
	if !validToken(raw) {
		t.Fatalf("token %q is not a valid start parameter", raw)
	}
	if link.ExpiresIn != 600 {
		t.Fatalf("ExpiresIn = %d, want 600", link.ExpiresIn)
	}

	svc.handle(ctx, domain.TelegramUpdate{ID: 1, ChatID: 777, Private: true, Text: "/start " + raw})
	if users.linked[42] != "777" {
		t.Fatalf("linked = %v, want user 42 -> 777", users.linked)
	}
	if len(bot.replies) != 1 || bot.replies[0].text != msgLinked || bot.replies[0].chat != 777 {
		t.Fatalf("replies = %+v", bot.replies)
	}

	// Токен одноразовый.
	svc.handle(ctx, domain.TelegramUpdate{ID: 2, ChatID: 888, Private: true, Text: "/start " + raw})
	if users.linked[42] != "777" {
		t.Fatalf("token was reused: %v", users.linked)
	}
	if got := bot.replies[1].text; got != msgExpired {
		t.Fatalf("second reply = %q, want expired", got)
	}
}

func TestStartWithBotSuffix(t *testing.T) {
	ctx := context.Background()
	svc, users, _ := newTestService()
	link, _ := svc.Link(ctx, 7)

	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/start@subtrack_event_bot " + tokenFromLink(t, link.URL)})
	if users.linked[7] != "5" {
		t.Fatalf("linked = %v", users.linked)
	}
}

func TestHandleIgnoresGroupsAndEmpty(t *testing.T) {
	ctx := context.Background()
	svc, users, bot := newTestService()
	link, _ := svc.Link(ctx, 1)

	svc.handle(ctx, domain.TelegramUpdate{ChatID: -100, Private: false, Text: "/start " + tokenFromLink(t, link.URL)})
	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: ""})
	if len(users.linked) != 0 || len(bot.replies) != 0 {
		t.Fatalf("group/empty updates must be ignored: linked=%v replies=%v", users.linked, bot.replies)
	}
}

func TestStartRejectsBadTokens(t *testing.T) {
	ctx := context.Background()
	svc, users, bot := newTestService()

	for _, arg := range []string{"abc", strings.Repeat("g", 64), strings.Repeat("a", 64)} {
		svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/start " + arg})
	}
	if len(users.linked) != 0 {
		t.Fatalf("nothing must be linked: %v", users.linked)
	}
	for _, r := range bot.replies {
		if r.text != msgExpired {
			t.Fatalf("reply = %q, want expired", r.text)
		}
	}
}

func TestStartWithoutPayloadAndUnknownText(t *testing.T) {
	ctx := context.Background()
	svc, _, bot := newTestService()

	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/start"})
	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "привет"})
	if len(bot.replies) != 2 || bot.replies[0].text != msgHello || bot.replies[1].text != msgHello {
		t.Fatalf("replies = %+v", bot.replies)
	}
}

func TestLinkFailureKeepsTokenUsable(t *testing.T) {
	ctx := context.Background()
	svc, users, bot := newTestService()
	link, _ := svc.Link(ctx, 9)
	raw := tokenFromLink(t, link.URL)

	users.err = errors.New("db down")
	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/start " + raw})
	if bot.replies[0].text != msgFailed {
		t.Fatalf("reply = %q, want failure", bot.replies[0].text)
	}

	users.err = nil
	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/start " + raw})
	if users.linked[9] != "5" {
		t.Fatalf("retry must succeed, linked = %v", users.linked)
	}
}

func TestStop(t *testing.T) {
	ctx := context.Background()
	svc, users, bot := newTestService()

	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/stop"})
	users.disabled = 1
	svc.handle(ctx, domain.TelegramUpdate{ChatID: 5, Private: true, Text: "/stop"})
	if bot.replies[0].text != msgNotLinked || bot.replies[1].text != msgStopped {
		t.Fatalf("replies = %+v", bot.replies)
	}
}

func TestLinkUnavailableAndRateLimit(t *testing.T) {
	ctx := context.Background()
	svc, _, bot := newTestService()

	bot.configured = false
	if _, err := svc.Link(ctx, 1); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}

	bot.configured = true
	for i := 0; i < maxLinks; i++ {
		if _, err := svc.Link(ctx, 1); err != nil {
			t.Fatalf("link %d: %v", i, err)
		}
	}
	if _, err := svc.Link(ctx, 1); !errors.Is(err, domain.ErrTooManyRequests) {
		t.Fatalf("err = %v, want ErrTooManyRequests", err)
	}
}

type scriptedBot struct {
	fakeBot
	batches [][]domain.TelegramUpdate
	offsets []int64
	cancel  context.CancelFunc
}

func (b *scriptedBot) Updates(_ context.Context, offset int64) ([]domain.TelegramUpdate, error) {
	b.offsets = append(b.offsets, offset)
	if len(b.batches) == 0 {
		b.cancel()
		return nil, nil
	}
	next := b.batches[0]
	b.batches = b.batches[1:]
	return next, nil
}

func TestRunAdvancesAndPersistsOffset(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := newMemStore()
	users := &fakeUsers{}
	bot := &scriptedBot{
		fakeBot: fakeBot{configured: true, username: "b"},
		batches: [][]domain.TelegramUpdate{{
			{ID: 10, ChatID: 5, Private: true, Text: "hi"},
			{ID: 11}, // не текстовое сообщение: смещение всё равно двигается
		}},
		cancel: cancel,
	}
	NewService(users, store, &fakeLimiter{}, bot).Run(ctx)

	if len(bot.offsets) != 2 || bot.offsets[0] != 0 || bot.offsets[1] != 12 {
		t.Fatalf("offsets = %v, want [0 12]", bot.offsets)
	}
	if got, _ := store.Get(ctx, offsetKey); string(got) != strconv.Itoa(12) {
		t.Fatalf("saved offset = %q, want 12", got)
	}

	// После «перезапуска» опрос продолжается с сохранённого смещения.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	bot2 := &scriptedBot{fakeBot: fakeBot{configured: true, username: "b"}, cancel: cancel2}
	NewService(users, store, &fakeLimiter{}, bot2).Run(ctx2)
	if len(bot2.offsets) != 1 || bot2.offsets[0] != 12 {
		t.Fatalf("restart offsets = %v, want [12]", bot2.offsets)
	}
}

func TestRunWithoutTokenReturnsImmediately(t *testing.T) {
	svc, _, bot := newTestService()
	bot.configured = false
	done := make(chan struct{})
	go func() { svc.Run(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run must return when the bot is not configured")
	}
}
