package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"url-shortener/internal/domain"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/go-redis/redis/v8"
)

type cacheRepository struct {
	client *redis.Client
	logger log.Logger
	ctx    context.Context
}

// NewCacheRepository creates a new cache repository
func NewCacheRepository(client *redis.Client, logger log.Logger) domain.CacheRepository {
	return &cacheRepository{
		client: client,
		logger: log.With(logger, "component", "cache_repository"),
		ctx:    context.Background(),
	}
}

func (r *cacheRepository) Set(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		level.Error(r.logger).Log("method", "Set", "key", key, "err", err)
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	err = r.client.Set(r.ctx, key, data, expiration).Err()
	if err != nil {
		level.Error(r.logger).Log("method", "Set", "key", key, "err", err)
		return fmt.Errorf("failed to set cache: %w", err)
	}

	level.Debug(r.logger).Log("method", "Set", "key", key, "expiration", expiration.String())
	return nil
}

func (r *cacheRepository) Get(key string) (string, error) {
	val, err := r.client.Get(r.ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			level.Debug(r.logger).Log("method", "Get", "key", key, "result", "not_found")
			return "", fmt.Errorf("key not found")
		}
		level.Error(r.logger).Log("method", "Get", "key", key, "err", err)
		return "", fmt.Errorf("failed to get cache: %w", err)
	}

	level.Debug(r.logger).Log("method", "Get", "key", key, "result", "found")
	return val, nil
}

func (r *cacheRepository) Delete(key string) error {
	err := r.client.Del(r.ctx, key).Err()
	if err != nil {
		level.Error(r.logger).Log("method", "Delete", "key", key, "err", err)
		return fmt.Errorf("failed to delete cache: %w", err)
	}

	level.Debug(r.logger).Log("method", "Delete", "key", key)
	return nil
}

func (r *cacheRepository) Exists(key string) bool {
	exists, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		level.Error(r.logger).Log("method", "Exists", "key", key, "err", err)
		return false
	}

	level.Debug(r.logger).Log("method", "Exists", "key", key, "exists", exists > 0)
	return exists > 0
}
