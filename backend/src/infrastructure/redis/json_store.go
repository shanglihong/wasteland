package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

// baseStore 封装 Redis 仓储公共的连接检查、键前缀拼接与基础 JSON 读写能力。
type baseStore struct {
	client    goredis.Cmdable
	keyPrefix string
	name      string
}

func newBaseStore(client *Client, keyPrefix, name string) (baseStore, error) {
	if client == nil || client.Raw() == nil {
		return baseStore{}, errors.New("redis client is not initialized")
	}
	return newBaseStoreWithCmdable(client.Raw(), keyPrefix, name)
}

func newBaseStoreWithCmdable(cmd goredis.Cmdable, keyPrefix, name string) (baseStore, error) {
	if cmd == nil {
		return baseStore{}, errors.New("redis command executor is not initialized")
	}
	if !utils.IsStrictToken(keyPrefix, 0) {
		return baseStore{}, fmt.Errorf("redis %s key prefix must be non-empty without whitespace", name)
	}
	return baseStore{
		client:    cmd,
		keyPrefix: keyPrefix,
		name:      name,
	}, nil
}

func (b *baseStore) ready(fallbackName string) error {
	if b == nil || b.client == nil {
		name := fallbackName
		if b != nil && b.name != "" {
			name = b.name
		}
		return fmt.Errorf("redis %s store is not initialized", name)
	}
	return nil
}

func (b *baseStore) key(suffix string) string {
	return b.keyPrefix + suffix
}

func (b *baseStore) del(ctx context.Context, suffix, op string) error {
	if err := b.ready("redis"); err != nil {
		return err
	}
	if err := b.client.Del(ctx, b.key(suffix)).Err(); err != nil {
		return fmt.Errorf("redis delete %s: %w", op, err)
	}
	return nil
}

func getJSON[T any](
	ctx context.Context,
	b *baseStore,
	suffix string,
	notFoundErr error,
	invalidErr error,
	op string,
) (T, error) {
	var zero T
	if err := b.ready(op); err != nil {
		return zero, err
	}
	raw, err := b.client.Get(ctx, b.key(suffix)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return zero, notFoundErr
		}
		return zero, fmt.Errorf("redis get %s: %w", op, err)
	}
	var payload T
	if err := json.Unmarshal(raw, &payload); err != nil {
		return zero, fmt.Errorf("unmarshal %s: %w", op, invalidErr)
	}
	return payload, nil
}

func setJSON(
	ctx context.Context,
	b *baseStore,
	suffix string,
	payload any,
	ttl time.Duration,
	invalidErr error,
	op string,
) error {
	if err := b.ready(op); err != nil {
		return err
	}
	if ttl <= 0 {
		return invalidErr
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", op, err)
	}
	if err := b.client.Set(ctx, b.key(suffix), raw, ttl).Err(); err != nil {
		return fmt.Errorf("redis set %s: %w", op, err)
	}
	return nil
}

func formatOptionalRFC3339(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func parseOptionalRFC3339(raw string) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	utc := parsed.UTC()
	return &utc, nil
}
