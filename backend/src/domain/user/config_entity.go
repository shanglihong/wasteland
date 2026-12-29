package user

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// MaxConfigKeyLen 用户配置项键名最大长度。
	MaxConfigKeyLen = 64
)

// ValidateConfigKey 校验并规整配置项键名（非空、不含空白/控制字符，仅允许小写字母/数字/点/下划线/短横线，长度 1..64）。
func ValidateConfigKey(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if !utils.IsStrictToken(trimmed, MaxConfigKeyLen) {
		return "", ErrInvalidConfigKey
	}
	for _, r := range trimmed {
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if !isLower && !isDigit && r != '.' && r != '_' && r != '-' {
			return "", ErrInvalidConfigKey
		}
	}
	return trimmed, nil
}

// Config 表示用户通用配置项子实体（映射 user_configs 表），供各业务域按 config_key 强类型复用。
type Config struct {
	ID         uint64
	UserID     string
	ConfigKey  string
	Enabled    bool
	ConfigJSON json.RawMessage
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewConfig 构造并校验用户配置项实体。
func NewConfig(userID string, configKey string, enabled bool, configJSON json.RawMessage, now time.Time) (*Config, error) {
	validKey, err := ValidateConfigKey(configKey)
	if err != nil {
		return nil, err
	}
	var normalizedJSON json.RawMessage
	if trimmed := strings.TrimSpace(string(configJSON)); trimmed != "" && trimmed != "null" {
		if !json.Valid([]byte(trimmed)) {
			return nil, ErrInvalidUserConfig
		}
		normalizedJSON = json.RawMessage(trimmed)
	}
	utcNow := utils.NowUTCOr(now)
	cfg := &Config{
		UserID:     strings.TrimSpace(userID),
		ConfigKey:  validKey,
		Enabled:    enabled,
		ConfigJSON: normalizedJSON,
		CreatedAt:  utcNow,
		UpdatedAt:  utcNow,
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate 校验用户配置项实体不变式。
func (c *Config) Validate() error {
	if c == nil {
		return ErrInvalidUserConfig
	}
	if !utils.IsStrictToken(c.UserID, maxUserIDLen) {
		return ErrInvalidUserConfig
	}
	if _, err := ValidateConfigKey(c.ConfigKey); err != nil {
		return err
	}
	if len(c.ConfigJSON) > 0 && !json.Valid(c.ConfigJSON) {
		return ErrInvalidUserConfig
	}
	if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
		return ErrInvalidUserConfig
	}
	return nil
}
