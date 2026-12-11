package auth

import (
	"context"
	"testing"
)

func TestSessionContextHelpers(t *testing.T) {
	var nilCtx context.Context

	if _, ok := SessionFromContext(nilCtx); ok {
		t.Fatal("SessionFromContext(nil) expected false")
	}
	if _, ok := SessionFromContext(context.Background()); ok {
		t.Fatal("SessionFromContext(empty) expected false")
	}
	if got := SessionIDFromContext(nilCtx); got != "" {
		t.Fatalf("SessionIDFromContext(nil) = %q, want empty", got)
	}

	want := SessionContext{
		SessionID:   "sid_123",
		UserID:      "usr_456",
		Provider:    ProviderFeishu,
		DisplayName: "张三",
		AvatarURL:   "https://example.com/a.png",
		Email:       "zhangsan@example.com",
	}
	ctx := WithSession(nilCtx, want)
	got, ok := SessionFromContext(ctx)
	if !ok || got != want {
		t.Fatalf("SessionFromContext() = (%+v, %v), want (%+v, true)", got, ok, want)
	}
	if sid := SessionIDFromContext(ctx); sid != "sid_123" {
		t.Fatalf("SessionIDFromContext() = %q, want %q", sid, "sid_123")
	}
}
