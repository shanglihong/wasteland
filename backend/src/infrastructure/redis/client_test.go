package redis

import (
	"context"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/config"
)

func TestBuildOptions(t *testing.T) {
	cfg := config.RedisConfig{
		Host:         "127.0.0.1",
		Port:         6379,
		Username:     "default",
		Password:     "secret",
		DB:           1,
		PoolSize:     25,
		MinIdleConns: 5,
		DialTimeout:  4 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	opts := BuildOptions(cfg)
	if opts.Addr != "127.0.0.1:6379" {
		t.Errorf("Addr = %q, want 127.0.0.1:6379", opts.Addr)
	}
	if opts.Username != "default" || opts.Password != "secret" || opts.DB != 1 {
		t.Errorf("unexpected auth/db options: %+v", opts)
	}
	if opts.PoolSize != 25 || opts.MinIdleConns != 5 {
		t.Errorf("unexpected pool options: PoolSize=%d MinIdleConns=%d", opts.PoolSize, opts.MinIdleConns)
	}
	if opts.DialTimeout != 4*time.Second || opts.ReadTimeout != 2*time.Second || opts.WriteTimeout != 3*time.Second {
		t.Errorf("unexpected timeout options: %+v", opts)
	}
}

func TestNilClientSafety(t *testing.T) {
	var c *Client
	if c.Name() != "redis" {
		t.Errorf("Name() = %q, want redis", c.Name())
	}
	if c.Raw() != nil {
		t.Error("Raw() expected nil on nil client")
	}
	if err := c.Ping(context.Background()); err == nil {
		t.Error("Ping() expected error on nil client, got nil")
	}
	if err := c.Close(); err != nil {
		t.Errorf("Close() unexpected error on nil client: %v", err)
	}
}

func TestNewClientInvalidConfig(t *testing.T) {
	_, err := NewClient(context.Background(), config.RedisConfig{})
	if err == nil {
		t.Error("NewClient() expected validation error on empty config, got nil")
	}
}
