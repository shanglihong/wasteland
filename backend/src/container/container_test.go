package container

import (
	"context"
	"testing"

	"github.com/shanglihong/wasteland/backend/src/common/config"
)

func TestNewFailsFastOnInvalidConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Auth.SessionTTL = 0

	if _, err := New(context.Background(), cfg, nil); err == nil {
		t.Fatal("New() expected config validation error, got nil")
	}

	var nilContainer *Container
	if nilContainer.HTTPHandler() != nil {
		t.Fatal("nil Container.HTTPHandler() expected nil")
	}
	if err := nilContainer.Close(); err != nil {
		t.Fatalf("nil Container.Close() unexpected error: %v", err)
	}
}
