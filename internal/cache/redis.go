package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/metro/platform/internal/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisClient struct {
	client *redis.Client
	logger *zap.Logger
}

func NewRedisClient(cfg *config.Config, logger *zap.Logger) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	logger.Info("Redis connection established", zap.String("addr", cfg.Redis.Addr()))
	return &RedisClient{client: client, logger: logger}, nil
}

func (r *RedisClient) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache marshal error: %w", err)
	}
	return r.client.Set(ctx, key, data, ttl).Err()
}

func (r *RedisClient) Get(ctx context.Context, key string, dest any) error {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func (r *RedisClient) Delete(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisClient) Exists(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, key).Result()
	return n > 0, err
}

func (r *RedisClient) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	return r.client.SetNX(ctx, key, data, ttl).Result()
}

func (r *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

func (r *RedisClient) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return r.client.Expire(ctx, key, ttl).Err()
}

func (r *RedisClient) Client() *redis.Client {
	return r.client
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

const (
	KeySchedule       = "schedule:%s"
	KeyStations       = "stations:all"
	KeyStationLine    = "stations:line:%s"
	KeyFareRules      = "fare:rules"
	KeyUserSession    = "session:user:%s"
	KeyTicketLock     = "lock:ticket:schedule:%s"
	KeySOSActive      = "sos:active:station:%s"
	KeyTokenBlacklist = "blacklist:token:%s"
)

func ScheduleKey(scheduleID string) string {
	return fmt.Sprintf(KeySchedule, scheduleID)
}

func UserSessionKey(userID string) string {
	return fmt.Sprintf(KeyUserSession, userID)
}

func TicketLockKey(scheduleID string) string {
	return fmt.Sprintf(KeyTicketLock, scheduleID)
}

func SOSActiveKey(stationID string) string {
	return fmt.Sprintf(KeySOSActive, stationID)
}

func TokenBlacklistKey(token string) string {
	return fmt.Sprintf(KeyTokenBlacklist, token)
}
