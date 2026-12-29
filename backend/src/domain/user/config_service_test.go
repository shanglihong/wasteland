package user

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestUserConfigValidationAndDomainService(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 14, 0, 0, 0, time.UTC)

	if _, err := ValidateConfigKey("  "); !errors.Is(err, ErrInvalidConfigKey) {
		t.Fatalf("ValidateConfigKey(blank) err = %v, want ErrInvalidConfigKey", err)
	}
	if _, err := ValidateConfigKey("Invalid.Upper"); !errors.Is(err, ErrInvalidConfigKey) {
		t.Fatalf("ValidateConfigKey(upper) err = %v, want ErrInvalidConfigKey", err)
	}
	const testConfigKey = "reading.connector.weread_import"
	if _, err := NewConfig("800001", testConfigKey, true, json.RawMessage(`{invalid`), now); !errors.Is(err, ErrInvalidUserConfig) {
		t.Fatalf("NewConfig(invalid json) err = %v, want ErrInvalidUserConfig", err)
	}

	var saved *Config
	repo := &stubRepository{
		getConfigFn: func(_ context.Context, userID string, configKey string) (*Config, error) {
			if saved != nil && saved.UserID == userID && saved.ConfigKey == configKey {
				cp := *saved
				return &cp, nil
			}
			return nil, nil
		},
		upsertConfigFn: func(_ context.Context, cfg *Config) error {
			cp := *cfg
			saved = &cp
			return nil
		},
		listEnabledUsersFn: func(_ context.Context, configKey string) ([]string, error) {
			if saved != nil && saved.ConfigKey == configKey && saved.Enabled {
				return []string{saved.UserID}, nil
			}
			return nil, nil
		},
	}

	svc := NewDomainService(repo, "")

	initial, err := svc.GetUserConfig(context.Background(), "800001", testConfigKey)
	if err != nil || initial != nil {
		t.Fatalf("initial GetUserConfig() = (%+v, %v), want (nil, nil)", initial, err)
	}

	created, err := svc.SaveUserConfig(context.Background(), "800001", testConfigKey, true, nil, now)
	if err != nil || !created.Enabled || created.ConfigKey != testConfigKey {
		t.Fatalf("SaveUserConfig() = (%+v, %v)", created, err)
	}

	loaded, err := svc.GetUserConfig(context.Background(), "800001", testConfigKey)
	if err != nil || loaded == nil || !loaded.Enabled {
		t.Fatalf("GetUserConfig() = (%+v, %v)", loaded, err)
	}

	userIDs, err := svc.ListActiveUserIDsByEnabledConfig(context.Background(), testConfigKey)
	if err != nil || len(userIDs) != 1 || userIDs[0] != "800001" {
		t.Fatalf("ListActiveUserIDsByEnabledConfig() = (%+v, %v)", userIDs, err)
	}
}
