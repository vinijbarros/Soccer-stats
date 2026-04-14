package cache

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	redis "github.com/redis/go-redis/v9"
	"soccer-stats/internal/debug"
)

var ErrCacheMiss = errors.New("cache miss")

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient() *RedisClient {
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		addr = "localhost:6379"
	}

	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	debug.Logf("redis client configurado para %s", addr)
	return &RedisClient{client: client}
}

func (r *RedisClient) Set(key string, value string, ttl time.Duration) error {
	debug.Logf("redis SET key=%s ttl=%s", key, ttl)
	return r.client.Set(context.Background(), key, value, ttl).Err()
}

func (r *RedisClient) Get(key string) (string, error) {
	debug.Logf("redis GET key=%s", key)
	value, err := r.client.Get(context.Background(), key).Result()
	if errors.Is(err, redis.Nil) {
		debug.Logf("redis cache miss key=%s", key)
		return "", ErrCacheMiss
	}
	if err == nil {
		debug.Logf("redis cache hit key=%s", key)
	}
	return value, err
}

func (r *RedisClient) Close() error {
	debug.Logf("fechando conexao redis")
	return r.client.Close()
}
