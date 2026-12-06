// Package telegramlink привязывает Telegram-чат к аккаунту: пользователь открывает ссылку
// t.me/<бот>?start=<токен>, а фоновый опрос (long polling) принимает команду /start и сохраняет ID чата.
package telegramlink

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"subtrack/internal/domain"
	"subtrack/pkg/token"
	"time"
)

const (
	linkKeyPrefix  = "tg:link:"
	limitKeyPrefix = "tg:linkrl:"
	offsetKey      = "tg:offset"

	linkTTL     = 10 * time.Minute
	linkWindow  = 10 * time.Minute
	maxLinks    = 10
	tokenLen    = 64 // hex от token.New; укладывается в лимит Telegram на параметр /start
	pollBackoff = 5 * time.Second
	// Конфликт значит, что бот опрашивает другой экземпляр или установлен вебхук: быстро это не пройдёт.
	conflictBackoff = 30 * time.Second
)

const (
	msgLinked = "Готово! Telegram подключён к Subtrack, напоминания о списаниях будут приходить сюда.\n\n" +
		"Отключить уведомления можно командой /stop."
	msgExpired = "Ссылка устарела или уже использована. Откройте Subtrack → Настройки и нажмите " +
		"«Подключить через Telegram» ещё раз."
	msgHello = "Это бот напоминаний Subtrack. Чтобы подключить уведомления, откройте Subtrack → Настройки " +
		"и нажмите «Подключить через Telegram»."
	msgStopped   = "Уведомления в Telegram отключены. Включить их снова можно в настройках Subtrack."
	msgNotLinked = "Этот чат не подключён к Subtrack."
	msgFailed    = "Не удалось подключить Telegram. Попробуйте ещё раз чуть позже."
)

type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type RateLimiter interface {
	Hit(ctx context.Context, key string, window time.Duration) (int, error)
}

type Users interface {
	LinkTelegram(ctx context.Context, userID int64, chatID string) error
	UnlinkTelegram(ctx context.Context, userID int64) error
	DisableTelegram(ctx context.Context, chatID string) (int64, error)
}

type Bot interface {
	Configured() bool
	Username(ctx context.Context) (string, error)
	Updates(ctx context.Context, offset int64) ([]domain.TelegramUpdate, error)
	Reply(ctx context.Context, chatID int64, text string) error
	DeleteWebhook(ctx context.Context) error
}

type Service struct {
	users   Users
	store   Store
	limiter RateLimiter
	bot     Bot
}

func NewService(users Users, store Store, limiter RateLimiter, bot Bot) *Service {
	return &Service{users: users, store: store, limiter: limiter, bot: bot}
}

// Link выдаёт пользователю одноразовую ссылку на бота. В Redis хранится только хеш токена.
func (s *Service) Link(ctx context.Context, userID int64) (domain.TelegramLink, error) {
	if !s.bot.Configured() {
		return domain.TelegramLink{}, domain.ErrUnavailable
	}
	hits, err := s.limiter.Hit(ctx, limitKeyPrefix+strconv.FormatInt(userID, 10), linkWindow)
	if err != nil {
		return domain.TelegramLink{}, err
	}
	if hits > maxLinks {
		return domain.TelegramLink{}, domain.ErrTooManyRequests
	}

	username, err := s.bot.Username(ctx)
	if err != nil {
		return domain.TelegramLink{}, fmt.Errorf("bot username: %w", errors.Join(domain.ErrUnavailable, err))
	}
	raw, hash, err := token.New()
	if err != nil {
		return domain.TelegramLink{}, err
	}
	if err := s.store.Set(ctx, linkKeyPrefix+hash, []byte(strconv.FormatInt(userID, 10)), linkTTL); err != nil {
		return domain.TelegramLink{}, fmt.Errorf("store link token: %w", err)
	}
	return domain.TelegramLink{
		URL:       "https://t.me/" + username + "?start=" + raw,
		ExpiresIn: int(linkTTL.Seconds()),
	}, nil
}

func (s *Service) Unlink(ctx context.Context, userID int64) error {
	return s.users.UnlinkTelegram(ctx, userID)
}

// Run опрашивает бота, пока ctx не отменён. Без токена бота сразу возвращается.
func (s *Service) Run(ctx context.Context) {
	if !s.bot.Configured() {
		slog.InfoContext(ctx, "telegram polling disabled: bot token is not set")
		return
	}
	if err := s.bot.DeleteWebhook(ctx); err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "telegram deleteWebhook failed", "err", err)
	}

	offset := s.loadOffset(ctx)
	slog.InfoContext(ctx, "telegram polling started")
	for ctx.Err() == nil {
		updates, err := s.bot.Updates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			delay := pollBackoff
			if errors.Is(err, domain.ErrBotConflict) {
				delay = conflictBackoff
			}
			slog.WarnContext(ctx, "telegram polling failed", "err", err, "retry_in", delay.String())
			if !sleep(ctx, delay) {
				return
			}
			continue
		}
		for _, u := range updates {
			s.handle(ctx, u)
			offset = u.ID + 1
			s.saveOffset(ctx, offset)
		}
	}
}

func (s *Service) handle(ctx context.Context, u domain.TelegramUpdate) {
	// Только личный чат: в группе ID чата не принадлежит одному человеку.
	if !u.Private || u.Text == "" {
		return
	}
	cmd, arg := parseCommand(u.Text)
	switch cmd {
	case "/start":
		if arg == "" {
			s.reply(ctx, u.ChatID, msgHello)
			return
		}
		s.reply(ctx, u.ChatID, s.complete(ctx, u.ChatID, arg))
	case "/stop":
		s.reply(ctx, u.ChatID, s.stop(ctx, u.ChatID))
	default:
		s.reply(ctx, u.ChatID, msgHello)
	}
}

// complete привязывает чат по токену из ссылки и возвращает текст ответа пользователю.
func (s *Service) complete(ctx context.Context, chatID int64, raw string) string {
	if !validToken(raw) {
		return msgExpired
	}
	key := linkKeyPrefix + token.Hash(raw)
	val, err := s.store.Get(ctx, key)
	if errors.Is(err, domain.ErrNotFound) {
		return msgExpired
	}
	if err != nil {
		slog.WarnContext(ctx, "telegram link lookup failed", "err", err)
		return msgFailed
	}
	userID, err := strconv.ParseInt(string(val), 10, 64)
	if err != nil {
		return msgExpired
	}
	if err := s.users.LinkTelegram(ctx, userID, strconv.FormatInt(chatID, 10)); err != nil {
		slog.WarnContext(ctx, "telegram link failed", "err", err)
		if errors.Is(err, domain.ErrNotFound) {
			return msgExpired
		}
		return msgFailed
	}
	if err := s.store.Delete(ctx, key); err != nil {
		slog.WarnContext(ctx, "telegram link token cleanup failed", "err", err)
	}
	return msgLinked
}

func (s *Service) stop(ctx context.Context, chatID int64) string {
	n, err := s.users.DisableTelegram(ctx, strconv.FormatInt(chatID, 10))
	if err != nil {
		slog.WarnContext(ctx, "telegram disable failed", "err", err)
		return msgFailed
	}
	if n == 0 {
		return msgNotLinked
	}
	return msgStopped
}

func (s *Service) reply(ctx context.Context, chatID int64, text string) {
	if err := s.bot.Reply(ctx, chatID, text); err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "telegram reply failed", "err", err)
	}
}

// Смещение хранится в Redis, чтобы после перезапуска не обрабатывать старые сообщения заново.
func (s *Service) loadOffset(ctx context.Context) int64 {
	b, err := s.store.Get(ctx, offsetKey)
	if err != nil {
		return 0
	}
	n, err := strconv.ParseInt(string(b), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (s *Service) saveOffset(ctx context.Context, offset int64) {
	if err := s.store.Set(ctx, offsetKey, []byte(strconv.FormatInt(offset, 10)), 0); err != nil {
		slog.WarnContext(ctx, "telegram offset save failed", "err", err)
	}
}

// parseCommand разбирает «/start@my_bot payload» на команду и первый аргумент.
func parseCommand(text string) (cmd, arg string) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", ""
	}
	cmd, _, _ = strings.Cut(fields[0], "@")
	if len(fields) > 1 {
		arg = fields[1]
	}
	return strings.ToLower(cmd), arg
}

func validToken(s string) bool {
	if len(s) != tokenLen {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
