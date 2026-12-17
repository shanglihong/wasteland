package user

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestValidateAndMaskCredentialSecret(t *testing.T) {
	if p, ok := ParseCredentialProvider(" WEREAD "); !ok || p != CredentialProviderWeRead {
		t.Fatalf("ParseCredentialProvider(WEREAD) = (%q, %v), want (%q, true)", p, ok, CredentialProviderWeRead)
	}
	if _, ok := ParseCredentialProvider("unknown"); ok {
		t.Fatal("expected unknown credential provider to be invalid")
	}

	validCases := []struct {
		raw      string
		wantNorm string
		wantMask string
	}{
		{"wrk-1234567890abcd", "wrk-1234567890abcd", "wrk-••••••••abcd"},
		{"  wrk-abcdefgh  ", "wrk-abcdefgh", "wrk-••••••••efgh"},
		{"wrk-1234", "wrk-1234", "wrk-••••"},
	}
	for _, tc := range validCases {
		got, err := ValidateCredentialSecret(CredentialProviderWeRead, tc.raw)
		if err != nil {
			t.Fatalf("ValidateCredentialSecret(%q) unexpected error: %v", tc.raw, err)
		}
		if got != tc.wantNorm {
			t.Fatalf("ValidateCredentialSecret(%q) = %q, want %q", tc.raw, got, tc.wantNorm)
		}
		if mask := MaskCredentialSecret(CredentialProviderWeRead, got); mask != tc.wantMask {
			t.Fatalf("MaskCredentialSecret(%q) = %q, want %q", got, mask, tc.wantMask)
		}
	}

	invalidCases := []string{
		"",
		"   ",
		"sk-12345678",
		"wrk-123",
		"wrk-abc def123",
		"wrk-abc\ndef123",
		"wrk-" + strings.Repeat("a", 260),
	}
	for _, raw := range invalidCases {
		if _, err := ValidateCredentialSecret(CredentialProviderWeRead, raw); !errors.Is(err, ErrInvalidCredentialSecret) {
			t.Fatalf("ValidateCredentialSecret(%q) error = %v, want ErrInvalidCredentialSecret", raw, err)
		}
	}
}

func TestUserAggregateCredentialLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 30, 0, 0, time.UTC)
	baseUser, err := NewUser("100001", "聚合用户", "", "", StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser() error: %v", err)
	}

	storedCreds := make(map[CredentialProvider]Credential)
	repo := &stubRepository{
		findByUserIDFn: func(_ context.Context, userID string) (*User, error) {
			if userID != "100001" {
				return nil, ErrUserNotFound
			}
			copied := *baseUser
			if len(storedCreds) > 0 {
				creds := make([]Credential, 0, len(storedCreds))
				for _, c := range storedCreds {
					c.Secret = "" // 模拟持久化层不存明文
					creds = append(creds, c)
				}
				copied.Credentials = creds
			}
			return &copied, nil
		},
		upsertCredFn: func(_ context.Context, cred *Credential) error {
			copied := *cred
			if existing, ok := storedCreds[cred.Provider]; ok {
				copied.ID = existing.ID
				copied.CreatedAt = existing.CreatedAt
			} else {
				copied.ID = uint64(len(storedCreds) + 1)
			}
			storedCreds[cred.Provider] = copied
			cred.ID = copied.ID
			return nil
		},
		deleteCredFn: func(_ context.Context, userID string, provider CredentialProvider) error {
			if userID == "100001" {
				delete(storedCreds, provider)
			}
			return nil
		},
	}

	svc := NewDomainService(repo, "domain-test-master-key")

	// 初始查询聚合根未绑定
	u, err := svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("initial GetByUserID() error: %v", err)
	}
	if u.HasCredential(CredentialProviderWeRead) {
		t.Fatalf("expected user initially unbound, got %+v", u.Credentials)
	}

	// 首次绑定微信读书密钥
	rawKey := "wrk-secretkey9876"
	cred, err := svc.BindCredential(context.Background(), "100001", CredentialProviderWeRead, " "+rawKey+" ", now)
	if err != nil {
		t.Fatalf("BindCredential() unexpected error: %v", err)
	}
	if cred.Provider != CredentialProviderWeRead || cred.SecretMask != "wrk-••••••••9876" || cred.Secret != rawKey {
		t.Fatalf("unexpected bound credential: %+v", cred)
	}
	if cred.SecretCiphertext == rawKey || strings.Contains(cred.SecretCiphertext, rawKey) {
		t.Fatalf("expected encrypted ciphertext, got plaintext leak: %q", cred.SecretCiphertext)
	}

	// 通过聚合根 GetByUserID 一次查询获取绑定摘要与自动解密后的明文
	u, err = svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("GetByUserID() after bind error: %v", err)
	}
	loadedCred, ok := u.Credential(CredentialProviderWeRead)
	if !ok || loadedCred.Secret != rawKey || loadedCred.SecretMask != "wrk-••••••••9876" {
		t.Fatalf("unexpected hydrated credential: (%+v, ok=%v)", loadedCred, ok)
	}

	// 更换密钥
	later := now.Add(time.Hour)
	updatedKey := "wrk-newsecret4321"
	updated, err := svc.BindCredential(context.Background(), "100001", CredentialProviderWeRead, updatedKey, later)
	if err != nil {
		t.Fatalf("BindCredential(update) unexpected error: %v", err)
	}
	if updated.SecretMask != "wrk-••••••••4321" || !updated.UpdatedAt.Equal(later) {
		t.Fatalf("unexpected updated credential: %+v", updated)
	}
	u, err = svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("GetByUserID() after update error: %v", err)
	}
	loadedCred, ok = u.Credential(CredentialProviderWeRead)
	if !ok || loadedCred.Secret != updatedKey {
		t.Fatalf("expected decrypted updated key %q, got (%+v, ok=%v)", updatedKey, loadedCred, ok)
	}

	// 幂等解绑
	if err := svc.UnbindCredential(context.Background(), "100001", CredentialProviderWeRead); err != nil {
		t.Fatalf("UnbindCredential() unexpected error: %v", err)
	}
	u, err = svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("GetByUserID() after unbind error: %v", err)
	}
	if u.HasCredential(CredentialProviderWeRead) {
		t.Fatalf("expected unbound after delete, got %+v", u.Credentials)
	}
	if err := svc.UnbindCredential(context.Background(), "100001", CredentialProviderWeRead); err != nil {
		t.Fatalf("second UnbindCredential() should be idempotent, got error: %v", err)
	}
}

func TestUserAggregateCredentialUnconfiguredSecretKey(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 30, 0, 0, time.UTC)
	existingUser, _ := NewUser("100001", "用户", "", "", StatusActive, nil, now, now)
	cred, _ := NewCredential("100001", CredentialProviderWeRead, "enc_opaque", "wrk-••••••••9876", now, now)
	existingUser.Credentials = []Credential{cred}

	repo := &stubRepository{
		findByUserIDFn: func(_ context.Context, _ string) (*User, error) {
			copied := *existingUser
			copied.Credentials = append([]Credential(nil), existingUser.Credentials...)
			return &copied, nil
		},
	}

	svc := NewDomainService(repo, "")

	// 未配置主密钥时禁止写入新密钥
	if _, err := svc.BindCredential(context.Background(), "100001", CredentialProviderWeRead, "wrk-validkey1234", now); !errors.Is(err, ErrCredentialCipherUnconfigured) {
		t.Fatalf("BindCredential() without secretKey err = %v, want ErrCredentialCipherUnconfigured", err)
	}

	// 未配置主密钥时不阻塞 GetByUserID 读取主档与脱敏摘要（仅不解密明文）
	u, err := svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("GetByUserID() without secretKey unexpected error: %v", err)
	}
	gotCred, ok := u.Credential(CredentialProviderWeRead)
	if !ok || gotCred.SecretMask != "wrk-••••••••9876" || gotCred.Secret != "" {
		t.Fatalf("unexpected credential without secretKey: (%+v, ok=%v)", gotCred, ok)
	}

	// 解绑不受主密钥配置限制
	if err := svc.UnbindCredential(context.Background(), "100001", CredentialProviderWeRead); err != nil {
		t.Fatalf("UnbindCredential() without secretKey unexpected error: %v", err)
	}
}

func TestUserAggregateCredentialKeyRotationDoesNotBlockUserLoad(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 30, 0, 0, time.UTC)
	existingUser, _ := NewUser("100001", "轮换测试用户", "", "", StatusActive, nil, now, now)
	oldCred, _ := NewCredential("100001", CredentialProviderWeRead, "undecryptable_old_cipher", "wrk-••••••••9876", now, now)
	existingUser.Credentials = []Credential{oldCred}

	repo := &stubRepository{
		findByUserIDFn: func(_ context.Context, _ string) (*User, error) {
			copied := *existingUser
			copied.Credentials = append([]Credential(nil), existingUser.Credentials...)
			return &copied, nil
		},
	}

	// 即使主密钥已更换导致旧密文无法解密，GetByUserID 仍正常返回用户主档与脱敏摘要（仅 Secret 置空），允许用户重新绑定或解绑。
	svc := NewDomainService(repo, "rotated-new-master-key")
	u, err := svc.GetByUserID(context.Background(), "100001")
	if err != nil {
		t.Fatalf("GetByUserID() under rotated key unexpected error: %v", err)
	}
	gotCred, ok := u.Credential(CredentialProviderWeRead)
	if !ok || gotCred.SecretMask != "wrk-••••••••9876" || gotCred.Secret != "" {
		t.Fatalf("expected non-blocking masked credential with empty Secret, got (%+v, ok=%v)", gotCred, ok)
	}
}

func TestListActiveCredentialsByProvider_DecryptsAndIsolatesBrokenCipher(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	const masterKey = "list-active-master-key"

	var stored Credential
	repo := &stubRepository{
		upsertCredFn: func(_ context.Context, cred *Credential) error {
			stored = *cred
			return nil
		},
	}
	svc := NewDomainService(repo, masterKey)

	if _, err := svc.BindCredential(context.Background(), "200001", CredentialProviderWeRead, "wrk-active-user-1111", now); err != nil {
		t.Fatalf("BindCredential() error: %v", err)
	}
	broken, _ := NewCredential("200002", CredentialProviderWeRead, "corrupted_cipher", "wrk-••••••••2222", now, now)
	repo.listActiveCredsFn = func(_ context.Context, provider CredentialProvider) ([]Credential, error) {
		if provider != CredentialProviderWeRead {
			t.Fatalf("unexpected provider: %q", provider)
		}
		return []Credential{stored, broken}, nil
	}

	creds, err := svc.ListActiveCredentialsByProvider(context.Background(), CredentialProviderWeRead)
	if err != nil {
		t.Fatalf("ListActiveCredentialsByProvider() error: %v", err)
	}
	if len(creds) != 2 {
		t.Fatalf("len(creds) = %d, want 2", len(creds))
	}
	if creds[0].UserID != "200001" || creds[0].Secret != "wrk-active-user-1111" {
		t.Fatalf("unexpected first credential: %+v", creds[0])
	}
	if creds[1].UserID != "200002" || creds[1].Secret != "" {
		t.Fatalf("expected broken cipher to leave empty Secret without blocking, got %+v", creds[1])
	}
	if _, err := svc.ListActiveCredentialsByProvider(context.Background(), CredentialProvider("unknown")); !errors.Is(err, ErrInvalidCredential) {
		t.Fatalf("invalid provider err = %v, want ErrInvalidCredential", err)
	}
}

func TestCredentialRedactsSensitiveFieldsOnMarshalFormatAndLog(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	cred, err := NewCredential("800001", CredentialProviderWeRead, "SUPER_SECRET_CIPHER_TOKEN", "wrk-••••••••9876", now, now)
	if err != nil {
		t.Fatalf("NewCredential() error: %v", err)
	}
	cred.Secret = "wrk-PLAIN_TEXT_SECRET_9876"

	rawJSON, err := json.Marshal(cred)
	if err != nil {
		t.Fatalf("json.Marshal() error: %v", err)
	}
	for _, leaked := range []string{cred.Secret, cred.SecretCiphertext} {
		if strings.Contains(string(rawJSON), leaked) {
			t.Fatalf("json.Marshal() leaked sensitive field %q: %s", leaked, string(rawJSON))
		}
	}

	formatted := fmt.Sprint(cred) + " | " + fmt.Sprintf("%+v", cred)
	for _, leaked := range []string{cred.Secret, cred.SecretCiphertext} {
		if strings.Contains(formatted, leaked) {
			t.Fatalf("fmt formatting leaked sensitive field %q: %s", leaked, formatted)
		}
	}
	if !strings.Contains(formatted, cred.SecretMask) || !strings.Contains(formatted, cred.UserID) {
		t.Fatalf("expected masked metadata in fmt output, got %q", formatted)
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger.Info("credential audit", slog.Any("cred", cred))
	logOutput := logBuf.String()
	for _, leaked := range []string{cred.Secret, cred.SecretCiphertext} {
		if strings.Contains(logOutput, leaked) {
			t.Fatalf("slog output leaked sensitive field %q: %s", leaked, logOutput)
		}
	}
	if !strings.Contains(logOutput, "cred.user_id=800001") || !strings.Contains(logOutput, "cred.provider=weread") || !strings.Contains(logOutput, "cred.secret_mask=wrk-••••••••9876") {
		t.Fatalf("expected redacted slog group attributes, got %s", logOutput)
	}
}

func TestIsCredentialCipherConfigured(t *testing.T) {
	if NewDomainService(&stubRepository{}, "").IsCredentialCipherConfigured() {
		t.Fatal("expected IsCredentialCipherConfigured() = false when secretKey is empty")
	}
	if !NewDomainService(&stubRepository{}, "test-master-key-0123456789abcdef").IsCredentialCipherConfigured() {
		t.Fatal("expected IsCredentialCipherConfigured() = true when secretKey is set")
	}
}
