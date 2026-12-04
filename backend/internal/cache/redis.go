package cache

import (
	"context"
	"errors"
	"fmt"
	"subtrack/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

const hitScript = `local n=redis.call('INCR',KEYS[1]); if n==1 then redis.call('EXPIRE',KEYS[1],ARGV[1]) end; return n`

type Config interface {
	Addr() string
}

type Redis struct {
	client *redis.Client
}

func NewRedis(cfg Config) *Redis {
	return &Redis{client: redis.NewClient(&redis.Options{Addr: cfg.Addr()})}
}

func (r *Redis) Close() error { return r.client.Close() }

func (r *Redis) PingContext(ctx context.Context) error { return r.client.Ping(ctx).Err() }

func (r *Redis) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, domain.ErrNotFound
	}
	return b, err
}

func (r *Redis) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *Redis) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *Redis) Hit(ctx context.Context, key string, window time.Duration) (int, error) {
	n, err := r.client.Eval(ctx, hitScript, []string{key}, int(window.Seconds())).Int()
	if err != nil {
		return 0, fmt.Errorf("redis hit: %w", err)
	}
	return n, nil
}

func (r *Redis) Reset(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
