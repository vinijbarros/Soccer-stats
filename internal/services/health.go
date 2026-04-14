package services

import (
	"time"

	"soccer-stats/internal/cache"
	"soccer-stats/internal/debug"
)

type HealthResponse struct {
	Status     string `json:"status"`
	RedisValue string `json:"redisValue,omitempty"`
}

type HealthService struct {
	cache *cache.RedisClient
}

func NewHealthService(cacheClient *cache.RedisClient) *HealthService {
	return &HealthService{
		cache: cacheClient,
	}
}

func (s *HealthService) Status() (HealthResponse, error) {
	const (
		key   = "health:status"
		value = "ok"
		ttl   = 30 * time.Second
	)

	debug.Logf("executando health check")
	if err := s.cache.Set(key, value, ttl); err != nil {
		return HealthResponse{}, err
	}

	redisValue, err := s.cache.Get(key)
	if err != nil {
		return HealthResponse{}, err
	}

	return HealthResponse{
		Status:     "ok",
		RedisValue: redisValue,
	}, nil
}
