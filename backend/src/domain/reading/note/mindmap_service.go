package note

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

var _ MindmapDomainService = (*mindmapDomainService)(nil)

type mindmapDomainService struct {
	repo MindmapRepository
}

// NewMindmapDomainService 创建笔记子领域的全局思维导图领域服务。
func NewMindmapDomainService(repo MindmapRepository) MindmapDomainService {
	return &mindmapDomainService{repo: repo}
}

// GetMindmap 查询指定书籍的全局思维导图；尚未创建时返回 (nil, nil)。
func (s *mindmapDomainService) GetMindmap(ctx context.Context, userID string, bookID string) (*BookMindmap, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("mindmap repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxNoteEntityIDLen) || !utils.IsStrictToken(normalizedBookID, maxNoteEntityIDLen) {
		return nil, ErrInvalidBookMindmap
	}
	return s.repo.GetMindmap(ctx, normalizedUserID, normalizedBookID)
}

// SaveMindmap 清洗并校验导图 JSON 后，按乐观锁版本持久化书籍全局思维导图。
func (s *mindmapDomainService) SaveMindmap(
	ctx context.Context,
	userID string,
	bookID string,
	expectedVersion uint32,
	force bool,
	rawData json.RawMessage,
	now time.Time,
) (*BookMindmap, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("mindmap repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxNoteEntityIDLen) || !utils.IsStrictToken(normalizedBookID, maxNoteEntityIDLen) {
		return nil, ErrInvalidBookMindmap
	}
	cleanedJSON, nodeCount, err := NormalizeMindmapData(rawData)
	if err != nil {
		return nil, err
	}
	return s.repo.SaveMindmap(ctx, normalizedUserID, normalizedBookID, expectedVersion, force, cleanedJSON, nodeCount, utils.NowUTCOr(now))
}
