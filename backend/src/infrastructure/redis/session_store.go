package redis

import (
	"context"
	"fmt"
	"time"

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
	base baseStore
}

// NewSessionStore 创建 Redis 会话存储适配器。
func NewSessionStore(client *Client, keyPrefix string) (*SessionStore, error) {
	base, err := newBaseStore(client, keyPrefix, "session")
	if err != nil {
		return nil, err
	}
	return &SessionStore{base: base}, nil
}

func newSessionStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*SessionStore, error) {
	base, err := newBaseStoreWithCmdable(cmd, keyPrefix, "session")
	if err != nil {
		return nil, err
	}
	return &SessionStore{base: base}, nil
}

func (s *SessionStore) store() *baseStore {
	if s == nil {
		return nil
	}
	return &s.base
}

// Save 将会话持久化至 Redis 并设置过期时间。
func (s *SessionStore) Save(ctx context.Context, session *domainauth.Session, ttl time.Duration) error {
	if err := s.store().ready("session"); err != nil {
		return err
	}
	if err := session.Validate(); err != nil {
		return err
	}
	payload := sessionPayloadDO{
		UserID:      session.UserID,
		Provider:    string(session.Provider),
		DisplayName: session.Profile.DisplayName,
		AvatarURL:   session.Profile.AvatarURL,
		Email:       session.Profile.Email,
		CreatedAt:   session.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	return setJSON(ctx, s.store(), session.ID, payload, ttl, domainauth.ErrInvalidSession, "session")
}

// Get 按 sessionID 从 Redis 读取会话记录。
func (s *SessionStore) Get(ctx context.Context, sessionID string) (*domainauth.Session, error) {
	if err := s.store().ready("session"); err != nil {
		return nil, err
	}
	if sessionID == "" {
		return nil, domainauth.ErrSessionNotFound
	}
	payload, err := getJSON[sessionPayloadDO](
		ctx, s.store(), sessionID,
		domainauth.ErrSessionNotFound, domainauth.ErrInvalidSession, "session",
	)
	if err != nil {
		return nil, err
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
	if err := s.store().ready("session"); err != nil {
		return err
	}
	if sessionID == "" {
		return nil
	}
	return s.store().del(ctx, sessionID, "session")
}
