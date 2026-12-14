package reading

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

type stubRankFetcher struct {
	categoryID domainreading.RankCategoryID
	books      []domainreading.RawRankBook
	err        error
}

func (f *stubRankFetcher) CategoryID() domainreading.RankCategoryID { return f.categoryID }
func (f *stubRankFetcher) Fetch(_ context.Context) ([]domainreading.RawRankBook, error) {
	return f.books, f.err
}

type stubRankStore struct {
	mu           sync.Mutex
	current      *domainreading.RankSnapshot
	prev         *domainreading.RankSnapshot
	sourceCache  map[domainreading.RankCategoryID][]domainreading.RawRankBook
	getErr       error
	saveErr      error
	lastSavePrev *domainreading.RankSnapshot
}

func newStubRankStore() *stubRankStore {
	return &stubRankStore{
		sourceCache: make(map[domainreading.RankCategoryID][]domainreading.RawRankBook),
	}
}

func (s *stubRankStore) GetCurrent(_ context.Context) (*domainreading.RankSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.current == nil {
		return nil, domainreading.ErrRankSnapshotNotFound
	}
	return s.current, nil
}

func (s *stubRankStore) GetPrev(_ context.Context) (*domainreading.RankSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prev == nil {
		return nil, domainreading.ErrRankSnapshotNotFound
	}
	return s.prev, nil
}

func (s *stubRankStore) SaveSnapshots(_ context.Context, current *domainreading.RankSnapshot, prev *domainreading.RankSnapshot, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.lastSavePrev = prev
	if prev != nil {
		s.prev = prev
	}
	s.current = current
	return nil
}

func (s *stubRankStore) GetSourceCache(_ context.Context, categoryID domainreading.RankCategoryID) ([]domainreading.RawRankBook, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	books, ok := s.sourceCache[categoryID]
	if !ok {
		return nil, domainreading.ErrRankSnapshotNotFound
	}
	return books, nil
}

func (s *stubRankStore) SaveSourceCache(_ context.Context, categoryID domainreading.RankCategoryID, books []domainreading.RawRankBook, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sourceCache[categoryID] = books
	return nil
}

func makeRaw(cat domainreading.RankCategoryID, id, title string) domainreading.RawRankBook {
	return domainreading.RawRankBook{
		CategoryID:  cat,
		BookID:      id,
		Title:       title,
		Author:      "测试作者",
		Cover:       "https://cdn.weread.qq.com/cover/" + id + ".jpg",
		Genre:       "文学",
		RatingLabel: "推荐值 94%",
		Summary:     "简介",
		URL:         "https://weread.qq.com/web/reader/" + id,
	}
}

func TestRankService_GetSnapshotUnavailableAndInternalError(t *testing.T) {
	store := newStubRankStore()
	svc, err := NewRankService(domainreading.NewRankDomainService(), store, nil, RankOptions{}, nil)
	if err != nil {
		t.Fatalf("NewRankService error: %v", err)
	}

	_, err = svc.GetRankSnapshot(context.Background(), GetRanksRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeReadingRankUnavailable || appErr.HTTPStatus != 503 {
		t.Fatalf("expected 503 READING_RANK_UNAVAILABLE, got %v", err)
	}

	store.getErr = errors.New("redis connection refused")
	_, err = svc.GetRankSnapshot(context.Background(), GetRanksRequest{})
	appErr, ok = apperr.As(err)
	if !ok || appErr.Code != apperr.CodeInternalError || appErr.HTTPStatus != 500 {
		t.Fatalf("expected 500 INTERNAL_ERROR, got %v", err)
	}
}

func TestRankService_RefreshColdStartFallbackAndChangeAwarePrevRolling(t *testing.T) {
	store := newStubRankStore()
	fRising := &stubRankFetcher{
		categoryID: domainreading.RankCategoryRising,
		books: []domainreading.RawRankBook{
			makeRaw(domainreading.RankCategoryRising, "101", "书A"),
			makeRaw(domainreading.RankCategoryRising, "102", "书B"),
			makeRaw(domainreading.RankCategoryRising, "103", "书C"),
		},
	}
	fHotSearch := &stubRankFetcher{
		categoryID: domainreading.RankCategoryHotSearch,
		books: []domainreading.RawRankBook{
			makeRaw(domainreading.RankCategoryHotSearch, "201", "热搜书"),
		},
	}
	fNewBooks := &stubRankFetcher{
		categoryID: domainreading.RankCategoryNewBooks,
		books: []domainreading.RawRankBook{
			makeRaw(domainreading.RankCategoryNewBooks, "301", "新书一"),
		},
	}

	svc, err := NewRankService(
		domainreading.NewRankDomainService(),
		store,
		[]domainreading.RankSourceFetcher{fRising, fHotSearch, fNewBooks},
		RankOptions{MaxItemsPerCategory: 8},
		nil,
	)
	if err != nil {
		t.Fatalf("NewRankService error: %v", err)
	}

	baseTime := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	svcImpl := svc.(*rankService)
	svcImpl.now = func() time.Time { return baseTime }

	// 1. 首次冷启动刷新：prev 应为 nil，仅保存 current，无 rising/new 信号
	resp1, err := svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
	if err != nil {
		t.Fatalf("first refresh error: %v", err)
	}
	if resp1.ItemCount != 5 || resp1.UpdatedAt != "2026-12-14T06:00:00Z" {
		t.Fatalf("unexpected first refresh response: %+v", resp1)
	}
	if store.prev != nil || store.current == nil {
		t.Fatalf("expected current set and prev nil on cold start, got current=%v prev=%v", store.current, store.prev)
	}

	// 1.5 冷启动后数据未变且尚无 prev：应继续传 savePrev=nil，不生成伪 prev
	svcImpl.now = func() time.Time { return baseTime.Add(2 * time.Hour) }
	if _, err := svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{}); err != nil {
		t.Fatalf("unchanged cold-start refresh error: %v", err)
	}
	if store.lastSavePrev != nil || store.prev != nil {
		t.Fatalf("expected savePrev and prev remain nil when unchanged without prev, got lastSavePrev=%v prev=%v", store.lastSavePrev, store.prev)
	}
	firstSnap := store.current

	// 2. 第二轮发生实际变化（103 从第 3 升至第 1 -> rising "2"，同时 999 新上榜），且热搜榜失败回退缓存
	fRising.books = []domainreading.RawRankBook{
		makeRaw(domainreading.RankCategoryRising, "103", "书C"),
		makeRaw(domainreading.RankCategoryRising, "999", "新晋黑马"),
		makeRaw(domainreading.RankCategoryRising, "101", "书A"),
	}
	fHotSearch.books = nil
	fHotSearch.err = errors.New("weread timeout")
	svcImpl.now = func() time.Time { return baseTime.Add(4 * time.Hour) }

	resp2, err := svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
	if err != nil {
		t.Fatalf("second refresh error: %v", err)
	}
	if resp2.ItemCount != 5 {
		t.Fatalf("expected 5 items (including fallback hot-search), got %+v", resp2)
	}
	if store.prev != firstSnap {
		t.Fatal("expected first snapshot rolled into prev when display order changed")
	}

	got2, err := svc.GetRankSnapshot(context.Background(), GetRanksRequest{})
	if err != nil {
		t.Fatalf("GetRankSnapshot after second refresh error: %v", err)
	}
	if got2.Items[0].BookID != "103" || got2.Items[0].Signal == nil || got2.Items[0].Signal.Type != "rising" || got2.Items[0].Signal.Label != "2" {
		t.Fatalf("expected 103 rising by 2, got %+v", got2.Items[0])
	}
	if got2.Items[1].BookID != "999" || got2.Items[1].Signal == nil || got2.Items[1].Signal.Type != "new" || got2.Items[1].Signal.Label != "新" {
		t.Fatalf("expected 999 marked new, got %+v", got2.Items[1])
	}
	if got2.Items[0].Cover == "" {
		t.Fatalf("expected cover preserved in DTO, got %+v", got2.Items[0])
	}

	// 3. 第三轮数据与第二轮展示顺序完全一致：以原 prev 同步续期 TTL（不将其覆盖为第二轮 current），变化信号继续基于原 prev 保留
	secondSnap := store.current
	svcImpl.now = func() time.Time { return baseTime.Add(8 * time.Hour) }
	resp3, err := svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
	if err != nil {
		t.Fatalf("third refresh error: %v", err)
	}
	if resp3.UpdatedAt != "2026-12-14T14:00:00Z" {
		t.Fatalf("expected updatedAt refreshed to 14:00:00Z, got %s", resp3.UpdatedAt)
	}
	if store.lastSavePrev != firstSnap {
		t.Fatalf("expected SaveSnapshots called with original prev for TTL renewal, got %+v", store.lastSavePrev)
	}
	if store.prev == secondSnap || store.prev != firstSnap {
		t.Fatal("expected original prev preserved (not overwritten by current) when display order unchanged")
	}

	got3, err := svc.GetRankSnapshot(context.Background(), GetRanksRequest{})
	if err != nil {
		t.Fatalf("GetRankSnapshot after third refresh error: %v", err)
	}
	if got3.Items[0].Signal == nil || got3.Items[0].Signal.Type != "rising" || got3.Items[0].Signal.Label != "2" {
		t.Fatalf("expected rising signal preserved against original prev, got %+v", got3.Items[0])
	}
	if got3.Items[1].Signal == nil || got3.Items[1].Signal.Type != "new" {
		t.Fatalf("expected new signal preserved against original prev, got %+v", got3.Items[1])
	}
}

func TestRankService_RefreshKeepsExistingWhenAllSourcesFail(t *testing.T) {
	store := newStubRankStore()
	existing := &domainreading.RankSnapshot{
		UpdatedAt:  time.Now().UTC(),
		Categories: domainreading.DefaultRankCategories(),
		Items: []domainreading.RankItem{
			{ID: "rising:1", BookID: "1", CategoryID: domainreading.RankCategoryRising, Rank: 1, Title: "保留旧书", Author: "作者", URL: "https://weread.qq.com/1"},
		},
	}
	store.current = existing

	failing := &stubRankFetcher{
		categoryID: domainreading.RankCategoryRising,
		err:        errors.New("network unreachable"),
	}
	svc, err := NewRankService(domainreading.NewRankDomainService(), store, []domainreading.RankSourceFetcher{failing}, RankOptions{}, nil)
	if err != nil {
		t.Fatalf("NewRankService error: %v", err)
	}

	_, err = svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeReadingRankUnavailable || appErr.HTTPStatus != 503 {
		t.Fatalf("expected 503 READING_RANK_UNAVAILABLE, got %v", err)
	}
	if store.current != existing {
		t.Fatal("expected existing snapshot preserved on total failure")
	}
}

type blockingRankFetcher struct {
	started chan struct{}
	release chan struct{}
}

func (f *blockingRankFetcher) CategoryID() domainreading.RankCategoryID {
	return domainreading.RankCategoryRising
}

func (f *blockingRankFetcher) Fetch(ctx context.Context) ([]domainreading.RawRankBook, error) {
	close(f.started)
	select {
	case <-f.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return []domainreading.RawRankBook{
		makeRaw(domainreading.RankCategoryRising, "1", "阻塞测试书"),
	}, nil
}

func TestRankService_RefreshRejectsConcurrentInvocation(t *testing.T) {
	store := newStubRankStore()
	bf := &blockingRankFetcher{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	svc, err := NewRankService(domainreading.NewRankDomainService(), store, []domainreading.RankSourceFetcher{bf}, RankOptions{}, nil)
	if err != nil {
		t.Fatalf("NewRankService error: %v", err)
	}

	firstDone := make(chan error, 1)
	go func() {
		_, err := svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
		firstDone <- err
	}()

	<-bf.started
	_, err = svc.RefreshRankSnapshot(context.Background(), RefreshRanksRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeReadingRankRefreshInProgress || appErr.HTTPStatus != 409 {
		t.Fatalf("expected 409 READING_RANK_REFRESH_IN_PROGRESS, got %v", err)
	}

	close(bf.release)
	if firstErr := <-firstDone; firstErr != nil {
		t.Fatalf("first RefreshRankSnapshot unexpected error: %v", firstErr)
	}
}
