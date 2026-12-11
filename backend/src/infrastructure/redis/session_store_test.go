package redis

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
)

type stubRedisCmdable struct {
	goredis.Cmdable

	setKey   string
	setValue []byte
	setTTL   time.Duration
	setErr   error

	getKey   string
	getValue []byte
	getErr   error

	delKeys []string
	delErr  error
}

func (s *stubRedisCmdable) Set(ctx context.Context, key string, value any, expiration time.Duration) *goredis.StatusCmd {
	s.setKey = key
	if raw, ok := value.([]byte); ok {
		s.setValue = append([]byte(nil), raw...)
	}
	s.setTTL = expiration
	cmd := goredis.NewStatusCmd(ctx)
	if s.setErr != nil {
		cmd.SetErr(s.setErr)
	} else {
		cmd.SetVal("OK")
	}
	return cmd
}

func (s *stubRedisCmdable) Get(ctx context.Context, key string) *goredis.StringCmd {
	s.getKey = key
	cmd := goredis.NewStringCmd(ctx)
	if s.getErr != nil {
		cmd.SetErr(s.getErr)
	} else {
		cmd.SetVal(string(s.getValue))
	}
	return cmd
}

func (s *stubRedisCmdable) Del(ctx context.Context, keys ...string) *goredis.IntCmd {
	s.delKeys = append([]string(nil), keys...)
	cmd := goredis.NewIntCmd(ctx)
	if s.delErr != nil {
		cmd.SetErr(s.delErr)
	} else {
		cmd.SetVal(int64(len(keys)))
	}
	return cmd
}

func TestNewSessionStoreValidation(t *testing.T) {
	if _, err := NewSessionStore(nil, "wasteland:auth:session:"); err == nil {
		t.Fatal("NewSessionStore(nil) expected error, got nil")
	}
	if _, err := newSessionStoreWithCmdable(&stubRedisCmdable{}, ""); err == nil {
		t.Fatal("newSessionStoreWithCmdable(empty prefix) expected error, got nil")
	}
	if _, err := newSessionStoreWithCmdable(&stubRedisCmdable{}, "bad prefix:"); err == nil {
		t.Fatal("newSessionStoreWithCmdable(whitespace prefix) expected error, got nil")
	}
}

func TestSessionStoreSaveGetDelete(t *testing.T) {
	now := time.Date(2026, 12, 10, 14, 30, 0, 123456000, time.UTC)
	ttl := 7 * 24 * time.Hour

	t.Run("Save serializes contract JSON with prefixed key and TTL", func(t *testing.T) {
		stub := &stubRedisCmdable{}
		store, err := newSessionStoreWithCmdable(stub, "wasteland:auth:session:")
		if err != nil {
			t.Fatalf("newSessionStoreWithCmdable() unexpected error: %v", err)
		}

		sess, err := domainauth.NewSession("sid_abc", "usr_01", commonauth.ProviderFeishu, domainauth.SessionProfile{
			DisplayName: "张三",
			AvatarURL:   "https://example.com/a.png",
			Email:       "zhangsan@example.com",
		}, now)
		if err != nil {
			t.Fatalf("NewSession() unexpected error: %v", err)
		}

		if err := store.Save(context.Background(), sess, ttl); err != nil {
			t.Fatalf("Save() unexpected error: %v", err)
		}
		if stub.setKey != "wasteland:auth:session:sid_abc" || stub.setTTL != ttl {
			t.Fatalf("unexpected redis set args: key=%q ttl=%v", stub.setKey, stub.setTTL)
		}

		var decoded map[string]string
		if err := json.Unmarshal(stub.setValue, &decoded); err != nil {
			t.Fatalf("json.Unmarshal(saved) failed: %v", err)
		}
		if decoded["userId"] != "usr_01" || decoded["provider"] != "feishu" ||
			decoded["name"] != "张三" || decoded["avatarUrl"] != "https://example.com/a.png" ||
			decoded["email"] != "zhangsan@example.com" || decoded["createdAt"] != now.Format(time.RFC3339Nano) {
			t.Fatalf("unexpected JSON payload: %+v", decoded)
		}
		if len(decoded) != 6 {
			t.Fatalf("expected exactly 6 fields in Redis payload, got %+v", decoded)
		}
	})

	t.Run("Get restores domain session with matching ID", func(t *testing.T) {
		raw, _ := json.Marshal(map[string]string{
			"userId":    "usr_02",
			"provider":  "feishu",
			"name":      "李四",
			"avatarUrl": "https://example.com/b.png",
			"email":     "lisi@example.com",
			"createdAt": now.Format(time.RFC3339Nano),
		})
		stub := &stubRedisCmdable{getValue: raw}
		store, _ := newSessionStoreWithCmdable(stub, "wasteland:auth:session:")

		sess, err := store.Get(context.Background(), "sid_xyz")
		if err != nil {
			t.Fatalf("Get() unexpected error: %v", err)
		}
		if stub.getKey != "wasteland:auth:session:sid_xyz" {
			t.Fatalf("Get() key = %q, want wasteland:auth:session:sid_xyz", stub.getKey)
		}
		if sess.ID != "sid_xyz" || sess.UserID != "usr_02" || sess.Provider != commonauth.ProviderFeishu ||
			sess.Profile.DisplayName != "李四" || sess.Profile.AvatarURL != "https://example.com/b.png" ||
			sess.Profile.Email != "lisi@example.com" || !sess.CreatedAt.Equal(now) {
			t.Fatalf("unexpected restored session: %+v", sess)
		}
	})

	t.Run("Get maps redis.Nil and corrupted payloads accurately", func(t *testing.T) {
		storeMiss, _ := newSessionStoreWithCmdable(&stubRedisCmdable{getErr: goredis.Nil}, "wasteland:auth:session:")
		if _, err := storeMiss.Get(context.Background(), "sid_missing"); !errors.Is(err, domainauth.ErrSessionNotFound) {
			t.Fatalf("Get(miss) error = %v, want %v", err, domainauth.ErrSessionNotFound)
		}

		storeBadJSON, _ := newSessionStoreWithCmdable(&stubRedisCmdable{getValue: []byte("{broken")}, "wasteland:auth:session:")
		if _, err := storeBadJSON.Get(context.Background(), "sid_bad"); !errors.Is(err, domainauth.ErrInvalidSession) {
			t.Fatalf("Get(bad json) error = %v, want %v", err, domainauth.ErrInvalidSession)
		}

		storeBadTime, _ := newSessionStoreWithCmdable(&stubRedisCmdable{
			getValue: []byte(`{"userId":"usr_1","provider":"feishu","createdAt":"not-a-time"}`),
		}, "wasteland:auth:session:")
		if _, err := storeBadTime.Get(context.Background(), "sid_bad_time"); !errors.Is(err, domainauth.ErrInvalidSession) {
			t.Fatalf("Get(bad time) error = %v, want %v", err, domainauth.ErrInvalidSession)
		}

		redisErr := errors.New("connection reset")
		storeErr, _ := newSessionStoreWithCmdable(&stubRedisCmdable{getErr: redisErr}, "wasteland:auth:session:")
		if _, err := storeErr.Get(context.Background(), "sid_err"); !errors.Is(err, redisErr) {
			t.Fatalf("Get(redis err) error = %v, want wrapped %v", err, redisErr)
		}
	})

	t.Run("Delete removes prefixed key and propagates errors", func(t *testing.T) {
		stub := &stubRedisCmdable{}
		store, _ := newSessionStoreWithCmdable(stub, "wasteland:auth:session:")

		if err := store.Delete(context.Background(), "sid_del"); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}
		if len(stub.delKeys) != 1 || stub.delKeys[0] != "wasteland:auth:session:sid_del" {
			t.Fatalf("unexpected deleted keys: %+v", stub.delKeys)
		}

		delErr := errors.New("redis readonly")
		storeErr, _ := newSessionStoreWithCmdable(&stubRedisCmdable{delErr: delErr}, "wasteland:auth:session:")
		if err := storeErr.Delete(context.Background(), "sid_del"); !errors.Is(err, delErr) {
			t.Fatalf("Delete(err) = %v, want wrapped %v", err, delErr)
		}
	})

	t.Run("Save rejects invalid sessions, non-positive TTL, and propagates store errors", func(t *testing.T) {
		store, _ := newSessionStoreWithCmdable(&stubRedisCmdable{}, "wasteland:auth:session:")

		if err := store.Save(context.Background(), nil, ttl); !errors.Is(err, domainauth.ErrInvalidSession) {
			t.Fatalf("Save(nil) = %v, want %v", err, domainauth.ErrInvalidSession)
		}
		if err := store.Save(context.Background(), &domainauth.Session{ID: "sid_1"}, ttl); !errors.Is(err, domainauth.ErrInvalidSession) {
			t.Fatalf("Save(incomplete) = %v, want %v", err, domainauth.ErrInvalidSession)
		}

		validSess, _ := domainauth.NewSession("sid_1", "usr_1", commonauth.ProviderFeishu, domainauth.SessionProfile{}, now)
		if err := store.Save(context.Background(), validSess, 0); !errors.Is(err, domainauth.ErrInvalidSession) {
			t.Fatalf("Save(ttl=0) = %v, want %v", err, domainauth.ErrInvalidSession)
		}

		setErr := errors.New("redis oom")
		storeErr, _ := newSessionStoreWithCmdable(&stubRedisCmdable{setErr: setErr}, "wasteland:auth:session:")
		if err := storeErr.Save(context.Background(), validSess, ttl); !errors.Is(err, setErr) {
			t.Fatalf("Save(setErr) = %v, want wrapped %v", err, setErr)
		}

		var nilStore *SessionStore
		if err := nilStore.Save(context.Background(), validSess, ttl); err == nil {
			t.Fatal("nilStore.Save() expected error")
		}
		if _, err := nilStore.Get(context.Background(), "sid_1"); err == nil {
			t.Fatal("nilStore.Get() expected error")
		}
		if err := nilStore.Delete(context.Background(), "sid_1"); err == nil {
			t.Fatal("nilStore.Delete() expected error")
		}
	})
}
