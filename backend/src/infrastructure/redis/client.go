package redis

import (
	"context"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
)

var _ commonhealth.DependencyChecker = (*Client)(nil)

// Client 封装基于 go-redis/v9 的并发安全 Redis 连接池客户端。
type Client struct {
	raw *goredis.Client
}

// BuildOptions 将公共 RedisConfig 转换为 go-redis 客户端连接选项。
func BuildOptions(cfg config.RedisConfig) *goredis.Options {
	return &goredis.Options{
		Addr:         cfg.Addr(),
		Username:     cfg.Username,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
}

// NewClient 初始化 Redis 客户端并执行启动期连通性校验。
func NewClient(ctx context.Context, cfg config.RedisConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate redis config: %w", err)
	}

	raw := goredis.NewClient(BuildOptions(cfg))

	pingCtx, cancel := context.WithTimeout(ctx, cfg.DialTimeout)
	defer cancel()

	if err := raw.Ping(pingCtx).Err(); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &Client{raw: raw}, nil
}

// Name 返回健康探针依赖名称。
func (c *Client) Name() string {
	return "redis"
}

// Raw 返回底层的 *redis.Client 实例（并发安全）。
func (c *Client) Raw() *goredis.Client {
	if c == nil {
		return nil
	}
	return c.raw
}

// Ping 检测 Redis 服务可用性。
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.raw == nil {
		return errors.New("redis client is not initialized")
	}
	return c.raw.Ping(ctx).Err()
}

// Close 释放 Redis 连接池资源。
func (c *Client) Close() error {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.Close()
}
