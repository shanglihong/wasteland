package mysql

import (
	"context"
	"testing"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

func TestUserRepositoryCredentialLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 30, 0, 0, time.UTC)
	later := now.Add(2 * time.Hour)

	state := newFakeMySQLState()
	client := openFakeClient(t, state)
	repo, err := NewUserRepository(client)
	if err != nil {
		t.Fatalf("NewUserRepository() error: %v", err)
	}

	identity, err := domainuser.NewIdentity("500001", commonauth.ProviderFeishu, "ou_cred_1", "", "", now, now)
	if err != nil {
		t.Fatalf("NewIdentity() error: %v", err)
	}
	u, err := domainuser.NewUser("500001", "凭据测试用户", "", "", domainuser.StatusActive, []domainuser.Identity{identity}, now, now)
	if err != nil {
		t.Fatalf("NewUser() error: %v", err)
	}
	if err := repo.Create(context.Background(), u); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	// 初始查询聚合根无凭据
	loaded, err := repo.FindByUserID(context.Background(), "500001")
	if err != nil {
		t.Fatalf("FindByUserID() error: %v", err)
	}
	if loaded.HasCredential(domainuser.CredentialProviderWeRead) {
		t.Fatalf("expected no credential initially, got %+v", loaded.Credentials)
	}

	// 首次 UpsertCredential
	first, err := domainuser.NewCredential("500001", domainuser.CredentialProviderWeRead, "cipher_v1", "wrk-••••••••1111", now, now)
	if err != nil {
		t.Fatalf("NewCredential(first) error: %v", err)
	}
	if err := repo.UpsertCredential(context.Background(), &first); err != nil {
		t.Fatalf("UpsertCredential(first) error: %v", err)
	}
	if first.ID == 0 {
		t.Fatal("expected first.ID to be populated after insert")
	}

	loaded, err = repo.FindByUserID(context.Background(), "500001")
	if err != nil {
		t.Fatalf("FindByUserID() after insert error: %v", err)
	}
	gotCred, ok := loaded.Credential(domainuser.CredentialProviderWeRead)
	if !ok || gotCred.SecretCiphertext != "cipher_v1" || gotCred.SecretMask != "wrk-••••••••1111" || !gotCred.CreatedAt.Equal(now) {
		t.Fatalf("unexpected loaded credential: (%+v, ok=%v)", gotCred, ok)
	}

	// 二次 UpsertCredential 覆盖密文与摘要并保留首次 CreatedAt
	second, err := domainuser.NewCredential("500001", domainuser.CredentialProviderWeRead, "cipher_v2", "wrk-••••••••2222", later, later)
	if err != nil {
		t.Fatalf("NewCredential(second) error: %v", err)
	}
	if err := repo.UpsertCredential(context.Background(), &second); err != nil {
		t.Fatalf("UpsertCredential(second) error: %v", err)
	}

	loaded, err = repo.FindByIdentity(context.Background(), commonauth.ProviderFeishu, "ou_cred_1")
	if err != nil {
		t.Fatalf("FindByIdentity() after update error: %v", err)
	}
	gotCred, ok = loaded.Credential(domainuser.CredentialProviderWeRead)
	if !ok || gotCred.SecretCiphertext != "cipher_v2" || gotCred.SecretMask != "wrk-••••••••2222" || !gotCred.CreatedAt.Equal(now) || !gotCred.UpdatedAt.Equal(later) {
		t.Fatalf("unexpected updated credential: (%+v, ok=%v)", gotCred, ok)
	}

	// 幂等删除
	if err := repo.DeleteCredential(context.Background(), "500001", domainuser.CredentialProviderWeRead); err != nil {
		t.Fatalf("DeleteCredential() error: %v", err)
	}
	loaded, err = repo.FindByUserID(context.Background(), "500001")
	if err != nil {
		t.Fatalf("FindByUserID() after delete error: %v", err)
	}
	if loaded.HasCredential(domainuser.CredentialProviderWeRead) {
		t.Fatalf("expected credential deleted, got %+v", loaded.Credentials)
	}
	if err := repo.DeleteCredential(context.Background(), "500001", domainuser.CredentialProviderWeRead); err != nil {
		t.Fatalf("second DeleteCredential() should be idempotent, got error: %v", err)
	}
}
