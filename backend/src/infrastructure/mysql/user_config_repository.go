package mysql

import (
	"context"
	"errors"
	"fmt"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GetConfig 按 (user_id, config_key) 读取单条用户配置；不存在时返回 (nil, nil)。
func (r *UserRepository) GetConfig(ctx context.Context, userID string, configKey string) (*domainuser.Config, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("mysql user repository is not initialized")
	}

	var row userConfigDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND config_key = ?", userID, configKey).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("query user config: %w", err)
	}
	return toDomainUserConfig(row)
}

// UpsertConfig 按 (user_id, config_key) 唯一键幂等写入或更新用户配置（不覆盖首次 created_at）。
func (r *UserRepository) UpsertConfig(ctx context.Context, cfg *domainuser.Config) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}
	if cfg == nil {
		return domainuser.ErrInvalidUserConfig
	}

	row := toUserConfigDO(cfg)
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "config_key"}},
			DoUpdates: clause.AssignmentColumns([]string{"enabled", "config_json", "updated_at"}),
		}).
		Create(&row).Error; err != nil {
		return fmt.Errorf("upsert user config: %w", err)
	}
	cfg.ID = row.ID
	return nil
}

// ListActiveUserIDsByEnabledConfig 按 (config_key, enabled=1) 联合索引查询所有活跃用户业务 ID。
func (r *UserRepository) ListActiveUserIDsByEnabledConfig(ctx context.Context, configKey string) ([]string, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("mysql user repository is not initialized")
	}

	var userIDs []string
	if err := r.db.WithContext(ctx).
		Table("user_configs AS uc").
		Select("uc.user_id").
		Joins("INNER JOIN users AS u ON u.user_id = uc.user_id").
		Where("uc.config_key = ? AND uc.enabled = ? AND u.status = ?", configKey, true, string(domainuser.StatusActive)).
		Order("uc.id ASC").
		Pluck("uc.user_id", &userIDs).Error; err != nil {
		return nil, fmt.Errorf("list active user ids by enabled config: %w", err)
	}
	if userIDs == nil {
		return []string{}, nil
	}
	return userIDs, nil
}
