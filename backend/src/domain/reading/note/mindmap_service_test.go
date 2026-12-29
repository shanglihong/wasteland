package note

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeMindmapData(t *testing.T) {
	t.Parallel()

	raw := json.RawMessage(`{
		"nodeData": {
			"id": "root",
			"topic": "置身事内",
			"children": [
				{"id": "n1", "topic": "财税体制"},
				{"id": "n2", "topic": "地方政府", "children": [{"id": "n3", "topic": "土地财政"}]}
			]
		},
		"direction": 1,
		"theme": {"name": "wasteland-dark"},
		"unknownKey": "drop-me"
	}`)

	cleaned, count, err := NormalizeMindmapData(raw)
	if err != nil {
		t.Fatalf("NormalizeMindmapData() unexpected error: %v", err)
	}
	if count != 4 {
		t.Fatalf("nodeCount = %d, want 4", count)
	}
	if strings.Contains(string(cleaned), "theme") || strings.Contains(string(cleaned), "unknownKey") {
		t.Fatalf("expected non-whitelisted keys stripped, got %s", string(cleaned))
	}

	// 缺少根节点 topic
	if _, _, err := NormalizeMindmapData(json.RawMessage(`{"nodeData":{"id":"root","topic":"   "}}`)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("blank root topic err = %v, want ErrInvalidBookMindmap", err)
	}

	// 缺少子节点 id
	if _, _, err := NormalizeMindmapData(json.RawMessage(`{"nodeData":{"id":"root","topic":"书名","children":[{"topic":"无ID"}]}}`)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("missing child id err = %v, want ErrInvalidBookMindmap", err)
	}

	// 非法 direction / arrows / summaries 类型
	if _, _, err := NormalizeMindmapData(json.RawMessage(`{"nodeData":{"id":"root","topic":"书名"},"direction":9}`)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("invalid direction err = %v, want ErrInvalidBookMindmap", err)
	}
	if _, _, err := NormalizeMindmapData(json.RawMessage(`{"nodeData":{"id":"root","topic":"书名"},"arrows":{}}`)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("invalid arrows err = %v, want ErrInvalidBookMindmap", err)
	}
	if _, _, err := NormalizeMindmapData(json.RawMessage(`{"nodeData":{"id":"root","topic":"书名"},"summaries":"bad"}`)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("invalid summaries err = %v, want ErrInvalidBookMindmap", err)
	}

	// 超过体积上限
	oversized := `{"nodeData":{"id":"root","topic":"` + strings.Repeat("a", MaxMindmapDataBytes) + `"}}`
	if _, _, err := NormalizeMindmapData(json.RawMessage(oversized)); !errors.Is(err, ErrInvalidBookMindmap) {
		t.Fatalf("oversized data err = %v, want ErrInvalidBookMindmap", err)
	}
}

type stubMindmapRepo struct {
	saved *BookMindmap
}

func (r *stubMindmapRepo) GetMindmap(_ context.Context, _ string, _ string) (*BookMindmap, error) {
	return r.saved, nil
}

func (r *stubMindmapRepo) SaveMindmap(_ context.Context, userID string, bookID string, expectedVersion uint32, force bool, dataJSON json.RawMessage, nodeCount int, now time.Time) (*BookMindmap, error) {
	if !force && r.saved != nil && r.saved.Version != expectedVersion {
		return nil, ErrMindmapVersionConflict
	}
	nextVer := uint32(1)
	if r.saved != nil {
		nextVer = r.saved.Version + 1
	}
	r.saved = &BookMindmap{
		ID:        1,
		BookID:    bookID,
		UserID:    userID,
		Version:   nextVer,
		NodeCount: nodeCount,
		DataJSON:  dataJSON,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return r.saved, nil
}

func TestMindmapDomainService(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	svc := NewMindmapDomainService(&stubMindmapRepo{})
	raw := json.RawMessage(`{"nodeData":{"id":"root","topic":"置身事内"}}`)

	saved1, err := svc.SaveMindmap(context.Background(), "800001", "bk_1", 0, false, raw, now)
	if err != nil || saved1.Version != 1 || saved1.NodeCount != 1 {
		t.Fatalf("SaveMindmap(create) = (%+v, %v)", saved1, err)
	}

	if _, err := svc.SaveMindmap(context.Background(), "800001", "bk_1", 0, false, raw, now); !errors.Is(err, ErrMindmapVersionConflict) {
		t.Fatalf("SaveMindmap(stale version) err = %v, want ErrMindmapVersionConflict", err)
	}

	saved2, err := svc.SaveMindmap(context.Background(), "800001", "bk_1", 0, true, raw, now)
	if err != nil || saved2.Version != 2 {
		t.Fatalf("SaveMindmap(force) = (%+v, %v)", saved2, err)
	}
}
