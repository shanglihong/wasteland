package auth

import "testing"

func TestProviderIsValidAndParse(t *testing.T) {
	if !ProviderFeishu.IsValid() || !ProviderWechat.IsValid() {
		t.Fatal("expected feishu and wechat providers to be valid")
	}
	if Provider("github").IsValid() || Provider("").IsValid() {
		t.Fatal("expected unknown or empty provider to be invalid")
	}

	got, ok := ParseProvider("  FEISHU ")
	if !ok || got != ProviderFeishu {
		t.Fatalf("ParseProvider(FEISHU) = (%q, %v), want (%q, true)", got, ok, ProviderFeishu)
	}

	if _, ok := ParseProvider("unknown"); ok {
		t.Fatal("ParseProvider(unknown) expected false, got true")
	}
}
