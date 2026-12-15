package utils

import "testing"

func TestGenerateOpaqueToken(t *testing.T) {
	if _, err := GenerateOpaqueToken(0); err == nil {
		t.Fatal("GenerateOpaqueToken(0) expected error, got nil")
	}
	if _, err := GenerateOpaqueToken(-1); err == nil {
		t.Fatal("GenerateOpaqueToken(-1) expected error, got nil")
	}

	t1, err := GenerateOpaqueToken(32)
	if err != nil {
		t.Fatalf("GenerateOpaqueToken(32) unexpected error: %v", err)
	}
	t2, err := GenerateOpaqueToken(32)
	if err != nil {
		t.Fatalf("GenerateOpaqueToken(32) unexpected error: %v", err)
	}

	// 32 字节 Base64RawURL 编码固定长度为 43 字符
	if len(t1) != 43 || len(t2) != 43 {
		t.Fatalf("unexpected token length: len(t1)=%d len(t2)=%d, want 43", len(t1), len(t2))
	}
	if t1 == t2 {
		t.Fatalf("expected distinct random tokens, got identical %q", t1)
	}
}

func TestAESGCMRoundTrip(t *testing.T) {
	secret := "test-master-secret-key"
	plaintext := "wrk-abc1234567890xyz"

	c1, err := EncryptAESGCM(secret, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM() unexpected error: %v", err)
	}
	c2, err := EncryptAESGCM(secret, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM() second call unexpected error: %v", err)
	}
	if c1 == plaintext || c1 == c2 {
		t.Fatalf("expected randomized distinct ciphertexts, got c1=%q c2=%q", c1, c2)
	}

	got, err := DecryptAESGCM(secret, c1)
	if err != nil {
		t.Fatalf("DecryptAESGCM() unexpected error: %v", err)
	}
	if got != plaintext {
		t.Fatalf("DecryptAESGCM() = %q, want %q", got, plaintext)
	}

	if _, err := DecryptAESGCM("wrong-secret", c1); err == nil {
		t.Fatal("DecryptAESGCM() with wrong secret expected error")
	}

	tampered := c1[:len(c1)-1] + "A"
	if tampered == c1 {
		tampered = c1[:len(c1)-1] + "B"
	}
	if _, err := DecryptAESGCM(secret, tampered); err == nil {
		t.Fatal("DecryptAESGCM() with tampered ciphertext expected error")
	}

	if _, err := EncryptAESGCM("", plaintext); err == nil {
		t.Fatal("EncryptAESGCM() with empty secret expected error")
	}
	if _, err := DecryptAESGCM("", c1); err == nil {
		t.Fatal("DecryptAESGCM() with empty secret expected error")
	}
	if _, err := DecryptAESGCM(secret, ""); err == nil {
		t.Fatal("DecryptAESGCM() with empty ciphertext expected error")
	}
	if _, err := DecryptAESGCM(secret, "not-valid-base64!!!"); err == nil {
		t.Fatal("DecryptAESGCM() with invalid base64 expected error")
	}
}
