package mysql

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

func TestUserConfigModelMapping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 14, 0, 0, 0, time.UTC)
	const testConfigKey = "reading.connector.weread_import"
	raw := `{"mode":"auto"}`
	row := userConfigDO{
		ID:         1,
		UserID:     "800001",
		ConfigKey:  testConfigKey,
		Enabled:    true,
		ConfigJSON: &raw,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	cfg, err := toDomainUserConfig(row)
	if err != nil {
		t.Fatalf("toDomainUserConfig() unexpected error: %v", err)
	}
	if cfg.UserID != "800001" || !cfg.Enabled || string(cfg.ConfigJSON) != raw {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	back := toUserConfigDO(cfg)
	if back.ConfigKey != row.ConfigKey || !back.Enabled || back.ConfigJSON == nil || *back.ConfigJSON != raw {
		t.Fatalf("unexpected toUserConfigDO roundtrip: %+v", back)
	}

	// nil ConfigJSON roundtrip
	cfgNoJSON, err := domainuser.NewConfig("800001", testConfigKey, false, json.RawMessage(nil), now)
	if err != nil {
		t.Fatalf("NewConfig(nil json) error: %v", err)
	}
	backNoJSON := toUserConfigDO(cfgNoJSON)
	if backNoJSON.ConfigJSON != nil {
		t.Fatalf("expected nil ConfigJSON, got %v", *backNoJSON.ConfigJSON)
	}

	// 损坏的 config_key 应返回非哨兵内部错误
	corrupted := row
	corrupted.ConfigKey = "BAD KEY!"
	if _, err := toDomainUserConfig(corrupted); err == nil || errors.Is(err, domainuser.ErrInvalidConfigKey) {
		t.Fatalf("corrupted config error = %v, want non-sentinel internal error", err)
	}
}
