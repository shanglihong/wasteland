package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// SaveQuickLinks 校验并保存指定用户的快捷入口有序列表。
func (s *service) SaveQuickLinks(
	ctx context.Context,
	userID string,
	items []QuickLink,
	now time.Time,
) ([]QuickLink, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return nil, ErrInvalidUser
	}
	normalizedItems, err := NormalizeQuickLinks(items)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveQuickLinks(ctx, normalizedID, normalizedItems, utils.NowUTCOr(now)); err != nil {
		return nil, fmt.Errorf("save user quick links: %w", err)
	}
	return normalizedItems, nil
}

// ResetQuickLinks 幂等清除指定用户的自定义快捷入口配置，使其回退系统默认。
func (s *service) ResetQuickLinks(ctx context.Context, userID string, now time.Time) error {
	if err := s.requireRepo(); err != nil {
		return err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return ErrInvalidUser
	}
	if err := s.repo.ResetQuickLinks(ctx, normalizedID, utils.NowUTCOr(now)); err != nil {
		return fmt.Errorf("reset user quick links: %w", err)
	}
	return nil
}

// SaveSearchEngines 校验并保存指定用户的搜索引擎有序列表。
func (s *service) SaveSearchEngines(
	ctx context.Context,
	userID string,
	items []SearchEngine,
	now time.Time,
) ([]SearchEngine, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return nil, ErrInvalidUser
	}
	normalizedItems, err := NormalizeSearchEngines(items)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveSearchEngines(ctx, normalizedID, normalizedItems, utils.NowUTCOr(now)); err != nil {
		return nil, fmt.Errorf("save user search engines: %w", err)
	}
	return normalizedItems, nil
}

// ResetSearchEngines 幂等清除指定用户的自定义搜索引擎配置，使其回退系统默认。
func (s *service) ResetSearchEngines(ctx context.Context, userID string, now time.Time) error {
	if err := s.requireRepo(); err != nil {
		return err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return ErrInvalidUser
	}
	if err := s.repo.ResetSearchEngines(ctx, normalizedID, utils.NowUTCOr(now)); err != nil {
		return fmt.Errorf("reset user search engines: %w", err)
	}
	return nil
}
