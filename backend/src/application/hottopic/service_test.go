package hottopic

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

type stubFetcher struct {
	key        string
	name       string
	categoryID domainhottopic.CategoryID
	topics     []domainhottopic.RawTopic
	err        error
}

func (f *stubFetcher) SourceKey() string                     { return f.key }
func (f *stubFetcher) SourceName() string                    { return f.name }
func (f *stubFetcher) CategoryID() domainhottopic.CategoryID { return f.categoryID }
func (f *stubFetcher) Fetch(_ context.Context) ([]domainhottopic.RawTopic, error) {
	return f.topics, f.err
}

type stubStore struct {
	mu          sync.Mutex
	current     *domainhottopic.Snapshot
	prev        *domainhottopic.Snapshot
	sourceCache map[string][]domainhottopic.RawTopic
	getErr      error
	saveErr     error
}

func newStubStore() *stubStore {
	return &stubStore{
		sourceCache: make(map[string][]domainhottopic.RawTopic),
	}
}

func (s *stubStore) GetCurrent(_ context.Context) (*domainhottopic.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.current == nil {
		return nil, domainhottopic.ErrSnapshotNotFound
	}
	return s.current, nil
}

func (s *stubStore) SaveSnapshots(_ context.Context, current *domainhottopic.Snapshot, prev *domainhottopic.Snapshot, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.prev = prev
	s.current = current
	return nil
}

func (s *stubStore) GetSourceCache(_ context.Context, sourceKey string) ([]domainhottopic.RawTopic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	topics, ok := s.sourceCache[sourceKey]
	if !ok {
		return nil, domainhottopic.ErrSnapshotNotFound
	}
	return topics, nil
}

func (s *stubStore) SaveSourceCache(_ context.Context, sourceKey string, topics []domainhottopic.RawTopic, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sourceCache[sourceKey] = topics
	return nil
}

func TestService_GetSnapshotUnavailableWhenEmpty(t *testing.T) {
	store := newStubStore()
	svc, err := NewService(domainhottopic.NewDomainService(), store, nil, Options{}, nil)
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	_, err = svc.GetSnapshot(context.Background(), GetSnapshotRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeHotTopicUnavailable || appErr.HTTPStatus != 503 {
		t.Fatalf("expected 503 HOT_TOPIC_UNAVAILABLE, got %v", err)
	}
}

func TestService_RefreshWithSingleSourceFallbackAndDiff(t *testing.T) {
	store := newStubStore()
	fNews := &stubFetcher{
		key:        "thepaper",
		name:       "澎湃新闻",
		categoryID: domainhottopic.CategoryNews,
		topics: []domainhottopic.RawTopic{
			{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: domainhottopic.CategoryNews, ExternalID: "1", Title: "新闻标题一", URL: "https://thepaper.cn/1"},
		},
	}
	fTech := &stubFetcher{
		key:        "sspai",
		name:       "少数派",
		categoryID: domainhottopic.CategoryTech,
		topics: []domainhottopic.RawTopic{
			{SourceKey: "sspai", SourceName: "少数派", CategoryID: domainhottopic.CategoryTech, ExternalID: "10", Title: "科技标题一", URL: "https://sspai.com/post/10"},
		},
	}

	svc, err := NewService(domainhottopic.NewDomainService(), store, []domainhottopic.SourceFetcher{fNews, fTech}, Options{MaxItemsPerCategory: 8}, nil)
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	// 第一轮抓取成功，同时缓存单源数据。
	firstResp, err := svc.RefreshSnapshot(context.Background(), RefreshSnapshotRequest{})
	if err != nil {
		t.Fatalf("first RefreshSnapshot error: %v", err)
	}
	if firstResp.ItemCount != 2 || firstResp.UpdatedAt == "" {
		t.Fatalf("unexpected first refresh response: %+v", firstResp)
	}
	if store.current == nil || len(store.current.Items) != 2 {
		t.Fatalf("expected 2 items after first refresh, got %+v", store.current)
	}

	// 第二轮：新闻源新增条目，科技源模拟抓取失败 -> 科技源应自动回退至兜底缓存。
	fNews.topics = []domainhottopic.RawTopic{
		{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: domainhottopic.CategoryNews, ExternalID: "2", Title: "全新新闻标题二", URL: "https://thepaper.cn/2"},
		{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: domainhottopic.CategoryNews, ExternalID: "1", Title: "新闻标题一", URL: "https://thepaper.cn/1"},
	}
	fTech.topics = nil
	fTech.err = errors.New("upstream timeout")

	secondResp, err := svc.RefreshSnapshot(context.Background(), RefreshSnapshotRequest{})
	if err != nil {
		t.Fatalf("second RefreshSnapshot error: %v", err)
	}
	if secondResp.ItemCount != 3 {
		t.Fatalf("expected 3 items in second refresh response, got %+v", secondResp)
	}
	if store.prev == nil {
		t.Fatal("expected prev snapshot saved")
	}

	resp, err := svc.GetSnapshot(context.Background(), GetSnapshotRequest{})
	if err != nil {
		t.Fatalf("GetSnapshot error: %v", err)
	}
	if len(resp.Items) != 3 {
		t.Fatalf("expected 3 items (2 news + 1 fallback tech), got %+v", resp.Items)
	}
	if resp.Items[0].ID != "thepaper:2" || resp.Items[0].Signal == nil || resp.Items[0].Signal.Type != "new" {
		t.Fatalf("expected first news item to be marked new, got %+v", resp.Items[0])
	}
}

func TestService_RefreshKeepsExistingWhenAllSourcesFail(t *testing.T) {
	store := newStubStore()
	existing := &domainhottopic.Snapshot{
		UpdatedAt:  time.Now().UTC(),
		Categories: domainhottopic.DefaultCategories(),
		Items: []domainhottopic.TopicItem{
			{ID: "thepaper:1", CategoryID: domainhottopic.CategoryNews, Rank: 1, Title: "保留的旧新闻", Source: "澎湃新闻", URL: "https://thepaper.cn/1"},
		},
	}
	store.current = existing

	failing := &stubFetcher{
		key:        "thepaper",
		name:       "澎湃新闻",
		categoryID: domainhottopic.CategoryNews,
		err:        errors.New("network down"),
	}
	svc, err := NewService(domainhottopic.NewDomainService(), store, []domainhottopic.SourceFetcher{failing}, Options{}, nil)
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	_, err = svc.RefreshSnapshot(context.Background(), RefreshSnapshotRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeHotTopicUnavailable || appErr.HTTPStatus != 503 {
		t.Fatalf("expected 503 HOT_TOPIC_UNAVAILABLE when all sources fail, got %v", err)
	}
	if store.current != existing {
		t.Fatal("expected existing snapshot preserved on total failure")
	}
}

type blockingFetcher struct {
	started chan struct{}
	release chan struct{}
}

func (f *blockingFetcher) SourceKey() string                     { return "blocking" }
func (f *blockingFetcher) SourceName() string                    { return "阻塞源" }
func (f *blockingFetcher) CategoryID() domainhottopic.CategoryID { return domainhottopic.CategoryNews }
func (f *blockingFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	close(f.started)
	select {
	case <-f.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return []domainhottopic.RawTopic{
		{SourceKey: "blocking", SourceName: "阻塞源", CategoryID: domainhottopic.CategoryNews, ExternalID: "1", Title: "阻塞源测试新闻", URL: "https://example.test/1"},
	}, nil
}

func TestService_RefreshRejectsConcurrentInvocation(t *testing.T) {
	store := newStubStore()
	bf := &blockingFetcher{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	svc, err := NewService(domainhottopic.NewDomainService(), store, []domainhottopic.SourceFetcher{bf}, Options{}, nil)
	if err != nil {
		t.Fatalf("NewService error: %v", err)
	}

	firstDone := make(chan error, 1)
	go func() {
		_, err := svc.RefreshSnapshot(context.Background(), RefreshSnapshotRequest{})
		firstDone <- err
	}()

	<-bf.started
	_, err = svc.RefreshSnapshot(context.Background(), RefreshSnapshotRequest{})
	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeHotTopicRefreshInProgress || appErr.HTTPStatus != 409 {
		t.Fatalf("expected 409 HOT_TOPIC_REFRESH_IN_PROGRESS, got %v", err)
	}

	close(bf.release)
	if firstErr := <-firstDone; firstErr != nil {
		t.Fatalf("first RefreshSnapshot unexpected error: %v", firstErr)
	}
}
