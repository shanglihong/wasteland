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
