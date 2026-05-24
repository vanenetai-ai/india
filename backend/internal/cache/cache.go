package cache

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/india/betting/internal/config"
)

// Cache 抽象缓存接口；Redis 关闭时使用 NopCache 退化
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, val string, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Incr(ctx context.Context, key string) (int64, error)
	IncrBy(ctx context.Context, key string, delta int64) (int64, error)
	IncrByFloat(ctx context.Context, key string, delta float64) (float64, error)
	Expire(ctx context.Context, key string, ttl time.Duration) error
	SAdd(ctx context.Context, key string, members ...string) error
	SMembers(ctx context.Context, key string) ([]string, error)
	Exists(ctx context.Context, key string) (bool, error)
	Ping(ctx context.Context) error
	Close() error
}

// ErrMiss 标准未命中错误
var ErrMiss = errors.New("cache miss")

// =====================================================
// Redis 实现
// =====================================================

type redisCache struct {
	cli *redis.Client
}

// NewFromConfig 根据配置返回 Cache（Redis 或 Nop）
func NewFromConfig(cfg *config.Config) Cache {
	if !cfg.RedisEnabled || cfg.RedisAddr == "" {
		log.Println("[cache] redis disabled, using NopCache")
		return NopCache{}
	}
	cli := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisAddr,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDB,
		PoolSize:     cfg.RedisPoolSize,
		MinIdleConns: 5,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
	c := &redisCache{cli: cli}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		log.Printf("[cache] redis ping failed: %v, fallback to NopCache", err)
		_ = cli.Close()
		return NopCache{}
	}
	log.Printf("[cache] redis connected addr=%s db=%d", cfg.RedisAddr, cfg.RedisDB)
	return c
}

func (c *redisCache) Get(ctx context.Context, key string) (string, error) {
	v, err := c.cli.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrMiss
	}
	return v, err
}

func (c *redisCache) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return c.cli.Set(ctx, key, val, ttl).Err()
}

func (c *redisCache) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.cli.Del(ctx, keys...).Err()
}

func (c *redisCache) Incr(ctx context.Context, key string) (int64, error) {
	return c.cli.Incr(ctx, key).Result()
}

func (c *redisCache) IncrBy(ctx context.Context, key string, delta int64) (int64, error) {
	return c.cli.IncrBy(ctx, key, delta).Result()
}

func (c *redisCache) IncrByFloat(ctx context.Context, key string, delta float64) (float64, error) {
	return c.cli.IncrByFloat(ctx, key, delta).Result()
}

func (c *redisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.cli.Expire(ctx, key, ttl).Err()
}

func (c *redisCache) SAdd(ctx context.Context, key string, members ...string) error {
	if len(members) == 0 {
		return nil
	}
	args := make([]interface{}, len(members))
	for i, m := range members {
		args[i] = m
	}
	return c.cli.SAdd(ctx, key, args...).Err()
}

func (c *redisCache) SMembers(ctx context.Context, key string) ([]string, error) {
	return c.cli.SMembers(ctx, key).Result()
}

func (c *redisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.cli.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (c *redisCache) Ping(ctx context.Context) error {
	return c.cli.Ping(ctx).Err()
}

func (c *redisCache) Close() error { return c.cli.Close() }

// =====================================================
// Nop 实现：Redis 不可用时使用，保证业务可降级运行
// =====================================================

type NopCache struct{}

func (NopCache) Get(context.Context, string) (string, error) { return "", ErrMiss }
func (NopCache) Set(context.Context, string, string, time.Duration) error {
	return nil
}
func (NopCache) Del(context.Context, ...string) error                                 { return nil }
func (NopCache) Incr(context.Context, string) (int64, error)                          { return 0, nil }
func (NopCache) IncrBy(context.Context, string, int64) (int64, error)                 { return 0, nil }
func (NopCache) IncrByFloat(context.Context, string, float64) (float64, error)        { return 0, nil }
func (NopCache) Expire(context.Context, string, time.Duration) error                  { return nil }
func (NopCache) SAdd(context.Context, string, ...string) error                        { return nil }
func (NopCache) SMembers(context.Context, string) ([]string, error)                   { return nil, nil }
func (NopCache) Exists(context.Context, string) (bool, error)                         { return false, nil }
func (NopCache) Ping(context.Context) error                                           { return nil }
func (NopCache) Close() error                                                         { return nil }

// =====================================================
// Key 生成器（统一前缀，避免和其他业务冲突）
// =====================================================

const KeyPrefix = "india:"

func KeyTokenBlacklist(tokenID string) string  { return KeyPrefix + "token:bl:" + tokenID }
func KeyDailyRecharge(date string) string      { return KeyPrefix + "fin:recharge:" + date }
func KeyDailyWithdraw(date string) string      { return KeyPrefix + "fin:withdraw:" + date }
func KeyUserStreak(userID string) string       { return KeyPrefix + "streak:" + userID }
func KeyRateLimitLogin(ip string) string       { return KeyPrefix + "rl:login:" + ip }
func KeyRateLimitBet(userID string) string     { return KeyPrefix + "rl:bet:" + userID }
func KeyRelatedUserGroup(deviceIP string) string { return KeyPrefix + "rel:" + deviceIP }
