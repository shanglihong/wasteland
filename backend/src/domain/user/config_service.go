package user

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// GetUserConfig 按 (user_id, config_key) 读取用户配置项；无记录时返回 (nil, nil)。
func (s *service) GetUserConfig(ctx context.Context, userID string, configKey string) (*Config, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return nil, ErrInvalidUser
	}
	validKey, err := ValidateConfigKey(configKey)
	if err != nil {
		return nil, err
	}
	cfg, err := s.repo.GetConfig(ctx, normalizedID, validKey)
	if err != nil {
		return nil, fmt.Errorf("get user config: %w", err)
	}
	return cfg, nil
}

// SaveUserConfig 校验并幂等写入指定用户的通用配置项。
func (s *service) SaveUserConfig(
	ctx context.Context,
	userID string,
	configKey string,
	enabled bool,
	configJSON json.RawMessage,
	now time.Time,
) (*Config, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	cfg, err := NewConfig(userID, configKey, enabled, configJSON, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpsertConfig(ctx, cfg); err != nil {
		return nil, fmt.Errorf("save user config: %w", err)
	}
	return cfg, nil
}

// ListActiveUserIDsByEnabledConfig 查询所有处于活跃态且开启指定配置项的用户业务 ID 列表（供定时任务索引扫描）。
func (s *service) ListActiveUserIDsByEnabledConfig(ctx context.Context, configKey string) ([]string, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	validKey, err := ValidateConfigKey(configKey)
	if err != nil {
		return nil, err
	}
	ids, err := s.repo.ListActiveUserIDsByEnabledConfig(ctx, validKey)
	if err != nil {
		return nil, fmt.Errorf("list active user ids by enabled config: %w", err)
	}
	return ids, nil
}
