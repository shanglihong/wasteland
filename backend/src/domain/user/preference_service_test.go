package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNormalizeQuickLinks(t *testing.T) {
	// 允许显式空切片表示清空
	empty, err := NormalizeQuickLinks([]QuickLink{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("NormalizeQuickLinks(empty) = (%v, %v), want non-nil empty slice", empty, err)
	}

	// 拒绝 nil
	if _, err := NormalizeQuickLinks(nil); !errors.Is(err, ErrInvalidQuickLinks) {
		t.Fatalf("NormalizeQuickLinks(nil) err = %v, want ErrInvalidQuickLinks", err)
	}

	// 正常清洗与保留顺序
	valid, err := NormalizeQuickLinks([]QuickLink{
		{ID: " bilibili ", Name: " Bilibili ", URL: " https://www.bilibili.com "},
		{ID: "ql-a1_b2", Name: "GitHub", URL: "https://github.com"},
	})
	if err != nil {
		t.Fatalf("NormalizeQuickLinks(valid) unexpected error: %v", err)
	}
	if len(valid) != 2 || valid[0].ID != "bilibili" || valid[0].Name != "Bilibili" || valid[0].URL != "https://www.bilibili.com" {
		t.Fatalf("unexpected normalized quick links: %+v", valid)
	}

	// 超过 12 项上限
	tooMany := make([]QuickLink, MaxQuickLinks+1)
	for i := range tooMany {
		tooMany[i] = QuickLink{
			ID:   fmt.Sprintf("ql-%d", i),
			Name: fmt.Sprintf("Site %d", i),
			URL:  "https://example.com",
		}
	}
	if _, err := NormalizeQuickLinks(tooMany); !errors.Is(err, ErrInvalidQuickLinks) {
		t.Fatalf("NormalizeQuickLinks(tooMany) err = %v, want ErrInvalidQuickLinks", err)
	}

	// 各类非法项
	badCases := []struct {
		name  string
		items []QuickLink
	}{
		{"duplicate id", []QuickLink{
			{ID: "dup", Name: "A", URL: "https://a.com"},
			{ID: "dup", Name: "B", URL: "https://b.com"},
		}},
		{"invalid id charset", []QuickLink{{ID: "bad id!", Name: "A", URL: "https://a.com"}}},
		{"empty name", []QuickLink{{ID: "a", Name: "   ", URL: "https://a.com"}}},
		{"name too long", []QuickLink{{ID: "a", Name: strings.Repeat("字", 33), URL: "https://a.com"}}},
		{"control char in name", []QuickLink{{ID: "a", Name: "A\nB", URL: "https://a.com"}}},
		{"javascript scheme", []QuickLink{{ID: "a", Name: "XSS", URL: "javascript:alert(1)"}}},
		{"whitespace in url", []QuickLink{{ID: "a", Name: "Space", URL: "https://example.com/a b"}}},
		{"missing host", []QuickLink{{ID: "a", Name: "NoHost", URL: "https:///path"}}},
		{"url too long", []QuickLink{{ID: "a", Name: "Long", URL: "https://example.com/" + strings.Repeat("a", 500)}}},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NormalizeQuickLinks(tc.items); !errors.Is(err, ErrInvalidQuickLinks) {
				t.Fatalf("%s: got err=%v, want ErrInvalidQuickLinks", tc.name, err)
			}
		})
	}
}

func TestNormalizeSearchEngines(t *testing.T) {
	// 拒绝空切片（至少保留 1 项）
	if _, err := NormalizeSearchEngines([]SearchEngine{}); !errors.Is(err, ErrInvalidSearchEngines) {
		t.Fatalf("NormalizeSearchEngines(empty) err = %v, want ErrInvalidSearchEngines", err)
	}

	// 正常清洗
	valid, err := NormalizeSearchEngines([]SearchEngine{
		{
			ID:                " google ",
			Name:              " Google ",
			SearchURLTemplate: " https://www.google.com/search?q={query} ",
			Placeholder:       " 在 Google 上搜索... ",
		},
		{
			ID:                "se-mdn_1",
			Name:              "MDN",
			SearchURLTemplate: "https://developer.mozilla.org/zh-CN/search?q={query}",
			Placeholder:       "",
		},
	})
	if err != nil {
		t.Fatalf("NormalizeSearchEngines(valid) unexpected error: %v", err)
	}
	if len(valid) != 2 || valid[0].ID != "google" || valid[0].Placeholder != "在 Google 上搜索..." || valid[1].Placeholder != "" {
		t.Fatalf("unexpected normalized search engines: %+v", valid)
	}

	// 超过 8 项上限
	tooMany := make([]SearchEngine, MaxSearchEngines+1)
	for i := range tooMany {
		tooMany[i] = SearchEngine{
			ID:                fmt.Sprintf("se-%d", i),
			Name:              fmt.Sprintf("Engine %d", i),
			SearchURLTemplate: "https://example.com/s?q={query}",
		}
	}
	if _, err := NormalizeSearchEngines(tooMany); !errors.Is(err, ErrInvalidSearchEngines) {
		t.Fatalf("NormalizeSearchEngines(tooMany) err = %v, want ErrInvalidSearchEngines", err)
	}

	badCases := []struct {
		name  string
		items []SearchEngine
	}{
		{"duplicate id", []SearchEngine{
			{ID: "dup", Name: "A", SearchURLTemplate: "https://a.com/?q={query}"},
			{ID: "dup", Name: "B", SearchURLTemplate: "https://b.com/?q={query}"},
		}},
		{"missing placeholder token", []SearchEngine{
			{ID: "a", Name: "A", SearchURLTemplate: "https://a.com/search"},
		}},
		{"javascript template", []SearchEngine{
			{ID: "a", Name: "XSS", SearchURLTemplate: "javascript:alert('{query}')"},
		}},
		{"placeholder too long", []SearchEngine{
			{ID: "a", Name: "A", SearchURLTemplate: "https://a.com/?q={query}", Placeholder: strings.Repeat("x", 81)},
		}},
		{"control char in placeholder", []SearchEngine{
			{ID: "a", Name: "A", SearchURLTemplate: "https://a.com/?q={query}", Placeholder: "bad\ttext"},
		}},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NormalizeSearchEngines(tc.items); !errors.Is(err, ErrInvalidSearchEngines) {
				t.Fatalf("%s: got err=%v, want ErrInvalidSearchEngines", tc.name, err)
			}
		})
	}
}

func TestDomainServicePreferences(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)

	var savedLinks []QuickLink
	var savedEngines []SearchEngine
	var resetLinksCalled, resetEnginesCalled bool

	repo := &stubRepository{
		saveQuickLinksFn: func(_ context.Context, userID string, items []QuickLink, ts time.Time) error {
			if userID != "100001" || !ts.Equal(now) {
				t.Fatalf("unexpected SaveQuickLinks args: userID=%q ts=%v", userID, ts)
			}
			savedLinks = items
			return nil
		},
		resetQuickLinksFn: func(_ context.Context, userID string, ts time.Time) error {
			if userID != "100001" || !ts.Equal(now) {
				t.Fatalf("unexpected ResetQuickLinks args: userID=%q ts=%v", userID, ts)
			}
			resetLinksCalled = true
			return nil
		},
		saveSearchEnginesFn: func(_ context.Context, userID string, items []SearchEngine, ts time.Time) error {
			if userID != "100001" || !ts.Equal(now) {
				t.Fatalf("unexpected SaveSearchEngines args: userID=%q ts=%v", userID, ts)
			}
			savedEngines = items
			return nil
		},
		resetSearchEnginesFn: func(_ context.Context, userID string, ts time.Time) error {
			if userID != "100001" || !ts.Equal(now) {
				t.Fatalf("unexpected ResetSearchEngines args: userID=%q ts=%v", userID, ts)
			}
			resetEnginesCalled = true
			return nil
		},
	}

	svc := NewDomainService(repo, "")

	gotLinks, err := svc.SaveQuickLinks(context.Background(), " 100001 ", []QuickLink{
		{ID: "github", Name: "GitHub", URL: "https://github.com"},
	}, now)
	if err != nil || len(gotLinks) != 1 || len(savedLinks) != 1 {
		t.Fatalf("SaveQuickLinks() = (%+v, %v)", gotLinks, err)
	}

	if err := svc.ResetQuickLinks(context.Background(), "100001", now); err != nil || !resetLinksCalled {
		t.Fatalf("ResetQuickLinks() err=%v called=%v", err, resetLinksCalled)
	}

	gotEngines, err := svc.SaveSearchEngines(context.Background(), "100001", []SearchEngine{
		{ID: "google", Name: "Google", SearchURLTemplate: "https://www.google.com/search?q={query}"},
	}, now)
	if err != nil || len(gotEngines) != 1 || len(savedEngines) != 1 {
		t.Fatalf("SaveSearchEngines() = (%+v, %v)", gotEngines, err)
	}

	if err := svc.ResetSearchEngines(context.Background(), "100001", now); err != nil || !resetEnginesCalled {
		t.Fatalf("ResetSearchEngines() err=%v called=%v", err, resetEnginesCalled)
	}

	if _, err := svc.SaveQuickLinks(context.Background(), "", []QuickLink{}, now); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("SaveQuickLinks(empty userID) err = %v, want ErrInvalidUser", err)
	}
	if _, err := svc.SaveSearchEngines(context.Background(), "100001", nil, now); !errors.Is(err, ErrInvalidSearchEngines) {
		t.Fatalf("SaveSearchEngines(nil) err = %v, want ErrInvalidSearchEngines", err)
	}
}
