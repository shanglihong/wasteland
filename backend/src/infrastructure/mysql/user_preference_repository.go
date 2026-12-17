package mysql

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"gorm.io/gorm/clause"
)

// SaveQuickLinks 按 user_id 唯一键幂等写入或更新快捷入口列表（不覆盖 search_engines_json 与首次 created_at）。
func (r *UserRepository) SaveQuickLinks(
	ctx context.Context,
	userID string,
	items []domainuser.QuickLink,
	now time.Time,
) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}

	encoded, err := marshalQuickLinks(items)
	if err != nil {
		return err
	}

	utcNow := now.UTC()
	row := userPreferenceDO{
		UserID:         userID,
		QuickLinksJSON: &encoded,
		CreatedAt:      utcNow,
		UpdatedAt:      utcNow,
	}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"quick_links_json", "updated_at"}),
		}).
		Create(&row).Error; err != nil {
		return fmt.Errorf("upsert user quick links: %w", err)
	}
	return nil
}

// ResetQuickLinks 幂等将指定用户的 quick_links_json 置为 NULL（无记录时同样返回成功）。
func (r *UserRepository) ResetQuickLinks(ctx context.Context, userID string, now time.Time) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}

	if err := r.db.WithContext(ctx).
		Model(&userPreferenceDO{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"quick_links_json": nil,
			"updated_at":       now.UTC(),
		}).Error; err != nil {
		return fmt.Errorf("reset user quick links: %w", err)
	}
	return nil
}

// SaveSearchEngines 按 user_id 唯一键幂等写入或更新搜索引擎列表（不覆盖 quick_links_json 与首次 created_at）。
func (r *UserRepository) SaveSearchEngines(
	ctx context.Context,
	userID string,
	items []domainuser.SearchEngine,
	now time.Time,
) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}

	encoded, err := marshalSearchEngines(items)
	if err != nil {
		return err
	}

	utcNow := now.UTC()
	row := userPreferenceDO{
		UserID:            userID,
		SearchEnginesJSON: &encoded,
		CreatedAt:         utcNow,
		UpdatedAt:         utcNow,
	}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"search_engines_json", "updated_at"}),
		}).
		Create(&row).Error; err != nil {
		return fmt.Errorf("upsert user search engines: %w", err)
	}
	return nil
}

// ResetSearchEngines 幂等将指定用户的 search_engines_json 置为 NULL（无记录时同样返回成功）。
func (r *UserRepository) ResetSearchEngines(ctx context.Context, userID string, now time.Time) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}

	if err := r.db.WithContext(ctx).
		Model(&userPreferenceDO{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"search_engines_json": nil,
			"updated_at":          now.UTC(),
		}).Error; err != nil {
		return fmt.Errorf("reset user search engines: %w", err)
	}
	return nil
}
