package reading

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

// MindmapService 定义面向驱动层的书籍全局思维导图应用服务接口。
type MindmapService interface {
	GetMindmap(ctx context.Context, req GetBookMindmapRequest) (BookMindmapDTO, error)
	SaveMindmap(ctx context.Context, req SaveBookMindmapRequest) (BookMindmapDTO, error)
}

type mindmapService struct {
	shelfDomain   domainbook.ShelfDomainService
	mindmapDomain domainnote.MindmapDomainService
	logger        *slog.Logger
}

// NewMindmapService 创建书籍全局思维导图应用服务。
func NewMindmapService(
	shelfDomain domainbook.ShelfDomainService,
	mindmapDomain domainnote.MindmapDomainService,
	logger *slog.Logger,
) (MindmapService, error) {
	if shelfDomain == nil || mindmapDomain == nil {
		return nil, errors.New("reading mindmap service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &mindmapService{
		shelfDomain:   shelfDomain,
		mindmapDomain: mindmapDomain,
		logger:        logger,
	}, nil
}

// GetMindmap 获取指定书籍的全局思维导图；若尚未创建则返回 version=0、data=null。
func (s *mindmapService) GetMindmap(ctx context.Context, req GetBookMindmapRequest) (BookMindmapDTO, error) {
	userID, bookID, err := s.requireOwnedBook(ctx, req.BookID)
	if err != nil {
		return BookMindmapDTO{}, err
	}

	mindmap, err := s.mindmapDomain.GetMindmap(ctx, userID, bookID)
	if err != nil {
		if errors.Is(err, domainnote.ErrInvalidBookMindmap) {
			return BookMindmapDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to get book mindmap", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return BookMindmapDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	if mindmap == nil {
		return BookMindmapDTO{
			BookID:    bookID,
			Version:   0,
			NodeCount: 0,
			Data:      json.RawMessage("null"),
		}, nil
	}
	return toBookMindmapDTO(*mindmap), nil
}

// SaveMindmap 保存指定书籍的全局思维导图（清洗 JSON、校验边界与乐观锁版本号）。
func (s *mindmapService) SaveMindmap(ctx context.Context, req SaveBookMindmapRequest) (BookMindmapDTO, error) {
	userID, bookID, err := s.requireOwnedBook(ctx, req.BookID)
	if err != nil {
		return BookMindmapDTO{}, err
	}

	saved, err := s.mindmapDomain.SaveMindmap(ctx, userID, bookID, req.Version, req.Force, req.Data, time.Now().UTC())
	if err != nil {
		switch {
		case errors.Is(err, domainnote.ErrInvalidBookMindmap):
			return BookMindmapDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		case errors.Is(err, domainnote.ErrMindmapVersionConflict):
			return BookMindmapDTO{}, apperr.Of(apperr.KindReadingMindmapVersionConflict, err)
		default:
			s.logger.ErrorContext(ctx, "failed to save book mindmap", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
			return BookMindmapDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
		}
	}
	return toBookMindmapDTO(*saved), nil
}

func (s *mindmapService) requireOwnedBook(ctx context.Context, rawBookID string) (string, string, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return "", "", err
	}
	bookID := strings.TrimSpace(rawBookID)
	if bookID == "" {
		return "", "", apperr.Of(apperr.KindInvalidParams, nil)
	}
	if _, err := s.shelfDomain.GetBook(ctx, userID, bookID); err != nil {
		switch {
		case errors.Is(err, domainbook.ErrBookNotFound):
			return "", "", apperr.Of(apperr.KindReadingBookNotFound, err)
		case errors.Is(err, domainbook.ErrInvalidShelfBook):
			return "", "", apperr.Of(apperr.KindInvalidParams, err)
		default:
			s.logger.ErrorContext(ctx, "failed to verify book ownership for mindmap", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
			return "", "", apperr.Of(apperr.KindReadingShelfServiceFailed, err)
		}
	}
	return userID, bookID, nil
}

func toBookMindmapDTO(m domainnote.BookMindmap) BookMindmapDTO {
	dto := BookMindmapDTO{
		BookID:    m.BookID,
		Version:   m.Version,
		NodeCount: m.NodeCount,
		Data:      m.DataJSON,
	}
	if !m.UpdatedAt.IsZero() {
		dto.UpdatedAt = m.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return dto
}
