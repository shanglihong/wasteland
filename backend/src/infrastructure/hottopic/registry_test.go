package hottopic

import (
	"context"
	"os"
	"testing"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

func TestNewDefaultFetchers(t *testing.T) {
	fetchers := NewDefaultFetchers(nil)
	if len(fetchers) != 9 {
		t.Fatalf("expected 9 default fetchers, got %d", len(fetchers))
	}
	seen := make(map[string]struct{}, len(fetchers))
	for _, f := range fetchers {
		if f == nil || f.SourceKey() == "" || f.SourceName() == "" || !f.CategoryID().IsValid() {
			t.Fatalf("invalid fetcher metadata: %#v", f)
		}
		if _, dup := seen[f.SourceKey()]; dup {
			t.Fatalf("duplicate source key: %s", f.SourceKey())
		}
		seen[f.SourceKey()] = struct{}{}
	}
}

// TestLiveFetchAndAggregate 仅在显式设置 HOT_TOPIC_LIVE_TEST=1 时执行，用于手工联调验证全部线上稳源。
func TestLiveFetchAndAggregate(t *testing.T) {
	if os.Getenv("HOT_TOPIC_LIVE_TEST") != "1" {
		t.Skip("set HOT_TOPIC_LIVE_TEST=1 to run live source verification")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	fetchers := NewDefaultFetchers(NewHTTPClient(10 * time.Second))
	batches := make([]domainhottopic.SourceBatch, 0, len(fetchers))
	for _, f := range fetchers {
		topics, err := f.Fetch(ctx)
		if err != nil {
			t.Errorf("source %s (%s) failed: %v", f.SourceKey(), f.SourceName(), err)
			continue
		}
		firstTitle := ""
		if len(topics) > 0 {
			firstTitle = topics[0].Title
		}
		t.Logf("source=%s (%s) fetched=%d first=%q", f.SourceKey(), f.SourceName(), len(topics), firstTitle)
		if len(topics) == 0 {
			t.Errorf("source %s returned 0 topics", f.SourceKey())
		}
		batches = append(batches, domainhottopic.SourceBatch{
			SourceKey:  f.SourceKey(),
			CategoryID: f.CategoryID(),
			Topics:     topics,
		})
	}

	snap := domainhottopic.NewDomainService(nil).BuildSnapshot(time.Now().UTC(), batches, nil, 8)
	if err := snap.Validate(); err != nil {
		t.Fatalf("aggregated snapshot invalid: %v", err)
	}
	for _, item := range snap.Items {
		sig := ""
		if item.Signal != nil {
			sig = "[" + item.Signal.Label + "]"
		}
		t.Logf("[%s #%02d] %s (%s | %s) %s", item.CategoryID, item.Rank, item.Title, item.Source, item.HeatLabel, sig)
	}
}
