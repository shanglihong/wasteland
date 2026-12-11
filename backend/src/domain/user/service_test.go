package user

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

type stubRepository struct {
	findByUserIDFn   func(ctx context.Context, userID string) (*User, error)
	findByIdentityFn func(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	createFn         func(ctx context.Context, user *User) error
}

func (s *stubRepository) FindByUserID(ctx context.Context, userID string) (*User, error) {
	if s.findByUserIDFn != nil {
		return s.findByUserIDFn(ctx, userID)
	}
	return nil, ErrUserNotFound
}

func (s *stubRepository) FindByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error) {
	if s.findByIdentityFn != nil {
		return s.findByIdentityFn(ctx, provider, openID)
	}
	return nil, ErrUserNotFound
}

func (s *stubRepository) Create(ctx context.Context, user *User) error {
	if s.createFn != nil {
		return s.createFn(ctx, user)
	}
	return nil
}

func TestStatusParseAndValidation(t *testing.T) {
	if s, ok := ParseStatus(" ACTIVE "); !ok || s != StatusActive {
		t.Fatalf("ParseStatus(ACTIVE) = (%q, %v), want (%q, true)", s, ok, StatusActive)
	}
	if s, ok := ParseStatus("disabled"); !ok || s != StatusDisabled {
		t.Fatalf("ParseStatus(disabled) = (%q, %v), want (%q, true)", s, ok, StatusDisabled)
	}
	if _, ok := ParseStatus("unknown"); ok {
		t.Fatal("expected unknown status to be invalid")
	}
}

func TestUserAndIdentityValidation(t *testing.T) {
	now := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)

	id, err := NewIdentity("10001", commonauth.ProviderFeishu, "ou_123", "on_456", "tk_789", now, now)
	if err != nil {
		t.Fatalf("NewIdentity() unexpected error: %v", err)
	}

	u, err := NewUser("10001", " 张三 ", " https://example.com/a.png ", " zhangsan@example.com ", StatusActive, []Identity{id}, now, now)
	if err != nil {
		t.Fatalf("NewUser() unexpected error: %v", err)
	}
	if !u.IsActive() || u.IsDisabled() {
		t.Fatalf("expected user to be active, got status=%q", u.Status)
	}
	if u.DisplayName != "张三" || u.AvatarURL != "https://example.com/a.png" || u.Email != "zhangsan@example.com" {
		t.Fatalf("expected trimmed user fields, got %+v", u)
	}

	// 名称为空或超长
	if _, err := NewUser("10001", "   ", "", "", StatusActive, nil, now, now); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("empty display name error = %v, want ErrInvalidUser", err)
	}
	if _, err := NewUser("10001", strings.Repeat("a", maxDisplayNameLen+1), "", "", StatusActive, nil, now, now); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("overlong display name error = %v, want ErrInvalidUser", err)
	}

	// 非法状态
	if _, err := NewUser("10001", "张三", "", "", Status("deleted"), nil, now, now); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("invalid status error = %v, want ErrInvalidUser", err)
	}

	// 子实体 user_id 不一致
	mismatchIdentity, err := NewIdentity("20002", commonauth.ProviderFeishu, "ou_999", "", "", now, now)
	if err != nil {
		t.Fatalf("NewIdentity() unexpected error: %v", err)
	}
	if _, err := NewUser("10001", "张三", "", "", StatusActive, []Identity{mismatchIdentity}, now, now); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("mismatched identity user_id error = %v, want ErrInvalidIdentity", err)
	}

	// 重复绑定同一 (provider, open_id)
	if _, err := NewUser("10001", "张三", "", "", StatusActive, []Identity{id, id}, now, now); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("duplicate identity error = %v, want ErrInvalidIdentity", err)
	}
}

func TestDomainServiceCreateUser(t *testing.T) {
	now := time.Date(2026, 12, 11, 6, 30, 0, 0, time.UTC)

	t.Run("creates user with identity and default active status", func(t *testing.T) {
		var saved *User
		repo := &stubRepository{
			createFn: func(_ context.Context, u *User) error {
				u.ID = 42
				if len(u.Identities) == 1 {
					u.Identities[0].ID = 99
				}
				saved = u
				return nil
			},
		}
		svc := NewDomainService(repo, func() (string, error) {
			return "1234567890", nil
		})

		created, err := svc.CreateUser(context.Background(), CreateUserInput{
			DisplayName: " 飞书测试用户 ",
			AvatarURL:   "https://example.com/avatar.png",
			Email:       "test@example.com",
			Identity: &IdentityInput{
				Provider:  commonauth.ProviderFeishu,
				OpenID:    "ou_abc",
				UnionID:   "on_def",
				TenantKey: "tk_ghi",
			},
		}, now)
		if err != nil {
			t.Fatalf("CreateUser() unexpected error: %v", err)
		}
		if saved == nil || created.ID != 42 || created.UserID != "1234567890" || created.Status != StatusActive {
			t.Fatalf("unexpected created user: %+v", created)
		}
		if len(created.Identities) != 1 || created.Identities[0].UserID != "1234567890" || created.Identities[0].OpenID != "ou_abc" {
			t.Fatalf("unexpected created identities: %+v", created.Identities)
		}
	})

	t.Run("creates user without identity", func(t *testing.T) {
		repo := &stubRepository{}
		svc := NewDomainService(repo, func() (string, error) { return "200001", nil })

		created, err := svc.CreateUser(context.Background(), CreateUserInput{
			DisplayName: "系统用户",
		}, now)
		if err != nil {
			t.Fatalf("CreateUser() unexpected error: %v", err)
		}
		if created.UserID != "200001" || len(created.Identities) != 0 {
			t.Fatalf("unexpected created user: %+v", created)
		}
	})

	t.Run("propagates identity conflict", func(t *testing.T) {
		repo := &stubRepository{
			createFn: func(_ context.Context, _ *User) error {
				return ErrIdentityAlreadyBound
			},
		}
		svc := NewDomainService(repo, func() (string, error) { return "200002", nil })

		_, err := svc.CreateUser(context.Background(), CreateUserInput{
			DisplayName: "重复绑定用户",
			Identity: &IdentityInput{
				Provider: commonauth.ProviderFeishu,
				OpenID:   "ou_dup",
			},
		}, now)
		if !errors.Is(err, ErrIdentityAlreadyBound) {
			t.Fatalf("CreateUser() error = %v, want ErrIdentityAlreadyBound", err)
		}
	})

	t.Run("returns internal error when id generator yields invalid user_id", func(t *testing.T) {
		called := false
		repo := &stubRepository{
			createFn: func(_ context.Context, _ *User) error {
				called = true
				return nil
			},
		}
		svc := NewDomainService(repo, func() (string, error) { return " bad id ", nil })

		_, err := svc.CreateUser(context.Background(), CreateUserInput{
			DisplayName: "合法昵称",
		}, now)
		if err == nil {
			t.Fatal("expected error for invalid generated user_id, got nil")
		}
		if errors.Is(err, ErrInvalidUser) || errors.Is(err, ErrInvalidIdentity) {
			t.Fatalf("invalid generated user_id must not be mapped as client ErrInvalidUser/ErrInvalidIdentity, got %v", err)
		}
		if called {
			t.Fatal("expected repository.Create not to be called when id generator fails")
		}
	})

	t.Run("rejects invalid identity input before repository call", func(t *testing.T) {
		called := false
		repo := &stubRepository{
			createFn: func(_ context.Context, _ *User) error {
				called = true
				return nil
			},
		}
		svc := NewDomainService(repo, func() (string, error) { return "200003", nil })

		_, err := svc.CreateUser(context.Background(), CreateUserInput{
			DisplayName: "非法身份",
			Identity: &IdentityInput{
				Provider: commonauth.Provider("invalid"),
				OpenID:   "ou_1",
			},
		}, now)
		if !errors.Is(err, ErrInvalidIdentity) {
			t.Fatalf("CreateUser() error = %v, want ErrInvalidIdentity", err)
		}
		if called {
			t.Fatal("expected repository.Create not to be called on invalid input")
		}
	})
}

func TestDomainServiceQueries(t *testing.T) {
	now := time.Date(2026, 12, 11, 7, 0, 0, 0, time.UTC)
	validUser, err := NewUser("300001", "李四", "", "", StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser() unexpected error: %v", err)
	}

	repo := &stubRepository{
		findByUserIDFn: func(_ context.Context, userID string) (*User, error) {
			if userID == "300001" {
				return validUser, nil
			}
			return nil, ErrUserNotFound
		},
		findByIdentityFn: func(_ context.Context, provider commonauth.Provider, openID string) (*User, error) {
			if provider == commonauth.ProviderFeishu && openID == "ou_hit" {
				return validUser, nil
			}
			return nil, ErrUserNotFound
		},
	}
	svc := NewDomainService(repo, nil)

	if _, err := svc.GetByUserID(context.Background(), "  "); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("GetByUserID(empty) error = %v, want ErrInvalidUser", err)
	}
	if _, err := svc.GetByUserID(context.Background(), "not_found"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetByUserID(not_found) error = %v, want ErrUserNotFound", err)
	}
	got, err := svc.GetByUserID(context.Background(), " 300001 ")
	if err != nil || got.UserID != "300001" {
		t.Fatalf("GetByUserID(300001) = (%+v, %v)", got, err)
	}

	if _, err := svc.GetByIdentity(context.Background(), commonauth.Provider("bad"), "ou_hit"); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("GetByIdentity(bad provider) error = %v, want ErrInvalidIdentity", err)
	}
	if _, err := svc.GetByIdentity(context.Background(), commonauth.ProviderFeishu, " "); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("GetByIdentity(empty openID) error = %v, want ErrInvalidIdentity", err)
	}
	gotByIdentity, err := svc.GetByIdentity(context.Background(), commonauth.ProviderFeishu, "ou_hit")
	if err != nil || gotByIdentity.UserID != "300001" {
		t.Fatalf("GetByIdentity(hit) = (%+v, %v)", gotByIdentity, err)
	}

	corruptedSvc := NewDomainService(&stubRepository{
		findByUserIDFn: func(_ context.Context, _ string) (*User, error) {
			return &User{UserID: "300001", Status: Status("broken")}, nil
		},
	}, nil)
	if _, err := corruptedSvc.GetByUserID(context.Background(), "300001"); err == nil || errors.Is(err, ErrInvalidUser) {
		t.Fatalf("GetByUserID(corrupted record) error = %v, want non-sentinel internal error", err)
	}
}
