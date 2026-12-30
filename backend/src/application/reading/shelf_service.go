package reading

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultSingleBookTimeout = 5 * time.Second
	configKeyWeReadImport    = "reading.connector.weread_import"
)

// ShelfService 定义面向驱动层的微信读书选书搜索、书架书籍与自定义标签应用服务接口。
type ShelfService interface {
	SearchWeReadBooks(ctx context.Context, req SearchWeReadBooksRequest) (SearchWeReadBooksResponse, error)
	ListBooks(ctx context.Context, req ListShelfBooksRequest) (ListShelfBooksResponse, error)
	GetBook(ctx context.Context, req GetShelfBookRequest) (ShelfBookDetailDTO, error)
	AddBook(ctx context.Context, req AddShelfBookRequest) (ShelfBookDTO, error)
	UpdateBookStatus(ctx context.Context, req UpdateShelfBookStatusRequest) (ShelfBookDTO, error)
	UpdateBookGoal(ctx context.Context, req UpdateShelfBookGoalRequest) (ShelfBookDTO, error)
	ReplaceBookTags(ctx context.Context, req ReplaceShelfBookTagsRequest) (ShelfBookDTO, error)
	DeleteBook(ctx context.Context, req DeleteShelfBookRequest) (DeleteShelfBookResponse, error)
	CreateConcept(ctx context.Context, req CreateBookConceptRequest) (BookConceptDTO, error)
	UpdateConcept(ctx context.Context, req UpdateBookConceptRequest) (BookConceptDTO, error)
	DeleteConcept(ctx context.Context, req DeleteBookConceptRequest) (DeleteBookConceptResponse, error)
	ListTags(ctx context.Context, req ListShelfTagsRequest) (ListShelfTagsResponse, error)
	CreateTag(ctx context.Context, req CreateShelfTagRequest) (ShelfTagDTO, error)
	RenameTag(ctx context.Context, req RenameShelfTagRequest) (ShelfTagDTO, error)
	DeleteTag(ctx context.Context, req DeleteShelfTagRequest) (DeleteShelfTagResponse, error)
	GetConnectors(ctx context.Context, req GetReadingConnectorsRequest) (ReadingConnectorsResponse, error)
	UpdateWeReadImportConnector(ctx context.Context, req UpdateWeReadImportConnectorRequest) (ReadingConnectorsResponse, error)
	InvalidateUserWeReadShelf(ctx context.Context, userID string) error
}

type shelfService struct {
	userDomain          domainuser.DomainService
	shelfDomain         domainbook.ShelfDomainService
	bookProgressFetcher domainbook.WeReadBookProgressFetcher
	logger              *slog.Logger
	now                 func() time.Time
	genID               func() (string, error)
}

// NewShelfService 创建个人书架与选书搜索应用服务（微信读书书架读取与缓存策略统一收口在 ShelfDomainService）。
func NewShelfService(
	userDomain domainuser.DomainService,
	shelfDomain domainbook.ShelfDomainService,
	bookProgressFetcher domainbook.WeReadBookProgressFetcher,
	logger *slog.Logger,
) (ShelfService, error) {
	if userDomain == nil || shelfDomain == nil || bookProgressFetcher == nil {
		return nil, errors.New("reading shelf service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &shelfService{
		userDomain:          userDomain,
		shelfDomain:         shelfDomain,
		bookProgressFetcher: bookProgressFetcher,
		logger:              logger,
		now:                 func() time.Time { return time.Now().UTC() },
		genID:               utils.GenerateSnowflakeID,
	}, nil
}

// SearchWeReadBooks 搜索当前登录用户的微信读书个人书架（支持 refresh 强制刷新与 keyword 过滤）。
func (s *shelfService) SearchWeReadBooks(ctx context.Context, req SearchWeReadBooksRequest) (SearchWeReadBooksResponse, error) {
	u, apiKey, err := s.requireBoundWeReadUser(ctx)
	if err != nil {
		return SearchWeReadBooksResponse{}, err
	}
	keyword := strings.TrimSpace(req.Keyword)
	if utf8.RuneCountInString(keyword) > domainbook.MaxShelfKeywordRunes {
		return SearchWeReadBooksResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	candidates, err := s.shelfDomain.SearchWeReadCandidates(ctx, u.UserID, apiKey, keyword, req.Refresh)
	if err != nil {
		return SearchWeReadBooksResponse{}, s.mapWeReadReadError(ctx, u.UserID, err)
	}

	items := make([]WeReadBookItemDTO, 0, len(candidates))
	for _, c := range candidates {
		item := WeReadBookItemDTO{
			SourceBookID:  c.SourceBookID,
			Title:         c.Title,
			Author:        c.Author,
			Cover:         c.Cover,
			Genre:         c.Genre,
			Progress:      c.Progress,
			FinishReading: c.FinishReading,
			URL:           c.URL,
			InShelf:       c.InShelf,
		}
		if !domainbook.IsZeroLastReadAt(c.LastReadAt) {
			item.LastReadAt = c.LastReadAt.UTC().Format(time.RFC3339)
		}
		items = append(items, item)
	}
	return SearchWeReadBooksResponse{Items: items}, nil
}

// ListBooks 查询当前用户书架书籍列表（支持状态、多选标签交集与书名/作者关键词筛选）及全局状态计数。
func (s *shelfService) ListBooks(ctx context.Context, req ListShelfBooksRequest) (ListShelfBooksResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ListShelfBooksResponse{}, err
	}

	var statusFilter domainbook.BookStatus
	normalizedStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if normalizedStatus != "" && normalizedStatus != "all" {
		parsed, ok := domainbook.ParseBookStatus(normalizedStatus)
		if !ok {
			return ListShelfBooksResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
		}
		statusFilter = parsed
	}

	keyword := strings.TrimSpace(req.Keyword)
	if utf8.RuneCountInString(keyword) > domainbook.MaxShelfKeywordRunes {
		return ListShelfBooksResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	books, counts, err := s.shelfDomain.ListBooks(ctx, domainbook.ShelfBookFilter{
		UserID:  userID,
		Status:  statusFilter,
		TagIDs:  req.TagIDs,
		Keyword: keyword,
	})
	if err != nil {
		if errors.Is(err, domainbook.ErrInvalidShelfBook) {
			return ListShelfBooksResponse{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to list shelf books", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ListShelfBooksResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	items := make([]ShelfBookDTO, 0, len(books))
	for _, b := range books {
		items = append(items, toShelfBookDTO(b))
	}
	return ListShelfBooksResponse{
		Counts: ShelfStatusCountsDTO{
			All:      counts.All,
			Reading:  counts.Reading,
			Finished: counts.Finished,
		},
		Items: items,
	}, nil
}

// AddBook 从用户微信读书书架导入书籍并确立必填阅读目标；入架时按需单次查询精确进度并支持失败降级。
func (s *shelfService) AddBook(ctx context.Context, req AddShelfBookRequest) (ShelfBookDTO, error) {
	u, apiKey, err := s.requireBoundWeReadUser(ctx)
	if err != nil {
		return ShelfBookDTO{}, err
	}

	sourceBookID := strings.TrimSpace(req.SourceBookID)
	if sourceBookID == "" || len(sourceBookID) > domainbook.MaxShelfEntityIDLen {
		return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}
	goal, err := domainbook.ValidateReadingGoal(req.ReadingGoal)
	if err != nil {
		return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	inShelfIDs, err := s.shelfDomain.ListInShelfSourceBookIDs(ctx, u.UserID, domainbook.BookSourceWeRead)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to check duplicate shelf book", slog.String("user_id", u.UserID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	if _, exists := inShelfIDs[sourceBookID]; exists {
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBookAlreadyInShelf, domainbook.ErrBookAlreadyInShelf)
	}
	if err := s.shelfDomain.EnsureReadingLimitAvailable(ctx, u.UserID); err != nil {
		if errors.Is(err, domainbook.ErrReadingBooksLimitExceeded) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBooksLimitExceeded, err)
		}
		s.logger.ErrorContext(ctx, "failed to check reading books limit before add", slog.String("user_id", u.UserID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	rawBook, err := s.shelfDomain.ResolveWeReadBook(ctx, u.UserID, apiKey, sourceBookID)
	if err != nil {
		return ShelfBookDTO{}, s.mapWeReadReadError(ctx, u.UserID, err)
	}

	var initProg *domainbook.RawBookProgress
	progCtx, cancel := context.WithTimeout(ctx, defaultSingleBookTimeout)
	prog, progErr := s.bookProgressFetcher.FetchBookProgress(progCtx, apiKey, sourceBookID)
	cancel()
	if progErr != nil {
		s.logger.WarnContext(ctx, "failed to probe initial weread book progress on add, degrading gracefully",
			slog.String("user_id", u.UserID),
			slog.String("source_book_id", sourceBookID),
			slog.String("error", progErr.Error()),
		)
	} else {
		initProg = &prog
	}

	bookID, err := s.genID()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to generate shelf book id", slog.String("user_id", u.UserID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	book, err := domainbook.NewShelfBookFromWeRead(bookID, u.UserID, rawBook, goal, initProg, s.now())
	if err != nil {
		return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	if err := s.shelfDomain.CreateBook(ctx, book); err != nil {
		if errors.Is(err, domainbook.ErrBookAlreadyInShelf) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBookAlreadyInShelf, err)
		}
		if errors.Is(err, domainbook.ErrReadingBooksLimitExceeded) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBooksLimitExceeded, err)
		}
		if errors.Is(err, domainbook.ErrInvalidShelfBook) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to create shelf book", slog.String("user_id", u.UserID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfBookDTO(*book), nil
}

// UpdateBookStatus 独立切换书架伴读状态（切回在读时校验同时在读上限）。
func (s *shelfService) UpdateBookStatus(ctx context.Context, req UpdateShelfBookStatusRequest) (ShelfBookDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfBookDTO{}, err
	}

	targetStatus, ok := domainbook.ParseBookStatus(req.Status)
	if !ok {
		return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	book, err := s.shelfDomain.UpdateShelfStatus(ctx, userID, req.BookID, targetStatus, s.now())
	if err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		if errors.Is(err, domainbook.ErrReadingBooksLimitExceeded) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBooksLimitExceeded, err)
		}
		if errors.Is(err, domainbook.ErrInvalidShelfBook) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to update shelf book status", slog.String("user_id", userID), slog.String("book_id", req.BookID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfBookDTO(*book), nil
}

// ReplaceBookTags 全量覆盖书籍关联的书架自定义标签。
func (s *shelfService) ReplaceBookTags(ctx context.Context, req ReplaceShelfBookTagsRequest) (ShelfBookDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfBookDTO{}, err
	}

	book, err := s.shelfDomain.ReplaceBookTags(ctx, userID, req.BookID, req.TagIDs, s.now())
	if err != nil {
		if errors.Is(err, domainbook.ErrInvalidShelfBook) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		if errors.Is(err, domainbook.ErrTagNotFound) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingTagNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to replace shelf book tags", slog.String("user_id", userID), slog.String("book_id", req.BookID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfBookDTO(*book), nil
}

// DeleteBook 从书架硬删除书籍及其标签关联与核心概念。
func (s *shelfService) DeleteBook(ctx context.Context, req DeleteShelfBookRequest) (DeleteShelfBookResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return DeleteShelfBookResponse{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	if err := s.shelfDomain.DeleteBook(ctx, userID, bookID); err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return DeleteShelfBookResponse{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to delete shelf book", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return DeleteShelfBookResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return DeleteShelfBookResponse{BookID: bookID}, nil
}

// GetBook 获取当前用户书架中单本书籍主页完整详情（含核心概念列表）。
func (s *shelfService) GetBook(ctx context.Context, req GetShelfBookRequest) (ShelfBookDetailDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfBookDetailDTO{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	if bookID == "" || len(bookID) > domainbook.MaxShelfEntityIDLen {
		return ShelfBookDetailDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	book, err := s.shelfDomain.GetBook(ctx, userID, bookID)
	if err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return ShelfBookDetailDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to get shelf book", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return ShelfBookDetailDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	concepts, err := s.shelfDomain.ListConcepts(ctx, userID, book.BookID)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list book concepts", slog.String("user_id", userID), slog.String("book_id", book.BookID), slog.String("error", err.Error()))
		return ShelfBookDetailDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	conceptDTOs := make([]BookConceptDTO, 0, len(concepts))
	for _, c := range concepts {
		conceptDTOs = append(conceptDTOs, toBookConceptDTO(c))
	}
	return ShelfBookDetailDTO{
		ShelfBookDTO: toShelfBookDTO(*book),
		Concepts:     conceptDTOs,
	}, nil
}

// UpdateBookGoal 更新书籍阅读目标/动机（必填，1..500 字符）。
func (s *shelfService) UpdateBookGoal(ctx context.Context, req UpdateShelfBookGoalRequest) (ShelfBookDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfBookDTO{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	if bookID == "" || len(bookID) > domainbook.MaxShelfEntityIDLen {
		return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	book, err := s.shelfDomain.UpdateReadingGoal(ctx, userID, bookID, req.ReadingGoal, s.now())
	if err != nil {
		if errors.Is(err, domainbook.ErrInvalidShelfBook) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return ShelfBookDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to update shelf book reading goal", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return ShelfBookDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfBookDTO(*book), nil
}

// CreateConcept 为指定书籍新增核心概念词条。
func (s *shelfService) CreateConcept(ctx context.Context, req CreateBookConceptRequest) (BookConceptDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return BookConceptDTO{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	if bookID == "" || len(bookID) > domainbook.MaxShelfEntityIDLen {
		return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}
	if _, err := domainbook.ValidateConceptName(req.Name); err != nil {
		return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}
	if _, err := domainbook.ValidateConceptDescription(req.Description); err != nil {
		return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	conceptID, err := s.genID()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to generate book concept id", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return BookConceptDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	concept, err := domainbook.NewBookConcept(conceptID, bookID, userID, req.Name, req.Description, s.now())
	if err != nil {
		return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	if err := s.shelfDomain.CreateConcept(ctx, concept); err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		if errors.Is(err, domainbook.ErrConceptAlreadyExists) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingConceptAlreadyExists, err)
		}
		if errors.Is(err, domainbook.ErrConceptsLimitExceeded) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingConceptsLimitExceeded, err)
		}
		if errors.Is(err, domainbook.ErrInvalidBookConcept) {
			return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to create book concept", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("error", err.Error()))
		return BookConceptDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toBookConceptDTO(*concept), nil
}

// UpdateConcept 编辑指定书籍的核心概念词条。
func (s *shelfService) UpdateConcept(ctx context.Context, req UpdateBookConceptRequest) (BookConceptDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return BookConceptDTO{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	conceptID := strings.TrimSpace(req.ConceptID)
	if bookID == "" || len(bookID) > domainbook.MaxShelfEntityIDLen || conceptID == "" || len(conceptID) > domainbook.MaxShelfEntityIDLen {
		return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	concept, err := s.shelfDomain.UpdateConcept(ctx, userID, bookID, conceptID, req.Name, req.Description, s.now())
	if err != nil {
		if errors.Is(err, domainbook.ErrInvalidBookConcept) {
			return BookConceptDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		if errors.Is(err, domainbook.ErrConceptNotFound) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingConceptNotFound, err)
		}
		if errors.Is(err, domainbook.ErrConceptAlreadyExists) {
			return BookConceptDTO{}, apperr.Of(apperr.KindReadingConceptAlreadyExists, err)
		}
		s.logger.ErrorContext(ctx, "failed to update book concept", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("concept_id", conceptID), slog.String("error", err.Error()))
		return BookConceptDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toBookConceptDTO(*concept), nil
}

// DeleteConcept 删除指定书籍的核心概念词条。
func (s *shelfService) DeleteConcept(ctx context.Context, req DeleteBookConceptRequest) (DeleteBookConceptResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return DeleteBookConceptResponse{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	conceptID := strings.TrimSpace(req.ConceptID)
	if bookID == "" || len(bookID) > domainbook.MaxShelfEntityIDLen || conceptID == "" || len(conceptID) > domainbook.MaxShelfEntityIDLen {
		return DeleteBookConceptResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	if err := s.shelfDomain.DeleteConcept(ctx, userID, bookID, conceptID); err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return DeleteBookConceptResponse{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		if errors.Is(err, domainbook.ErrConceptNotFound) {
			return DeleteBookConceptResponse{}, apperr.Of(apperr.KindReadingConceptNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to delete book concept", slog.String("user_id", userID), slog.String("book_id", bookID), slog.String("concept_id", conceptID), slog.String("error", err.Error()))
		return DeleteBookConceptResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return DeleteBookConceptResponse{ConceptID: conceptID}, nil
}

// ListTags 查询当前用户的全部自定义书架标签及关联书籍数量。
func (s *shelfService) ListTags(ctx context.Context, _ ListShelfTagsRequest) (ListShelfTagsResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ListShelfTagsResponse{}, err
	}

	tags, err := s.shelfDomain.ListTags(ctx, userID)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list shelf tags", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ListShelfTagsResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	items := make([]ShelfTagDTO, 0, len(tags))
	for _, t := range tags {
		items = append(items, toShelfTagDTO(t))
	}
	return ListShelfTagsResponse{Items: items}, nil
}

// CreateTag 创建新的书架自定义标签。
func (s *shelfService) CreateTag(ctx context.Context, req CreateShelfTagRequest) (ShelfTagDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfTagDTO{}, err
	}

	if _, err := domainbook.ValidateShelfTagName(req.Name); err != nil {
		return ShelfTagDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	tagID, err := s.genID()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to generate shelf tag id", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ShelfTagDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}

	tag, err := domainbook.NewShelfTag(tagID, userID, req.Name, s.now())
	if err != nil {
		return ShelfTagDTO{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	if err := s.shelfDomain.CreateTag(ctx, tag); err != nil {
		if errors.Is(err, domainbook.ErrTagAlreadyExists) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindReadingTagAlreadyExists, err)
		}
		if errors.Is(err, domainbook.ErrTagsLimitExceeded) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindReadingTagsLimitExceeded, err)
		}
		if errors.Is(err, domainbook.ErrInvalidShelfTag) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		s.logger.ErrorContext(ctx, "failed to create shelf tag", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ShelfTagDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfTagDTO(*tag), nil
}

// RenameTag 重命名指定自定义书架标签。
func (s *shelfService) RenameTag(ctx context.Context, req RenameShelfTagRequest) (ShelfTagDTO, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ShelfTagDTO{}, err
	}

	tag, err := s.shelfDomain.RenameTag(ctx, userID, req.TagID, req.Name, s.now())
	if err != nil {
		if errors.Is(err, domainbook.ErrInvalidShelfTag) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindInvalidParams, err)
		}
		if errors.Is(err, domainbook.ErrTagNotFound) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindReadingTagNotFound, err)
		}
		if errors.Is(err, domainbook.ErrTagAlreadyExists) {
			return ShelfTagDTO{}, apperr.Of(apperr.KindReadingTagAlreadyExists, err)
		}
		s.logger.ErrorContext(ctx, "failed to rename shelf tag", slog.String("user_id", userID), slog.String("tag_id", req.TagID), slog.String("error", err.Error()))
		return ShelfTagDTO{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return toShelfTagDTO(*tag), nil
}

// DeleteTag 硬删除指定自定义书架标签及其关联记录（绝不影响书籍）。
func (s *shelfService) DeleteTag(ctx context.Context, req DeleteShelfTagRequest) (DeleteShelfTagResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return DeleteShelfTagResponse{}, err
	}

	tagID := strings.TrimSpace(req.TagID)
	if err := s.shelfDomain.DeleteTag(ctx, userID, tagID); err != nil {
		if errors.Is(err, domainbook.ErrTagNotFound) {
			return DeleteShelfTagResponse{}, apperr.Of(apperr.KindReadingTagNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to delete shelf tag", slog.String("user_id", userID), slog.String("tag_id", tagID), slog.String("error", err.Error()))
		return DeleteShelfTagResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return DeleteShelfTagResponse{TagID: tagID}, nil
}

// GetConnectors 查询当前用户的阅读连接器配置（底层读取 user_configs）。
func (s *shelfService) GetConnectors(ctx context.Context, _ GetReadingConnectorsRequest) (ReadingConnectorsResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ReadingConnectorsResponse{}, err
	}

	cfg, err := s.userDomain.GetUserConfig(ctx, userID, configKeyWeReadImport)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to get reading connectors config", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ReadingConnectorsResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	if cfg == nil {
		return ReadingConnectorsResponse{
			WeReadImport: WeReadImportConnectorDTO{Enabled: false},
		}, nil
	}
	return ReadingConnectorsResponse{
		WeReadImport: WeReadImportConnectorDTO{
			Enabled:   cfg.Enabled,
			UpdatedAt: cfg.UpdatedAt.UTC().Format(time.RFC3339),
		},
	}, nil
}

// UpdateWeReadImportConnector 更新当前用户的微信读书笔记导入开关（底层幂等写入 user_configs）。
func (s *shelfService) UpdateWeReadImportConnector(ctx context.Context, req UpdateWeReadImportConnectorRequest) (ReadingConnectorsResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ReadingConnectorsResponse{}, err
	}
	if req.Enabled == nil {
		return ReadingConnectorsResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	cfg, err := s.userDomain.SaveUserConfig(ctx, userID, configKeyWeReadImport, *req.Enabled, nil, s.now())
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to save weread import connector config", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ReadingConnectorsResponse{}, apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return ReadingConnectorsResponse{
		WeReadImport: WeReadImportConnectorDTO{
			Enabled:   cfg.Enabled,
			UpdatedAt: cfg.UpdatedAt.UTC().Format(time.RFC3339),
		},
	}, nil
}

// InvalidateUserWeReadShelf 幂等失效指定用户的微信读书个人书架读模型缓存（供事件消费者响应凭据变更事件调用）。
func (s *shelfService) InvalidateUserWeReadShelf(ctx context.Context, userID string) error {
	return s.shelfDomain.InvalidateWeReadShelf(ctx, userID)
}

func (s *shelfService) requireBoundWeReadUser(ctx context.Context) (*domainuser.User, string, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return nil, "", err
	}
	u, err := s.userDomain.GetActiveByUserID(ctx, userID)
	if err != nil {
		if isInactiveOrMissingUser(err) {
			return nil, "", apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logger.ErrorContext(ctx, "failed to load active user for shelf operation", slog.String("user_id", userID), slog.String("error", err.Error()))
		return nil, "", apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	cred, bound := u.Credential(domainuser.CredentialProviderWeRead)
	if !bound {
		return nil, "", apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}
	if strings.TrimSpace(cred.Secret) == "" {
		s.logger.WarnContext(ctx, "weread credential secret is undecryptable", slog.String("user_id", u.UserID))
		return nil, "", apperr.Of(apperr.KindReadingShelfServiceFailed, nil)
	}
	return u, cred.Secret, nil
}

func (s *shelfService) mapWeReadReadError(ctx context.Context, userID string, err error) error {
	if errors.Is(err, domainbook.ErrWeReadBookNotFound) {
		return apperr.Of(apperr.KindReadingWeReadBookNotFound, err)
	}
	if errors.Is(err, domainbook.ErrProgressWeReadKeyRejected) {
		return apperr.Of(apperr.KindReadingWeReadKeyInvalid, err)
	}
	if errors.Is(err, domainbook.ErrProgressUpstreamUnavailable) {
		s.logger.WarnContext(ctx, "weread upstream unavailable while reading shelf", slog.String("user_id", userID), slog.String("error", err.Error()))
		return apperr.Of(apperr.KindReadingWeReadUnavailable, err)
	}
	s.logger.ErrorContext(ctx, "failed to read weread shelf", slog.String("user_id", userID), slog.String("error", err.Error()))
	return apperr.Of(apperr.KindReadingShelfServiceFailed, err)
}

func requireSessionUserID(ctx context.Context) (string, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || strings.TrimSpace(sess.UserID) == "" || !sess.Provider.IsValid() {
		return "", apperr.Of(apperr.KindAuthUnauthorized, nil)
	}
	return strings.TrimSpace(sess.UserID), nil
}

func toShelfBookDTO(b domainbook.ShelfBook) ShelfBookDTO {
	tags := make([]ShelfTagRefDTO, 0, len(b.Tags))
	for _, t := range b.Tags {
		tags = append(tags, ShelfTagRefDTO{
			TagID: t.TagID,
			Name:  t.Name,
		})
	}
	dto := ShelfBookDTO{
		BookID:        b.BookID,
		Source:        string(b.Source),
		SourceBookID:  b.SourceBookID,
		Title:         b.Title,
		Author:        b.Author,
		Cover:         b.Cover,
		Genre:         b.Genre,
		URL:           b.URL,
		ReadingGoal:   b.ReadingGoal,
		SourceStatus:  string(b.SourceStatus),
		ShelfStatus:   string(b.ShelfStatus),
		Progress:      b.Progress,
		Tags:          tags,
		FragmentCount: b.FragmentCount,
		CreatedAt:     b.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     b.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if !domainbook.IsZeroLastReadAt(b.LastReadAt) {
		dto.LastReadAt = b.LastReadAt.UTC().Format(time.RFC3339)
	}
	return dto
}

func toShelfTagDTO(t domainbook.ShelfTag) ShelfTagDTO {
	return ShelfTagDTO{
		TagID:     t.TagID,
		Name:      t.Name,
		BookCount: t.BookCount,
		CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: t.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toBookConceptDTO(c domainbook.BookConcept) BookConceptDTO {
	return BookConceptDTO{
		ConceptID:   c.ConceptID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
