package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	goredis "github.com/redis/go-redis/v9"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
)

var _ domainauth.SessionStore = (*SessionStore)(nil)

// sessionPayloadDO 定义 Redis 中存储的会话 JSON 持久化对象，与领域实体隔离。
type sessionPayloadDO struct {
	UserID      string `json:"userId"`
	Provider    string `json:"provider"`
	DisplayName string `json:"name,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	Email       string `json:"email,omitempty"`
	CreatedAt   string `json:"createdAt"`
}

// SessionStore 基于 Redis 实现认证会话仓储端口（无状态、并发安全）。
type SessionStore struct {
	client    goredis.Cmdable
	keyPrefix string
}

// NewSessionStore 创建 Redis 会话存储适配器。
func NewSessionStore(client *Client, keyPrefix string) (*SessionStore, error) {
	if client == nil || client.Raw() == nil {
		return nil, errors.New("redis client is not initialized")
	}
	return newSessionStoreWithCmdable(client.Raw(), keyPrefix)
}

func newSessionStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*SessionStore, error) {
	if cmd == nil {
		return nil, errors.New("redis command executor is not initialized")
	}
	if keyPrefix == "" || strings.IndexFunc(keyPrefix, unicode.IsSpace) >= 0 {
		return nil, errors.New("redis session key prefix must be non-empty without whitespace")
	}
	return &SessionStore{
		client:    cmd,
		keyPrefix: keyPrefix,
	}, nil
}

// Save 将会话持久化至 Redis 并设置过期时间。
func (s *SessionStore) Save(ctx context.Context, session *domainauth.Session, ttl time.Duration) error {
	if s == nil || s.client == nil {
		return errors.New("redis session store is not initialized")
	}
	if err := session.Validate(); err != nil {
		return err
	}
	if ttl <= 0 {
		return domainauth.ErrInvalidSession
	}

	payload := sessionPayloadDO{
		UserID:      session.UserID,
		Provider:    string(session.Provider),
		DisplayName: session.Profile.DisplayName,
		AvatarURL:   session.Profile.AvatarURL,
		Email:       session.Profile.Email,
		CreatedAt:   session.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal session payload: %w", err)
	}

	if err := s.client.Set(ctx, s.sessionKey(session.ID), raw, ttl).Err(); err != nil {
		return fmt.Errorf("redis set session: %w", err)
	}
	return nil
}

// Get 按 sessionID 从 Redis 读取会话记录。
func (s *SessionStore) Get(ctx context.Context, sessionID string) (*domainauth.Session, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis session store is not initialized")
	}
	if sessionID == "" {
		return nil, domainauth.ErrSessionNotFound
	}

	raw, err := s.client.Get(ctx, s.sessionKey(sessionID)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domainauth.ErrSessionNotFound
		}
		return nil, fmt.Errorf("redis get session: %w", err)
	}

	var payload sessionPayloadDO
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal session payload: %w", domainauth.ErrInvalidSession)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, payload.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse session createdAt: %w", domainauth.ErrInvalidSession)
	}

	return &domainauth.Session{
		ID:       sessionID,
		UserID:   payload.UserID,
		Provider: commonauth.Provider(payload.Provider),
		Profile: domainauth.SessionProfile{
			DisplayName: payload.DisplayName,
			AvatarURL:   payload.AvatarURL,
			Email:       payload.Email,
		},
		CreatedAt: createdAt.UTC(),
	}, nil
}

// Delete 从 Redis 删除指定会话键（天然幂等）。
func (s *SessionStore) Delete(ctx context.Context, sessionID string) error {
	if s == nil || s.client == nil {
		return errors.New("redis session store is not initialized")
	}
	if sessionID == "" {
		return nil
	}

	if err := s.client.Del(ctx, s.sessionKey(sessionID)).Err(); err != nil {
		return fmt.Errorf("redis delete session: %w", err)
	}
	return nil
}

func (s *SessionStore) sessionKey(sessionID string) string {
	return s.keyPrefix + sessionID
}
