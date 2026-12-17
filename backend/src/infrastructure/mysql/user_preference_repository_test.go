package mysql

import (
	"context"
	"testing"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

func TestUserRepositoryPreferencesLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)

	state := newFakeMySQLState()
	client := openFakeClient(t, state)
	repo, err := NewUserRepository(client)
	if err != nil {
		t.Fatalf("NewUserRepository() error: %v", err)
	}

	identity, _ := domainuser.NewIdentity("600001", commonauth.ProviderFeishu, "ou_pref_1", "", "", now, now)
	u, _ := domainuser.NewUser("600001", "偏好测试用户", "", "", domainuser.StatusActive, []domainuser.Identity{identity}, now, now)
	if err := repo.Create(context.Background(), u); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	// 初始查询：未自定义时两项均为 nil
	loaded, err := repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() error: %v", err)
	}
	if loaded.Preferences.QuickLinks != nil || loaded.Preferences.SearchEngines != nil {
		t.Fatalf("expected nil preferences initially, got %+v", loaded.Preferences)
	}

	// 写入快捷入口，不影响 search_engines_json（保持 nil）
	links := []domainuser.QuickLink{
		{ID: "github", Name: "GitHub", URL: "https://github.com"},
		{ID: "bilibili", Name: "Bilibili", URL: "https://www.bilibili.com"},
	}
	if err := repo.SaveQuickLinks(context.Background(), "600001", links, now); err != nil {
		t.Fatalf("SaveQuickLinks() error: %v", err)
	}

	loaded, err = repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() after SaveQuickLinks error: %v", err)
	}
	if loaded.Preferences.QuickLinks == nil || len(*loaded.Preferences.QuickLinks) != 2 ||
		(*loaded.Preferences.QuickLinks)[0].ID != "github" || loaded.Preferences.SearchEngines != nil {
		t.Fatalf("unexpected preferences after SaveQuickLinks: %+v", loaded.Preferences)
	}

	// 写入搜索引擎，不覆盖已保存的 quick_links_json
	engines := []domainuser.SearchEngine{
		{ID: "google", Name: "Google", SearchUrlTemplate: "https://www.google.com/search?q={query}", Placeholder: "在 Google 上搜索..."},
	}
	if err := repo.SaveSearchEngines(context.Background(), "600001", engines, later); err != nil {
		t.Fatalf("SaveSearchEngines() error: %v", err)
	}

	loaded, err = repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() after SaveSearchEngines error: %v", err)
	}
	if loaded.Preferences.QuickLinks == nil || len(*loaded.Preferences.QuickLinks) != 2 ||
		loaded.Preferences.SearchEngines == nil || len(*loaded.Preferences.SearchEngines) != 1 ||
		(*loaded.Preferences.SearchEngines)[0].ID != "google" {
		t.Fatalf("unexpected preferences after SaveSearchEngines: %+v", loaded.Preferences)
	}
	if stored := state.preferences["600001"]; !stored.CreatedAt.Equal(now) || !stored.UpdatedAt.Equal(later) {
		t.Fatalf("expected CreatedAt preserved (%v) and UpdatedAt updated (%v), got %+v", now, later, stored)
	}

	// 显式清空快捷入口（[]），与 nil 区分
	if err := repo.SaveQuickLinks(context.Background(), "600001", []domainuser.QuickLink{}, later); err != nil {
		t.Fatalf("SaveQuickLinks(empty) error: %v", err)
	}
	loaded, err = repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() after empty quick links error: %v", err)
	}
	if loaded.Preferences.QuickLinks == nil || len(*loaded.Preferences.QuickLinks) != 0 {
		t.Fatalf("expected non-nil empty quick links slice, got %+v", loaded.Preferences.QuickLinks)
	}

	// 幂等重置快捷入口 -> 变为 nil，不影响搜索引擎
	if err := repo.ResetQuickLinks(context.Background(), "600001", later); err != nil {
		t.Fatalf("ResetQuickLinks() error: %v", err)
	}
	loaded, err = repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() after ResetQuickLinks error: %v", err)
	}
	if loaded.Preferences.QuickLinks != nil || loaded.Preferences.SearchEngines == nil || len(*loaded.Preferences.SearchEngines) != 1 {
		t.Fatalf("unexpected preferences after ResetQuickLinks: %+v", loaded.Preferences)
	}

	// 幂等重置搜索引擎 -> 变为 nil
	if err := repo.ResetSearchEngines(context.Background(), "600001", later); err != nil {
		t.Fatalf("ResetSearchEngines() error: %v", err)
	}
	loaded, err = repo.FindByUserID(context.Background(), "600001")
	if err != nil {
		t.Fatalf("FindByUserID() after ResetSearchEngines error: %v", err)
	}
	if loaded.Preferences.QuickLinks != nil || loaded.Preferences.SearchEngines != nil {
		t.Fatalf("expected both preferences nil after reset, got %+v", loaded.Preferences)
	}

	// 对不存在记录的用户执行 Reset 保持幂等
	if err := repo.ResetQuickLinks(context.Background(), "nonexistent", later); err != nil {
		t.Fatalf("ResetQuickLinks(nonexistent) should be idempotent, got: %v", err)
	}
	if err := repo.ResetSearchEngines(context.Background(), "nonexistent", later); err != nil {
		t.Fatalf("ResetSearchEngines(nonexistent) should be idempotent, got: %v", err)
	}
}

func TestToDomainPreferencesCorruptedJSON(t *testing.T) {
	bad := "{invalid"
	if _, err := toDomainPreferences(&userPreferenceDO{ID: 1, QuickLinksJSON: &bad}); err == nil {
		t.Fatal("expected error for corrupted quick_links_json")
	}
	if _, err := toDomainPreferences(&userPreferenceDO{ID: 2, SearchEnginesJSON: &bad}); err == nil {
		t.Fatal("expected error for corrupted search_engines_json")
	}
	invalidScheme := `[{"id":"x","name":"XSS","url":"javascript:alert(1)"}]`
	if _, err := toDomainPreferences(&userPreferenceDO{ID: 3, QuickLinksJSON: &invalidScheme}); err == nil {
		t.Fatal("expected error for invalid scheme in stored quick_links_json")
	}
	jsonNull := "null"
	if _, err := toDomainPreferences(&userPreferenceDO{ID: 4, QuickLinksJSON: &jsonNull}); err == nil {
		t.Fatal("expected error for json literal null in stored quick_links_json")
	}
	if _, err := toDomainPreferences(&userPreferenceDO{ID: 5, SearchEnginesJSON: &jsonNull}); err == nil {
		t.Fatal("expected error for json literal null in stored search_engines_json")
	}
}
