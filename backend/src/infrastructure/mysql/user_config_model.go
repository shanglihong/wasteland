package mysql

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// userConfigDO 为 user_configs 表的物理落库模型（DO），仅在包内使用，不对外导出。
type userConfigDO struct {
	ID         uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID     string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_config_key"`
	ConfigKey  string    `gorm:"column:config_key;type:varchar(64);not null;uniqueIndex:uk_user_config_key;index:idx_key_enabled_id"`
	Enabled    bool      `gorm:"column:enabled;type:tinyint(1);not null;default:0;index:idx_key_enabled_id"`
	ConfigJSON *string   `gorm:"column:config_json;type:json"`
	CreatedAt  time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt  time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (userConfigDO) TableName() string {
	return "user_configs"
}

func toUserConfigDO(cfg *domainuser.Config) userConfigDO {
	var rawJSON *string
	if len(cfg.ConfigJSON) > 0 {
		s := string(cfg.ConfigJSON)
		rawJSON = &s
	}
	return userConfigDO{
		ID:         cfg.ID,
		UserID:     cfg.UserID,
		ConfigKey:  cfg.ConfigKey,
		Enabled:    cfg.Enabled,
		ConfigJSON: rawJSON,
		CreatedAt:  cfg.CreatedAt.UTC(),
		UpdatedAt:  cfg.UpdatedAt.UTC(),
	}
}

func toDomainUserConfig(row userConfigDO) (*domainuser.Config, error) {
	var rawJSON json.RawMessage
	if row.ConfigJSON != nil {
		if trimmed := strings.TrimSpace(*row.ConfigJSON); trimmed != "" && trimmed != "null" {
			rawJSON = json.RawMessage(trimmed)
		}
	}
	cfg := &domainuser.Config{
		ID:         row.ID,
		UserID:     row.UserID,
		ConfigKey:  row.ConfigKey,
		Enabled:    row.Enabled,
		ConfigJSON: rawJSON,
		CreatedAt:  row.CreatedAt.UTC(),
		UpdatedAt:  row.UpdatedAt.UTC(),
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("corrupted user_configs record (user_id=%q, config_key=%q): %s", row.UserID, row.ConfigKey, err.Error())
	}
	return cfg, nil
}
