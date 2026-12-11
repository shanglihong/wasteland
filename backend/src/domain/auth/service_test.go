package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

type stubSessionStore struct {
	savedSession *Session
	savedTTL     time.Duration
	saveErr      error

	getSession *Session
	getErr     error
	getCalls   int
	gotID      string

	deleteErr   error
	deleteCalls int
	deletedID   string
}

func (s *stubSessionStore) Save(_ context.Context, session *Session, ttl time.Duration) error {
	s.savedSession = session
	s.savedTTL = ttl
	return s.saveErr
}

func (s *stubSessionStore) Get(_ context.Context, sessionID string) (*Session, error) {
	s.getCalls++
	s.gotID = sessionID
	return s.getSession, s.getErr
}

func (s *stubSessionStore) Delete(_ context.Context, sessionID string) error {
	s.deleteCalls++
	s.deletedID = sessionID
	return s.deleteErr
}

func TestNewSessionValidation(t *testing.T) {
	createdAt := time.Date(2026, 12, 10, 14, 0, 0, 0, time.FixedZone("CST", 8*3600))

	sess, err := NewSession("sid_123", "usr_001", commonauth.ProviderFeishu, SessionProfile{
		DisplayName: " 张三 ",
		AvatarURL:   " https://example.com/a.png ",
		Email:       " zhangsan@example.com ",
	}, createdAt)
	if err != nil {
		t.Fatalf("NewSession() unexpected error: %v", err)
	}
	if sess.ID != "sid_123" || sess.UserID != "usr_001" || sess.Provider != commonauth.ProviderFeishu ||
		sess.Profile.DisplayName != "张三" || sess.Profile.AvatarURL != "https://example.com/a.png" || sess.Profile.Email != "zhangsan@example.com" {
		t.Fatalf("unexpected session fields: %+v", sess)
	}
	if sess.CreatedAt.Location() != time.UTC {
		t.Fatalf("expected CreatedAt in UTC, got %v", sess.CreatedAt.Location())
	}

	invalidCases := []struct {
		name      string
		id        string
		userID    string
		provider  commonauth.Provider
		createdAt time.Time
	}{
		{"empty id", "", "usr_1", commonauth.ProviderFeishu, createdAt},
		{"id with leading whitespace", " sid_1", "usr_1", commonauth.ProviderFeishu, createdAt},
		{"id with inner whitespace", "sid 1", "usr_1", commonauth.ProviderFeishu, createdAt},
		{"empty userID", "sid_1", "", commonauth.ProviderFeishu, createdAt},
		{"userID with whitespace", "sid_1", " usr_1 ", commonauth.ProviderFeishu, createdAt},
		{"invalid provider", "sid_1", "usr_1", commonauth.Provider("invalid"), createdAt},
		{"zero time", "sid_1", "usr_1", commonauth.ProviderFeishu, time.Time{}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewSession(tc.id, tc.userID, tc.provider, SessionProfile{}, tc.createdAt); !errors.Is(err, ErrInvalidSession) {
				t.Fatalf("NewSession() error = %v, want %v", err, ErrInvalidSession)
			}
		})
	}

	var nilSession *Session
	if err := nilSession.Validate(); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("nil Session.Validate() = %v, want %v", err, ErrInvalidSession)
	}
}

func TestNewOAuthIdentity(t *testing.T) {
	id, err := NewOAuthIdentity(
		commonauth.ProviderFeishu,
		" ou_123 ",
		" on_456 ",
		" tk_789 ",
		" 张三 ",
		" https://example.com/a.png ",
		" zhangsan@example.com ",
	)
	if err != nil {
		t.Fatalf("NewOAuthIdentity() unexpected error: %v", err)
	}
	if id.OpenID != "ou_123" || id.UnionID != "on_456" || id.TenantKey != "tk_789" ||
		id.DisplayName != "张三" || id.AvatarURL != "https://example.com/a.png" || id.Email != "zhangsan@example.com" {
		t.Fatalf("unexpected normalized OAuthIdentity: %+v", id)
	}

	if _, err := NewOAuthIdentity(commonauth.ProviderFeishu, "  ", "", "", "", "", ""); !errors.Is(err, ErrInvalidOAuthIdentity) {
		t.Fatalf("expected ErrInvalidOAuthIdentity for blank openID, got %v", err)
	}
	if _, err := NewOAuthIdentity(commonauth.ProviderFeishu, "ou 123", "", "", "", "", ""); !errors.Is(err, ErrInvalidOAuthIdentity) {
		t.Fatalf("expected ErrInvalidOAuthIdentity for openID with inner whitespace, got %v", err)
	}
	if _, err := NewOAuthIdentity(commonauth.Provider("unknown"), "ou_1", "", "", "", "", ""); !errors.Is(err, ErrInvalidOAuthIdentity) {
		t.Fatalf("expected ErrInvalidOAuthIdentity for invalid provider, got %v", err)
	}
}

func TestDomainServiceUninitializedStore(t *testing.T) {
	svc := NewDomainService(nil, nil)

	if _, err := svc.IssueSession(context.Background(), "usr_1", commonauth.ProviderFeishu, SessionProfile{}, time.Hour, time.Now()); err == nil {
		t.Fatal("IssueSession() expected error when store is nil")
	}
	if _, err := svc.VerifySession(context.Background(), "sid_1"); err == nil {
		t.Fatal("VerifySession() expected error when store is nil")
	}
	if err := svc.RevokeSession(context.Background(), "sid_1"); err == nil {
		t.Fatal("RevokeSession() expected error when store is nil")
	}
}

func TestDomainServiceIssueSession(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	ttl := 7 * 24 * time.Hour

	t.Run("issues and persists session with deterministic token generator", func(t *testing.T) {
		store := &stubSessionStore{}
		svc := NewDomainService(store, func() (string, error) { return "fixed_opaque_token", nil })

		sess, err := svc.IssueSession(context.Background(), "usr_01", commonauth.ProviderFeishu, SessionProfile{DisplayName: "张三"}, ttl, now)
		if err != nil {
			t.Fatalf("IssueSession() unexpected error: %v", err)
		}
		if sess.ID != "fixed_opaque_token" || sess.UserID != "usr_01" || sess.Provider != commonauth.ProviderFeishu || sess.Profile.DisplayName != "张三" || !sess.CreatedAt.Equal(now) {
			t.Fatalf("unexpected issued session: %+v", sess)
		}
		if store.savedSession != sess || store.savedTTL != ttl {
			t.Fatalf("unexpected saved store state: session=%+v ttl=%v", store.savedSession, store.savedTTL)
		}
	})

	t.Run("uses default CSPRNG token generator when nil", func(t *testing.T) {
		store := &stubSessionStore{}
		svc := NewDomainService(store, nil)

		sess, err := svc.IssueSession(context.Background(), "usr_02", commonauth.ProviderFeishu, SessionProfile{}, ttl, time.Time{})
		if err != nil {
			t.Fatalf("IssueSession() unexpected error: %v", err)
		}
		if len(sess.ID) != 43 || sess.CreatedAt.IsZero() {
			t.Fatalf("unexpected default generated session: %+v", sess)
		}
	})

	t.Run("rejects invalid arguments before invoking generator or store", func(t *testing.T) {
		store := &stubSessionStore{}
		genCalled := false
		svc := NewDomainService(store, func() (string, error) {
			genCalled = true
			return "tok", nil
		})

		if _, err := svc.IssueSession(context.Background(), "", commonauth.ProviderFeishu, SessionProfile{}, ttl, now); !errors.Is(err, ErrInvalidSession) {
			t.Fatalf("expected ErrInvalidSession for empty userID, got %v", err)
		}
		if _, err := svc.IssueSession(context.Background(), " usr_1 ", commonauth.ProviderFeishu, SessionProfile{}, ttl, now); !errors.Is(err, ErrInvalidSession) {
			t.Fatalf("expected ErrInvalidSession for userID with whitespace, got %v", err)
		}
		if _, err := svc.IssueSession(context.Background(), "usr_1", commonauth.Provider("bad"), SessionProfile{}, ttl, now); !errors.Is(err, ErrInvalidSession) {
			t.Fatalf("expected ErrInvalidSession for invalid provider, got %v", err)
		}
		if _, err := svc.IssueSession(context.Background(), "usr_1", commonauth.ProviderFeishu, SessionProfile{}, 0, now); !errors.Is(err, ErrInvalidSession) {
			t.Fatalf("expected ErrInvalidSession for zero ttl, got %v", err)
		}
		if genCalled || store.savedSession != nil {
			t.Fatal("generator and store should not be called on invalid inputs")
		}
	})

	t.Run("rejects invalid token from generator before saving", func(t *testing.T) {
		store := &stubSessionStore{}
		svc := NewDomainService(store, func() (string, error) { return " bad token ", nil })

		if _, err := svc.IssueSession(context.Background(), "usr_1", commonauth.ProviderFeishu, SessionProfile{}, ttl, now); !errors.Is(err, ErrInvalidSession) {
			t.Fatalf("expected ErrInvalidSession for invalid generated token, got %v", err)
		}
		if store.savedSession != nil {
			t.Fatal("store.Save should not be called when generated token is invalid")
		}
	})

	t.Run("propagates token generator and store errors", func(t *testing.T) {
		genErr := errors.New("entropy failed")
		svc1 := NewDomainService(&stubSessionStore{}, func() (string, error) { return "", genErr })
		if _, err := svc1.IssueSession(context.Background(), "usr_1", commonauth.ProviderFeishu, SessionProfile{}, ttl, now); !errors.Is(err, genErr) {
			t.Fatalf("expected wrapped genErr, got %v", err)
		}

		storeErr := errors.New("redis down")
		svc2 := NewDomainService(&stubSessionStore{saveErr: storeErr}, func() (string, error) { return "tok", nil })
		if _, err := svc2.IssueSession(context.Background(), "usr_1", commonauth.ProviderFeishu, SessionProfile{}, ttl, now); !errors.Is(err, storeErr) {
			t.Fatalf("expected wrapped storeErr, got %v", err)
		}
	})
}

func TestDomainServiceVerifySession(t *testing.T) {
	validSession, err := NewSession("sid_valid", "usr_1", commonauth.ProviderFeishu, SessionProfile{}, time.Now().UTC())
	if err != nil {
		t.Fatalf("NewSession() unexpected error: %v", err)
	}

	t.Run("returns valid session from store", func(t *testing.T) {
		store := &stubSessionStore{getSession: validSession}
		svc := NewDomainService(store, nil)

		got, err := svc.VerifySession(context.Background(), "sid_valid")
		if err != nil {
			t.Fatalf("VerifySession() unexpected error: %v", err)
		}
		if got != validSession || store.getCalls != 1 || store.gotID != "sid_valid" {
			t.Fatalf("unexpected verify result: session=%+v calls=%d gotID=%q", got, store.getCalls, store.gotID)
		}
	})

	t.Run("rejects empty or whitespace-padded sessionID without calling store", func(t *testing.T) {
		store := &stubSessionStore{getSession: validSession}
		svc := NewDomainService(store, nil)

		for _, raw := range []string{"", "   ", " sid_valid ", "sid valid"} {
			if _, err := svc.VerifySession(context.Background(), raw); !errors.Is(err, ErrSessionNotFound) {
				t.Fatalf("VerifySession(%q) error = %v, want %v", raw, err, ErrSessionNotFound)
			}
		}
		if store.getCalls != 0 {
			t.Fatalf("store.Get should not be called for invalid sessionID, got %d calls", store.getCalls)
		}
	})

	t.Run("returns ErrSessionNotFound when store misses session", func(t *testing.T) {
		store := &stubSessionStore{getErr: ErrSessionNotFound}
		svc := NewDomainService(store, nil)

		if _, err := svc.VerifySession(context.Background(), "sid_missing"); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("VerifySession(missing) error = %v, want %v", err, ErrSessionNotFound)
		}
		if store.getCalls != 1 || store.gotID != "sid_missing" {
			t.Fatalf("unexpected store lookup: calls=%d gotID=%q", store.getCalls, store.gotID)
		}
	})

	t.Run("treats corrupted or mismatched stored session as not found", func(t *testing.T) {
		corruptedStore := &stubSessionStore{
			getSession: &Session{ID: "sid_bad", UserID: "", Provider: commonauth.ProviderFeishu},
		}
		svc1 := NewDomainService(corruptedStore, nil)
		if _, err := svc1.VerifySession(context.Background(), "sid_bad"); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("VerifySession(corrupted) error = %v, want %v", err, ErrSessionNotFound)
		}

		mismatchedStore := &stubSessionStore{getSession: validSession}
		svc2 := NewDomainService(mismatchedStore, nil)
		if _, err := svc2.VerifySession(context.Background(), "sid_other"); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("VerifySession(mismatched id) error = %v, want %v", err, ErrSessionNotFound)
		}

		invalidPayloadStore := &stubSessionStore{getErr: ErrInvalidSession}
		svc3 := NewDomainService(invalidPayloadStore, nil)
		if _, err := svc3.VerifySession(context.Background(), "sid_corrupt_json"); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("VerifySession(ErrInvalidSession) error = %v, want %v", err, ErrSessionNotFound)
		}
	})

	t.Run("propagates underlying store error", func(t *testing.T) {
		storeErr := errors.New("redis timeout")
		store := &stubSessionStore{getErr: storeErr}
		svc := NewDomainService(store, nil)

		if _, err := svc.VerifySession(context.Background(), "sid_1"); !errors.Is(err, storeErr) {
			t.Fatalf("expected wrapped storeErr, got %v", err)
		}
	})
}

func TestDomainServiceRevokeSession(t *testing.T) {
	t.Run("deletes session with exact id", func(t *testing.T) {
		store := &stubSessionStore{}
		svc := NewDomainService(store, nil)

		if err := svc.RevokeSession(context.Background(), "sid_del"); err != nil {
			t.Fatalf("RevokeSession() unexpected error: %v", err)
		}
		if store.deleteCalls != 1 || store.deletedID != "sid_del" {
			t.Fatalf("unexpected delete call: calls=%d id=%q", store.deleteCalls, store.deletedID)
		}
	})

	t.Run("is idempotent for empty, whitespace, and missing session", func(t *testing.T) {
		store := &stubSessionStore{deleteErr: ErrSessionNotFound}
		svc := NewDomainService(store, nil)

		for _, raw := range []string{"", "   ", " sid_del "} {
			if err := svc.RevokeSession(context.Background(), raw); err != nil {
				t.Fatalf("RevokeSession(%q) unexpected error: %v", raw, err)
			}
		}
		if store.deleteCalls != 0 {
			t.Fatalf("store.Delete should not be called for invalid id, got %d", store.deleteCalls)
		}

		if err := svc.RevokeSession(context.Background(), "sid_missing"); err != nil {
			t.Fatalf("RevokeSession(missing) unexpected error: %v", err)
		}
		if store.deleteCalls != 1 || store.deletedID != "sid_missing" {
			t.Fatalf("expected 1 delete call for sid_missing, got calls=%d id=%q", store.deleteCalls, store.deletedID)
		}
	})

	t.Run("propagates underlying delete error", func(t *testing.T) {
		storeErr := errors.New("redis connection refused")
		store := &stubSessionStore{deleteErr: storeErr}
		svc := NewDomainService(store, nil)

		if err := svc.RevokeSession(context.Background(), "sid_1"); !errors.Is(err, storeErr) {
			t.Fatalf("expected wrapped storeErr, got %v", err)
		}
	})
}
