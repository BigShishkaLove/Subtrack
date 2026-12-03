package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"subtrack/internal/domain"
	"time"
)

const (
	maxQueryLen = 240
	cacheTTL    = 15 * time.Minute
	cachePrefix = "catalog:v1:"
)

type Repository interface {
	Search(ctx context.Context, q string) ([]json.RawMessage, error)
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type Service struct {
	repo  Repository
	cache Cache
}

func NewService(repo Repository, cache Cache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) Search(ctx context.Context, q string) ([]byte, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	if len(q) > maxQueryLen {
		return nil, domain.NewFieldError("q", "Слишком длинный запрос")
	}

	key := cachePrefix + q
	if b, err := s.cache.Get(ctx, key); err == nil {
		return b, nil
	}

	items, err := s.repo.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("marshal catalog: %w", err)
	}
	_ = s.cache.Set(ctx, key, b, cacheTTL)
	return b, nil
}
