package book

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// DefaultMaxReadingBooks 默认单用户同时处于在读状态的书架书籍数量上限。
	DefaultMaxReadingBooks = 3
	// DefaultMaxTags 默认单用户可创建的自定义书架标签数量上限。
	DefaultMaxTags = 7
)

var _ ShelfDomainService = (*shelfDomainService)(nil)

type shelfDomainService struct {
	repo            ShelfRepository
	wereadReader    WeReadShelfReader
	maxReadingBooks int
	maxTags         int
	maxConcepts     int
}

// NewShelfDomainService 创建个人书架领域服务，收口书架实体不变式、微信读书选书读取与仓储访问。
func NewShelfDomainService(repo ShelfRepository, wereadReader WeReadShelfReader, maxReadingBooks int, maxTags int, maxConceptsPerBook int) ShelfDomainService {
	if maxReadingBooks <= 0 {
		maxReadingBooks = DefaultMaxReadingBooks
	}
	if maxTags <= 0 {
		maxTags = DefaultMaxTags
	}
	if maxConceptsPerBook <= 0 {
		maxConceptsPerBook = DefaultMaxConceptsPerBook
	}
	return &shelfDomainService{
		repo:            repo,
		wereadReader:    wereadReader,
		maxReadingBooks: maxReadingBooks,
		maxTags:         maxTags,
		maxConcepts:     maxConceptsPerBook,
	}
}

// SearchWeReadCandidates 检索用户个人微信读书书架电子书并结合本地书架标记 inShelf 状态。
func (s *shelfDomainService) SearchWeReadCandidates(
	ctx context.Context,
	userID string,
	apiKey string,
	keyword string,
	forceRefresh bool,
) ([]WeReadBookCandidate, error) {
	if s == nil || s.repo == nil || s.wereadReader == nil {
		return nil, errors.New("shelf domain service dependencies are not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) {
		return nil, ErrInvalidShelfBook
	}
	rawBooks, err := s.wereadReader.ListShelfBooks(ctx, normalizedID, apiKey, forceRefresh)
	if err != nil {
		return nil, err
	}
	inShelfIDs, err := s.repo.ListInShelfSourceBookIDs(ctx, normalizedID, BookSourceWeRead)
	if err != nil {
		return nil, err
	}
	return rawBooks.BuildCandidates(keyword, inShelfIDs), nil
}

// ResolveWeReadBook 从用户个人微信读书书架解析指定非私密书目（优先读近期数据，未命中则强制回源复核一次）。
func (s *shelfDomainService) ResolveWeReadBook(
	ctx context.Context,
	userID string,
	apiKey string,
	sourceBookID string,
) (RawShelfBook, error) {
	if s == nil || s.wereadReader == nil {
		return RawShelfBook{}, errors.New("weread shelf reader is not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	targetBookID := strings.TrimSpace(sourceBookID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) || targetBookID == "" {
		return RawShelfBook{}, ErrWeReadBookNotFound
	}
	books, err := s.wereadReader.ListShelfBooks(ctx, normalizedID, apiKey, false)
	if err != nil {
		return RawShelfBook{}, err
	}
	if found, ok := books.FindVisibleByBookID(targetBookID); ok {
		return found, nil
	}
	fresh, err := s.wereadReader.ListShelfBooks(ctx, normalizedID, apiKey, true)
	if err != nil {
		return RawShelfBook{}, err
	}
	found, ok := fresh.FindVisibleByBookID(targetBookID)
	if !ok {
		return RawShelfBook{}, ErrWeReadBookNotFound
	}
	return found, nil
}

// InvalidateWeReadShelf 幂等失效用户的微信读书个人书架读模型缓存。
func (s *shelfDomainService) InvalidateWeReadShelf(ctx context.Context, userID string) error {
	if s == nil || s.wereadReader == nil {
		return nil
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) {
		return nil
	}
	return s.wereadReader.InvalidateUserShelf(ctx, normalizedID)
}

func (s *shelfDomainService) ListBooks(ctx context.Context, filter ShelfBookFilter) ([]ShelfBook, ShelfStatusCounts, error) {
	if s == nil || s.repo == nil {
		return nil, ShelfStatusCounts{}, errors.New("shelf repository is not initialized")
	}
	filter.UserID = strings.TrimSpace(filter.UserID)
	if !utils.IsStrictToken(filter.UserID, maxProgressUserIDLen) {
		return nil, ShelfStatusCounts{}, ErrInvalidShelfBook
	}
	if filter.Status != "" && !filter.Status.IsValid() {
		return nil, ShelfStatusCounts{}, ErrInvalidShelfBook
	}
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	filter.TagIDs = normalizeUniqueIDs(filter.TagIDs)
	if len(filter.TagIDs) > MaxBookTagIDs {
		return nil, ShelfStatusCounts{}, ErrInvalidShelfBook
	}

	counts, err := s.repo.CountBooksByStatus(ctx, filter.UserID)
	if err != nil {
		return nil, ShelfStatusCounts{}, err
	}
	books, err := s.repo.ListBooks(ctx, filter)
	if err != nil {
		return nil, ShelfStatusCounts{}, err
	}
	return books, counts, nil
}

func (s *shelfDomainService) ListInShelfSourceBookIDs(ctx context.Context, userID string, source BookSource) (map[string]struct{}, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) || !source.IsValid() {
		return nil, ErrInvalidShelfBook
	}
	return s.repo.ListInShelfSourceBookIDs(ctx, normalizedID, source)
}

func (s *shelfDomainService) ListReadingBooksForProgress(ctx context.Context, userID string, limit int) ([]ShelfBook, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) {
		return nil, ErrInvalidShelfBook
	}
	return s.repo.ListReadingBooksForProgress(ctx, normalizedID, limit)
}

func (s *shelfDomainService) GetBook(ctx context.Context, userID string, bookID string) (*ShelfBook, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return nil, ErrBookNotFound
	}
	return s.repo.GetBookByID(ctx, normalizedUserID, normalizedBookID)
}

func (s *shelfDomainService) CreateBook(ctx context.Context, book *ShelfBook) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	if err := book.Validate(); err != nil {
		return err
	}
	if book.ShelfStatus == BookStatusReading {
		if err := s.EnsureReadingLimitAvailable(ctx, book.UserID); err != nil {
			return err
		}
	}
	return s.repo.CreateBook(ctx, book)
}

// UpdateShelfStatus 加载书籍实体、校验在读上限（从已完成切回在读时）并持久化新状态。
func (s *shelfDomainService) UpdateShelfStatus(
	ctx context.Context,
	userID string,
	bookID string,
	targetStatus BookStatus,
	now time.Time,
) (*ShelfBook, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	if !targetStatus.IsValid() {
		return nil, ErrInvalidShelfBook
	}
	book, err := s.GetBook(ctx, userID, bookID)
	if err != nil {
		return nil, err
	}
	if book.ShelfStatus != BookStatusReading && targetStatus == BookStatusReading {
		if err := s.EnsureReadingLimitAvailable(ctx, book.UserID); err != nil {
			return nil, err
		}
	}
	if err := book.ChangeShelfStatus(targetStatus, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateShelfStatus(ctx, book.UserID, book.BookID, book.ShelfStatus, book.UpdatedAt); err != nil {
		return nil, err
	}
	return book, nil
}

// UpdateReadingGoal 加载书籍实体、校验并持久化新的阅读目标/动机。
func (s *shelfDomainService) UpdateReadingGoal(
	ctx context.Context,
	userID string,
	bookID string,
	readingGoal string,
	now time.Time,
) (*ShelfBook, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	validGoal, err := ValidateReadingGoal(readingGoal)
	if err != nil {
		return nil, err
	}
	book, err := s.GetBook(ctx, userID, bookID)
	if err != nil {
		return nil, err
	}
	if err := book.UpdateReadingGoal(validGoal, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateReadingGoal(ctx, book.UserID, book.BookID, book.ReadingGoal, book.UpdatedAt); err != nil {
		return nil, err
	}
	return book, nil
}

// EnsureReadingLimitAvailable 校验当前用户同时处于在读状态的书架书籍数量未达上限。
func (s *shelfDomainService) EnsureReadingLimitAvailable(ctx context.Context, userID string) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) {
		return ErrInvalidShelfBook
	}
	counts, err := s.repo.CountBooksByStatus(ctx, normalizedID)
	if err != nil {
		return err
	}
	if counts.Reading >= s.maxReadingBooks {
		return ErrReadingBooksLimitExceeded
	}
	return nil
}

func (s *shelfDomainService) ReplaceBookTags(
	ctx context.Context,
	userID string,
	bookID string,
	tagIDs []string,
	now time.Time,
) (*ShelfBook, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return nil, ErrBookNotFound
	}
	dedupedTags := normalizeUniqueIDs(tagIDs)
	if len(dedupedTags) > MaxBookTagIDs {
		return nil, ErrInvalidShelfBook
	}
	for _, id := range dedupedTags {
		if !utils.IsStrictToken(id, MaxShelfEntityIDLen) {
			return nil, ErrTagNotFound
		}
	}
	if err := s.repo.ReplaceBookTags(ctx, normalizedUserID, normalizedBookID, dedupedTags, utils.NowUTCOr(now)); err != nil {
		return nil, err
	}
	return s.repo.GetBookByID(ctx, normalizedUserID, normalizedBookID)
}

func (s *shelfDomainService) DeleteBook(ctx context.Context, userID string, bookID string) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return ErrBookNotFound
	}
	return s.repo.DeleteBook(ctx, normalizedUserID, normalizedBookID)
}

func (s *shelfDomainService) BatchUpdateWeReadProgress(ctx context.Context, userID string, updates []ShelfBookProgressUpdate) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) {
		return ErrInvalidShelfBook
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.BatchUpdateWeReadProgress(ctx, normalizedUserID, updates)
}

func (s *shelfDomainService) ListConcepts(ctx context.Context, userID string, bookID string) ([]BookConcept, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return nil, ErrBookNotFound
	}
	return s.repo.ListConcepts(ctx, normalizedUserID, normalizedBookID)
}

func (s *shelfDomainService) CreateConcept(ctx context.Context, concept *BookConcept) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	if err := concept.Validate(); err != nil {
		return err
	}
	if _, err := s.GetBook(ctx, concept.UserID, concept.BookID); err != nil {
		return err
	}
	existing, err := s.repo.ListConcepts(ctx, concept.UserID, concept.BookID)
	if err != nil {
		return err
	}
	if len(existing) >= s.maxConcepts {
		return ErrConceptsLimitExceeded
	}
	return s.repo.CreateConcept(ctx, concept)
}

func (s *shelfDomainService) UpdateConcept(
	ctx context.Context,
	userID string,
	bookID string,
	conceptID string,
	name string,
	description string,
	now time.Time,
) (*BookConcept, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	normalizedConceptID := strings.TrimSpace(conceptID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return nil, ErrBookNotFound
	}
	if !utils.IsStrictToken(normalizedConceptID, MaxShelfEntityIDLen) {
		return nil, ErrConceptNotFound
	}
	validName, err := ValidateConceptName(name)
	if err != nil {
		return nil, err
	}
	validDesc, err := ValidateConceptDescription(description)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetBook(ctx, normalizedUserID, normalizedBookID); err != nil {
		return nil, err
	}
	return s.repo.UpdateConcept(ctx, normalizedUserID, normalizedBookID, normalizedConceptID, validName, validDesc, utils.NowUTCOr(now))
}

func (s *shelfDomainService) DeleteConcept(ctx context.Context, userID string, bookID string, conceptID string) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedBookID := strings.TrimSpace(bookID)
	normalizedConceptID := strings.TrimSpace(conceptID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedBookID, MaxShelfEntityIDLen) {
		return ErrBookNotFound
	}
	if !utils.IsStrictToken(normalizedConceptID, MaxShelfEntityIDLen) {
		return ErrConceptNotFound
	}
	if _, err := s.GetBook(ctx, normalizedUserID, normalizedBookID); err != nil {
		return err
	}
	return s.repo.DeleteConcept(ctx, normalizedUserID, normalizedBookID, normalizedConceptID)
}

func (s *shelfDomainService) ListTags(ctx context.Context, userID string) ([]ShelfTag, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) {
		return nil, ErrInvalidShelfTag
	}
	return s.repo.ListTags(ctx, normalizedUserID)
}

func (s *shelfDomainService) CreateTag(ctx context.Context, tag *ShelfTag) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	if err := tag.Validate(); err != nil {
		return err
	}
	existing, err := s.repo.ListTags(ctx, tag.UserID)
	if err != nil {
		return err
	}
	if len(existing) >= s.maxTags {
		return ErrTagsLimitExceeded
	}
	return s.repo.CreateTag(ctx, tag)
}

func (s *shelfDomainService) RenameTag(ctx context.Context, userID string, tagID string, newName string, now time.Time) (*ShelfTag, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedTagID := strings.TrimSpace(tagID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedTagID, MaxShelfEntityIDLen) {
		return nil, ErrTagNotFound
	}
	validName, err := ValidateShelfTagName(newName)
	if err != nil {
		return nil, err
	}
	return s.repo.RenameTag(ctx, normalizedUserID, normalizedTagID, validName, utils.NowUTCOr(now))
}

func (s *shelfDomainService) DeleteTag(ctx context.Context, userID string, tagID string) error {
	if s == nil || s.repo == nil {
		return errors.New("shelf repository is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	normalizedTagID := strings.TrimSpace(tagID)
	if !utils.IsStrictToken(normalizedUserID, maxProgressUserIDLen) || !utils.IsStrictToken(normalizedTagID, MaxShelfEntityIDLen) {
		return ErrTagNotFound
	}
	return s.repo.DeleteTag(ctx, normalizedUserID, normalizedTagID)
}

func normalizeUniqueIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}
