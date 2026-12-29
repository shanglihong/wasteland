package reading

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubWeReadShelfReader struct {
	listFn func(ctx context.Context, userID, apiKey string, forceRefresh bool) (domainbook.RawShelfBooks, error)
}

func (r *stubWeReadShelfReader) ListShelfBooks(ctx context.Context, userID, apiKey string, forceRefresh bool) (domainbook.RawShelfBooks, error) {
	return r.listFn(ctx, userID, apiKey, forceRefresh)
}

func (r *stubWeReadShelfReader) InvalidateUserShelf(_ context.Context, _ string) error {
	return nil
}

type memShelfRepo struct {
	mu       sync.RWMutex
	books    map[string]*domainbook.ShelfBook
	tags     map[string]*domainbook.ShelfTag
	bookTags map[string][]string
	concepts map[string]*domainbook.BookConcept
}

func newMemShelfRepo() *memShelfRepo {
	return &memShelfRepo{
		books:    make(map[string]*domainbook.ShelfBook),
		tags:     make(map[string]*domainbook.ShelfTag),
		bookTags: make(map[string][]string),
		concepts: make(map[string]*domainbook.BookConcept),
	}
}

func (r *memShelfRepo) ListBooks(_ context.Context, filter domainbook.ShelfBookFilter) ([]domainbook.ShelfBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domainbook.ShelfBook
	for _, b := range r.books {
		if b.UserID != filter.UserID {
			continue
		}
		if filter.Status != "" && b.ShelfStatus != filter.Status {
			continue
		}
		cp := *b
		cp.Tags = r.tagsForBookLocked(b.BookID)
		out = append(out, cp)
	}
	return out, nil
}

func (r *memShelfRepo) CountBooksByStatus(_ context.Context, userID string) (domainbook.ShelfStatusCounts, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var c domainbook.ShelfStatusCounts
	for _, b := range r.books {
		if b.UserID != userID {
			continue
		}
		c.All++
		if b.ShelfStatus == domainbook.BookStatusFinished {
			c.Finished++
		} else {
			c.Reading++
		}
	}
	return c, nil
}

func (r *memShelfRepo) ListInShelfSourceBookIDs(_ context.Context, userID string, source domainbook.BookSource) (map[string]struct{}, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]struct{})
	for _, b := range r.books {
		if b.UserID == userID && b.Source == source {
			out[b.SourceBookID] = struct{}{}
		}
	}
	return out, nil
}

func (r *memShelfRepo) ListReadingBooksForProgress(_ context.Context, userID string, limit int) ([]domainbook.ShelfBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domainbook.ShelfBook
	for _, b := range r.books {
		if b.UserID == userID && b.ShelfStatus == domainbook.BookStatusReading {
			out = append(out, *b)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *memShelfRepo) GetBookByID(_ context.Context, userID string, bookID string) (*domainbook.ShelfBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return nil, domainbook.ErrBookNotFound
	}
	cp := *b
	cp.Tags = r.tagsForBookLocked(b.BookID)
	return &cp, nil
}

func (r *memShelfRepo) CreateBook(_ context.Context, book *domainbook.ShelfBook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.books {
		if existing.UserID == book.UserID && existing.Source == book.Source && existing.SourceBookID == book.SourceBookID {
			return domainbook.ErrBookAlreadyInShelf
		}
	}
	cp := *book
	r.books[book.BookID] = &cp
	return nil
}

func (r *memShelfRepo) UpdateShelfStatus(_ context.Context, userID string, bookID string, status domainbook.BookStatus, updatedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return domainbook.ErrBookNotFound
	}
	b.ShelfStatus = status
	b.UpdatedAt = updatedAt
	return nil
}

func (r *memShelfRepo) UpdateReadingGoal(_ context.Context, userID string, bookID string, readingGoal string, updatedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return domainbook.ErrBookNotFound
	}
	b.ReadingGoal = readingGoal
	b.UpdatedAt = updatedAt
	return nil
}

func (r *memShelfRepo) ListConcepts(_ context.Context, userID string, bookID string) ([]domainbook.BookConcept, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domainbook.BookConcept
	for _, c := range r.concepts {
		if c.UserID == userID && c.BookID == bookID {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (r *memShelfRepo) CreateConcept(_ context.Context, concept *domainbook.BookConcept) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.concepts {
		if existing.BookID == concept.BookID && strings.EqualFold(existing.Name, concept.Name) {
			return domainbook.ErrConceptAlreadyExists
		}
	}
	cp := *concept
	r.concepts[concept.ConceptID] = &cp
	return nil
}

func (r *memShelfRepo) UpdateConcept(_ context.Context, userID string, bookID string, conceptID string, name string, description string, updatedAt time.Time) (*domainbook.BookConcept, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return nil, domainbook.ErrBookNotFound
	}
	target, ok := r.concepts[conceptID]
	if !ok || target.UserID != userID || target.BookID != bookID {
		return nil, domainbook.ErrConceptNotFound
	}
	for _, existing := range r.concepts {
		if existing.BookID == bookID && existing.ConceptID != conceptID && strings.EqualFold(existing.Name, name) {
			return nil, domainbook.ErrConceptAlreadyExists
		}
	}
	target.Name = name
	target.Description = description
	target.UpdatedAt = updatedAt
	cp := *target
	return &cp, nil
}

func (r *memShelfRepo) DeleteConcept(_ context.Context, userID string, bookID string, conceptID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return domainbook.ErrBookNotFound
	}
	target, ok := r.concepts[conceptID]
	if !ok || target.UserID != userID || target.BookID != bookID {
		return domainbook.ErrConceptNotFound
	}
	delete(r.concepts, conceptID)
	return nil
}

func (r *memShelfRepo) ReplaceBookTags(_ context.Context, userID string, bookID string, tagIDs []string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return domainbook.ErrBookNotFound
	}
	for _, tid := range tagIDs {
		t, exists := r.tags[tid]
		if !exists || t.UserID != userID {
			return domainbook.ErrTagNotFound
		}
	}
	r.bookTags[bookID] = append([]string(nil), tagIDs...)
	b.UpdatedAt = now
	return nil
}

func (r *memShelfRepo) DeleteBook(_ context.Context, userID string, bookID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[bookID]
	if !ok || b.UserID != userID {
		return domainbook.ErrBookNotFound
	}
	delete(r.books, bookID)
	delete(r.bookTags, bookID)
	for cid, c := range r.concepts {
		if c.BookID == bookID {
			delete(r.concepts, cid)
		}
	}
	return nil
}

func (r *memShelfRepo) BatchUpdateWeReadProgress(_ context.Context, userID string, updates []domainbook.ShelfBookProgressUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range updates {
		if b, ok := r.books[u.BookID]; ok && b.UserID == userID {
			b.Progress = u.Progress
			b.LastReadAt = u.LastReadAt
			b.SourceStatus = u.SourceStatus
			b.UpdatedAt = u.UpdatedAt
		}
	}
	return nil
}

func (r *memShelfRepo) ListTags(_ context.Context, userID string) ([]domainbook.ShelfTag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domainbook.ShelfTag
	for _, t := range r.tags {
		if t.UserID == userID {
			cp := *t
			out = append(out, cp)
		}
	}
	return out, nil
}

func (r *memShelfRepo) CreateTag(_ context.Context, tag *domainbook.ShelfTag) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.tags {
		if existing.UserID == tag.UserID && existing.Name == tag.Name {
			return domainbook.ErrTagAlreadyExists
		}
	}
	cp := *tag
	r.tags[tag.TagID] = &cp
	return nil
}

func (r *memShelfRepo) RenameTag(_ context.Context, userID string, tagID string, name string, updatedAt time.Time) (*domainbook.ShelfTag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tags[tagID]
	if !ok || t.UserID != userID {
		return nil, domainbook.ErrTagNotFound
	}
	for _, existing := range r.tags {
		if existing.UserID == userID && existing.TagID != tagID && existing.Name == name {
			return nil, domainbook.ErrTagAlreadyExists
		}
	}
	t.Name = name
	t.UpdatedAt = updatedAt
	cp := *t
	return &cp, nil
}

func (r *memShelfRepo) DeleteTag(_ context.Context, userID string, tagID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tags[tagID]
	if !ok || t.UserID != userID {
		return domainbook.ErrTagNotFound
	}
	delete(r.tags, tagID)
	for bk, tids := range r.bookTags {
		filtered := make([]string, 0, len(tids))
		for _, id := range tids {
			if id != tagID {
				filtered = append(filtered, id)
			}
		}
		r.bookTags[bk] = filtered
	}
	return nil
}

func (r *memShelfRepo) tagsForBookLocked(bookID string) []domainbook.ShelfTag {
	tids := r.bookTags[bookID]
	out := make([]domainbook.ShelfTag, 0, len(tids))
	for _, tid := range tids {
		if t, ok := r.tags[tid]; ok {
			out = append(out, *t)
		}
	}
	return out
}

func TestShelfService_SearchWeReadBooksAndAddLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	boundUser, _ := domainuser.NewUser("800001", "张三", "", "", domainuser.StatusActive, nil, now, now)
	cred, _ := domainuser.NewCredential("800001", domainuser.CredentialProviderWeRead, "enc", "wrk-••••••••1234", now, now)
	cred.Secret = "wrk-secret-1234"
	boundUser.Credentials = []domainuser.Credential{cred}

	repo := newMemShelfRepo()

	var lastForceRefresh atomic.Bool
	var readCalls atomic.Int32
	shelfReader := &stubWeReadShelfReader{
		listFn: func(_ context.Context, _ string, _ string, forceRefresh bool) (domainbook.RawShelfBooks, error) {
			readCalls.Add(1)
			lastForceRefresh.Store(forceRefresh)
			return domainbook.RawShelfBooks{
				{
					BookID:         "w1",
					Title:          "置身事内",
					Author:         "兰小欢",
					Cover:          "https://cdn.weread.qq.com/cover/w1.jpg",
					Genre:          "经济学",
					ReadUpdateTime: now.Add(-time.Hour),
					FinishReading:  false,
					URL:            "https://weread.qq.com/web/reader/w1",
				},
				{
					BookID:        "w2",
					Title:         "思考，快与慢",
					Author:        "卡尼曼",
					Genre:         "心理学",
					FinishReading: true,
					URL:           "https://weread.qq.com/web/reader/w2",
				},
				{
					BookID: "w_secret",
					Title:  "私密书",
					Secret: true,
					URL:    "https://weread.qq.com/web/reader/ws",
				},
			}, nil
		},
	}
	shelfDomain := domainbook.NewShelfDomainService(repo, shelfReader, 3, 7, 50)
	fetcher := &stubProgressFetcher{
		fetchProgressFn: func(_ context.Context, _ string, bookID string) (domainbook.RawBookProgress, error) {
			if bookID == "w1" {
				return domainbook.RawBookProgress{BookID: "w1", Progress: 42, UpdateTime: now.Add(-10 * time.Minute)}, nil
			}
			return domainbook.RawBookProgress{}, errors.New("upstream timeout")
		},
	}

	svc, err := NewShelfService(
		&stubProgressUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) { return boundUser, nil },
		},
		shelfDomain,
		fetcher,
		logger,
	)
	if err != nil {
		t.Fatalf("NewShelfService() error: %v", err)
	}
	svc.(*shelfService).now = func() time.Time { return now }

	ctx := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "s1", UserID: "800001", Provider: commonauth.ProviderFeishu,
	})

	// 1. 搜索透传 forceRefresh=false 与按题材过滤；refresh=true 透传 forceRefresh=true
	res1, err := svc.SearchWeReadBooks(ctx, SearchWeReadBooksRequest{})
	if err != nil || len(res1.Items) != 2 || lastForceRefresh.Load() {
		t.Fatalf("first SearchWeReadBooks = (%+v, %v, forceRefresh=%v)", res1, err, lastForceRefresh.Load())
	}
	res2, err := svc.SearchWeReadBooks(ctx, SearchWeReadBooksRequest{Keyword: "心理"})
	if err != nil || len(res2.Items) != 1 || res2.Items[0].SourceBookID != "w2" || res2.Items[0].Progress != 100 {
		t.Fatalf("SearchWeReadBooks(心理) = (%+v, %v)", res2, err)
	}
	if _, err := svc.SearchWeReadBooks(ctx, SearchWeReadBooksRequest{Refresh: true}); err != nil || !lastForceRefresh.Load() || readCalls.Load() != 3 {
		t.Fatalf("refresh SearchWeReadBooks err=%v forceRefresh=%v calls=%d", err, lastForceRefresh.Load(), readCalls.Load())
	}

	// 2. 入架 w1（探测到精确进度 42%，双状态均 reading）
	added1, err := svc.AddBook(ctx, AddShelfBookRequest{SourceBookID: "w1", ReadingGoal: "理解地方财政"})
	if err != nil || added1.Progress != 42 || added1.ShelfStatus != "reading" || added1.SourceStatus != "reading" {
		t.Fatalf("AddBook(w1) = (%+v, %v)", added1, err)
	}
	// 重复入架返回 409
	if _, err := svc.AddBook(ctx, AddShelfBookRequest{SourceBookID: "w1", ReadingGoal: "再次入架"}); !apperr.IsKind(err, apperr.KindReadingBookAlreadyInShelf) {
		t.Fatalf("duplicate AddBook err = %v, want KindReadingBookAlreadyInShelf", err)
	}
	// w1 微信读书未读完，仍允许在 Wasteland 独立切为 finished 并切回 reading
	finished1, err := svc.UpdateBookStatus(ctx, UpdateShelfBookStatusRequest{BookID: added1.BookID, Status: "finished"})
	if err != nil || finished1.ShelfStatus != "finished" || finished1.SourceStatus != "reading" {
		t.Fatalf("UpdateBookStatus(w1 -> finished) = (%+v, %v)", finished1, err)
	}
	if _, err := svc.UpdateBookStatus(ctx, UpdateShelfBookStatusRequest{BookID: added1.BookID, Status: "reading"}); err != nil {
		t.Fatalf("UpdateBookStatus(w1 -> reading) unexpected error: %v", err)
	}

	// 3. 入架 w2（单书进度探测失败静默降级，仍以 finishReading=true 得出 progress=100, sourceStatus=finished, shelfStatus=reading）
	added2, err := svc.AddBook(ctx, AddShelfBookRequest{SourceBookID: "w2", ReadingGoal: "梳理认知偏误"})
	if err != nil || added2.Progress != 100 || added2.SourceStatus != "finished" || added2.ShelfStatus != "reading" || added2.LastReadAt != "" {
		t.Fatalf("AddBook(w2 degraded) = (%+v, %v)", added2, err)
	}
	// w2 微信读书已读完，允许手动切为 finished
	updated2, err := svc.UpdateBookStatus(ctx, UpdateShelfBookStatusRequest{BookID: added2.BookID, Status: "finished"})
	if err != nil || updated2.ShelfStatus != "finished" {
		t.Fatalf("UpdateBookStatus(w2 -> finished) = (%+v, %v)", updated2, err)
	}

	// 4. 创建标签、关联标签、删除标签不影响书籍
	tag, err := svc.CreateTag(ctx, CreateShelfTagRequest{Name: "经济学"})
	if err != nil {
		t.Fatalf("CreateTag() error: %v", err)
	}
	withTag, err := svc.ReplaceBookTags(ctx, ReplaceShelfBookTagsRequest{BookID: added1.BookID, TagIDs: []string{tag.TagID}})
	if err != nil || len(withTag.Tags) != 1 || withTag.Tags[0].TagID != tag.TagID {
		t.Fatalf("ReplaceBookTags() = (%+v, %v)", withTag, err)
	}
	if _, err := svc.DeleteTag(ctx, DeleteShelfTagRequest{TagID: tag.TagID}); err != nil {
		t.Fatalf("DeleteTag() error: %v", err)
	}

	// 4.5 书籍主页：更新阅读目标、核心概念增删改查、单书详情聚合
	updatedGoal, err := svc.UpdateBookGoal(ctx, UpdateShelfBookGoalRequest{BookID: added1.BookID, ReadingGoal: "  深化地方政府激励机制理解  "})
	if err != nil || updatedGoal.ReadingGoal != "深化地方政府激励机制理解" {
		t.Fatalf("UpdateBookGoal() = (%+v, %v)", updatedGoal, err)
	}
	if _, err := svc.UpdateBookGoal(ctx, UpdateShelfBookGoalRequest{BookID: added1.BookID, ReadingGoal: "   "}); !apperr.IsKind(err, apperr.KindInvalidParams) {
		t.Fatalf("UpdateBookGoal(blank) err = %v, want KindInvalidParams", err)
	}

	concept1, err := svc.CreateConcept(ctx, CreateBookConceptRequest{BookID: added1.BookID, Name: " 分税制 ", Description: " 1994年改革 "})
	if err != nil || concept1.Name != "分税制" || concept1.Description != "1994年改革" {
		t.Fatalf("CreateConcept() = (%+v, %v)", concept1, err)
	}
	if _, err := svc.CreateConcept(ctx, CreateBookConceptRequest{BookID: added1.BookID, Name: "分税制"}); !apperr.IsKind(err, apperr.KindReadingConceptAlreadyExists) {
		t.Fatalf("duplicate CreateConcept err = %v, want KindReadingConceptAlreadyExists", err)
	}
	concept1Updated, err := svc.UpdateConcept(ctx, UpdateBookConceptRequest{BookID: added1.BookID, ConceptID: concept1.ConceptID, Name: "土地财政", Description: "新说明"})
	if err != nil || concept1Updated.Name != "土地财政" || concept1Updated.Description != "新说明" {
		t.Fatalf("UpdateConcept() = (%+v, %v)", concept1Updated, err)
	}
	detail, err := svc.GetBook(ctx, GetShelfBookRequest{BookID: added1.BookID})
	if err != nil || detail.BookID != added1.BookID || detail.ReadingGoal != "深化地方政府激励机制理解" || len(detail.Concepts) != 1 || detail.Concepts[0].ConceptID != concept1.ConceptID {
		t.Fatalf("GetBook() = (%+v, %v)", detail, err)
	}
	if _, err := svc.DeleteConcept(ctx, DeleteBookConceptRequest{BookID: added1.BookID, ConceptID: concept1.ConceptID}); err != nil {
		t.Fatalf("DeleteConcept() error: %v", err)
	}

	// 5. 移除书籍（硬删除）后可重新入架
	if _, err := svc.DeleteBook(ctx, DeleteShelfBookRequest{BookID: added1.BookID}); err != nil {
		t.Fatalf("DeleteBook() error: %v", err)
	}
	if _, err := svc.AddBook(ctx, AddShelfBookRequest{SourceBookID: "w1", ReadingGoal: "重读目标"}); err != nil {
		t.Fatalf("re-AddBook(w1) after hard delete error: %v", err)
	}

	// 6. 阅读连接器配置查询（默认关闭）与更新持久化（校验缺失 enabled 返回 INVALID_PARAMS）
	connInitial, err := svc.GetConnectors(ctx, GetReadingConnectorsRequest{})
	if err != nil || connInitial.WeReadImport.Enabled {
		t.Fatalf("initial GetConnectors() = (%+v, %v), want enabled=false", connInitial, err)
	}
	if _, err := svc.UpdateWeReadImportConnector(ctx, UpdateWeReadImportConnectorRequest{}); !apperr.IsKind(err, apperr.KindInvalidParams) {
		t.Fatalf("UpdateWeReadImportConnector(nil) err = %v, want KindInvalidParams", err)
	}
	enableTrue := true
	connSaved, err := svc.UpdateWeReadImportConnector(ctx, UpdateWeReadImportConnectorRequest{Enabled: &enableTrue})
	if err != nil || !connSaved.WeReadImport.Enabled || connSaved.WeReadImport.UpdatedAt == "" {
		t.Fatalf("UpdateWeReadImportConnector(true) = (%+v, %v)", connSaved, err)
	}
	connLoaded, err := svc.GetConnectors(ctx, GetReadingConnectorsRequest{})
	if err != nil || !connLoaded.WeReadImport.Enabled {
		t.Fatalf("GetConnectors() after save = (%+v, %v), want enabled=true", connLoaded, err)
	}
}
