package note

import (
	"context"
	"maps"
	"strings"
	"testing"
	"time"
)

type stubNoteSyncRepo struct {
	folders         []NoteFolder
	headings        []NoteHeading
	existingRefs    map[string]struct{}
	maxSortOrders   map[NoteGroupKey]uint32
	createdFolders  []NoteFolder
	createdHeadings []NoteHeading
	createdNotes    []Note
}

func (r *stubNoteSyncRepo) ListFoldersByBook(_ context.Context, _, _ string) ([]NoteFolder, error) {
	return append([]NoteFolder(nil), r.folders...), nil
}

func (r *stubNoteSyncRepo) ListHeadingsByBook(_ context.Context, _, _ string) ([]NoteHeading, error) {
	return append([]NoteHeading(nil), r.headings...), nil
}

func (r *stubNoteSyncRepo) ListSourceRefIDsByBook(_ context.Context, _, _ string, _ NoteSource) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(r.existingRefs))
	for k := range r.existingRefs {
		out[k] = struct{}{}
	}
	return out, nil
}

func (r *stubNoteSyncRepo) MaxNoteSortOrderByGroup(_ context.Context, _, _ string) (map[NoteGroupKey]uint32, error) {
	out := make(map[NoteGroupKey]uint32, len(r.maxSortOrders))
	maps.Copy(out, r.maxSortOrders)
	return out, nil
}

func (r *stubNoteSyncRepo) LatestSyncedNoteTime(_ context.Context, _, _ string, _ NoteSource) (time.Time, error) {
	return time.Time{}, nil
}

func (r *stubNoteSyncRepo) BatchCreateSyncData(_ context.Context, folders []NoteFolder, headings []NoteHeading, notes []Note) (int, int, error) {
	r.createdFolders = append(r.createdFolders, folders...)
	r.createdHeadings = append(r.createdHeadings, headings...)
	r.createdNotes = append(r.createdNotes, notes...)
	r.folders = append(r.folders, folders...)
	r.headings = append(r.headings, headings...)
	if r.existingRefs == nil {
		r.existingRefs = make(map[string]struct{})
	}
	for _, n := range notes {
		r.existingRefs[n.SourceRefID] = struct{}{}
	}
	return len(folders), len(notes), nil
}

func TestNoteSyncDomainService_MergeDedupAndFolderPlacement(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	repo := &stubNoteSyncRepo{
		folders: []NoteFolder{
			{
				FolderID:         "f_renamed",
				BookID:           "bk_1",
				UserID:           "u_1",
				Name:             "用户重命名的第一章",
				SourceChapterRef: "weread:10",
				SortOrder:        1,
			},
		},
		existingRefs: map[string]struct{}{
			"bookmark:deleted_tombstone": {},
			"bookmark:old_quote":         {},
		},
		maxSortOrders: map[NoteGroupKey]uint32{
			{FolderID: "f_renamed", HeadingID: ""}: 5,
		},
	}

	svc := NewNoteSyncDomainService(repo)
	rawNotes := []RawExternalNote{
		// 同段划线 + 想法：应合并为 1 条 insight，跳过对应纯划线
		{
			SourceRefID:  "bookmark:bm_merged",
			ChapterRef:   "weread:10",
			ChapterTitle: "第一章 地方政府",
			ChapterOrder: 1,
			RangeKey:     "100-150",
			Kind:         ExternalNoteKindHighlight,
			QuoteText:    "事权与财权不匹配是地方财政压力的根源。",
			CreatedAt:    now.Add(-2 * time.Hour),
		},
		{
			SourceRefID:  "review:rv_merged",
			ChapterRef:   "weread:10",
			ChapterTitle: "第一章 地方政府",
			ChapterOrder: 1,
			RangeKey:     "100-150",
			Kind:         ExternalNoteKindThought,
			QuoteText:    "事权与财权不匹配是地方财政压力的根源。",
			ThoughtText:  "这就是 1994 年分税制改革后土地财政兴起的直接背景。",
			CreatedAt:    now.Add(-time.Hour),
		},
		// 已软删墓碑：绝不复活
		{
			SourceRefID:  "bookmark:deleted_tombstone",
			ChapterRef:   "weread:10",
			ChapterTitle: "第一章 地方政府",
			ChapterOrder: 1,
			RangeKey:     "200-220",
			Kind:         ExternalNoteKindHighlight,
			QuoteText:    "曾经删除过的划线",
		},
		// 纯划线且历史已入库 + 用户后续补写想法：只新增洞见，不动旧划线
		{
			SourceRefID:  "bookmark:old_quote",
			ChapterRef:   "weread:20",
			ChapterTitle: "第二章 土地财政",
			ChapterOrder: 2,
			RangeKey:     "300-350",
			Kind:         ExternalNoteKindHighlight,
			QuoteText:    "工业用地低价招商，商住用地高价出让。",
		},
		{
			SourceRefID:  "review:new_thought_on_old_quote",
			ChapterRef:   "weread:20",
			ChapterTitle: "第二章 土地财政",
			ChapterOrder: 2,
			RangeKey:     "300-350",
			Kind:         ExternalNoteKindThought,
			QuoteText:    "工业用地低价招商，商住用地高价出让。",
			ThoughtText:  "两类用地定价策略完全不同，本质是用商住补贴工业。",
		},
		// 缺失章节名（即使携带孤立 chapterRef 也应统一归入默认兜底目录「微信读书摘录」）
		{
			SourceRefID: "bookmark:no_chapter",
			ChapterRef:  "weread:999",
			Kind:        ExternalNoteKindHighlight,
			QuoteText:   "无章节信息的独立划线。",
		},
	}

	res, err := svc.SyncBookNotes(context.Background(), "u_1", "bk_1", "https://weread.qq.com/web/reader/abc", NoteSourceWeReadSync, rawNotes, now)
	if err != nil {
		t.Fatalf("SyncBookNotes() error = %v", err)
	}

	// 有效候选共 4 条：rv_merged(新)、deleted_tombstone(跳过)、new_thought_on_old_quote(新)、no_chapter(新)
	if res.CreatedCount != 3 || res.SkippedCount != 1 || res.FolderCreatedCount != 2 {
		t.Fatalf("SyncBookNotes() result = %+v, want created=3 skipped=1 folders=2", res)
	}

	// 验证第一章按 source_chapter_ref 精准落位到用户重命名的目录 f_renamed，未重复建目录
	byRef := make(map[string]Note, len(repo.createdNotes))
	for _, n := range repo.createdNotes {
		byRef[n.SourceRefID] = n
	}
	mergedNote, ok := byRef["review:rv_merged"]
	if !ok {
		t.Fatal("missing merged insight note")
	}
	if mergedNote.FolderID != "f_renamed" || mergedNote.Type != NoteTypeInsight || mergedNote.SourceQuote == "" || mergedNote.SourceURL != "https://weread.qq.com/web/reader/abc" || mergedNote.SortOrder != 6 {
		t.Fatalf("unexpected merged note: %+v", mergedNote)
	}

	// 验证无章节划线落位到默认兜底目录「微信读书摘录」
	fallbackNote, ok := byRef["bookmark:no_chapter"]
	if !ok || fallbackNote.Type != NoteTypeQuote {
		t.Fatalf("unexpected fallback note: %+v", fallbackNote)
	}
	foundFallbackFolder := false
	for _, f := range repo.createdFolders {
		if f.FolderID == fallbackNote.FolderID && f.Name == DefaultWeReadFolderName && f.SourceChapterRef == DefaultWeReadChapterRef {
			foundFallbackFolder = true
		}
	}
	if !foundFallbackFolder {
		t.Fatalf("expected fallback folder %q, got %+v", DefaultWeReadFolderName, repo.createdFolders)
	}
}

func TestNoteSyncDomainService_HeadingPlacementAndCrossSubchapterMergeGuard(t *testing.T) {
	now := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	repo := &stubNoteSyncRepo{
		folders: []NoteFolder{
			{
				FolderID:         "f_ch1",
				BookID:           "bk_1",
				UserID:           "u_1",
				Name:             "第一章 地方政府",
				SourceChapterRef: "weread:10",
				SortOrder:        1,
			},
		},
		headings: []NoteHeading{
			{
				HeadingID:        "h_renamed",
				FolderID:         "f_ch1",
				BookID:           "bk_1",
				UserID:           "u_1",
				Level:            1,
				Title:            "用户重命名的第一节",
				SourceChapterRef: "weread:11",
				SortOrder:        2,
			},
		},
		maxSortOrders: map[NoteGroupKey]uint32{
			{FolderID: "f_ch1", HeadingID: "h_renamed"}: 3,
		},
	}

	svc := NewNoteSyncDomainService(repo)
	rawNotes := []RawExternalNote{
		// 位于第一节（已有重命名小节 h_renamed），range 为 10-20
		{
			SourceRefID:     "bookmark:bm_sec1",
			MergeChapterRef: "weread:11",
			ChapterRef:      "weread:10",
			ChapterTitle:    "第一章 地方政府",
			ChapterOrder:    1,
			HeadingRef:      "weread:11",
			HeadingTitle:    "第一节 央地关系",
			HeadingOrder:    2,
			RangeKey:        "10-20",
			Kind:            ExternalNoteKindHighlight,
			QuoteText:       "第一节的划线原文。",
			Location:        "第一节 央地关系",
		},
		// 位于第二节（新建二级小节），且 range 恰好也是 10-20：不应与第一节的划线误合并
		{
			SourceRefID:     "review:rv_sec2",
			MergeChapterRef: "weread:12",
			ChapterRef:      "weread:10",
			ChapterTitle:    "第一章 地方政府",
			ChapterOrder:    1,
			HeadingRef:      "weread:12",
			HeadingTitle:    "第二节 财政包干",
			HeadingOrder:    3,
			RangeKey:        "10-20",
			Kind:            ExternalNoteKindThought,
			QuoteText:       "第二节的原文。",
			ThoughtText:     "第二节的想法。",
			Location:        "第二节 财政包干",
		},
		// 位于一级章节正文（无二级小节）：落入章顶默认区 heading_id = ""
		{
			SourceRefID:     "bookmark:bm_top",
			MergeChapterRef: "weread:10",
			ChapterRef:      "weread:10",
			ChapterTitle:    "第一章 地方政府",
			ChapterOrder:    1,
			RangeKey:        "1-9",
			Kind:            ExternalNoteKindHighlight,
			QuoteText:       "章顶导语。",
			Location:        "第一章 地方政府",
		},
	}

	res, err := svc.SyncBookNotes(context.Background(), "u_1", "bk_1", "", NoteSourceWeReadSync, rawNotes, now)
	if err != nil {
		t.Fatalf("SyncBookNotes() error = %v", err)
	}
	if res.CreatedCount != 3 || res.FolderCreatedCount != 0 || len(repo.createdHeadings) != 1 {
		t.Fatalf("unexpected sync result: res=%+v createdHeadings=%+v", res, repo.createdHeadings)
	}

	newHeading := repo.createdHeadings[0]
	if newHeading.FolderID != "f_ch1" || newHeading.Level != 1 || newHeading.ParentID != "" || newHeading.Title != "第二节 财政包干" || newHeading.SourceChapterRef != "weread:12" || newHeading.SortOrder != 3 {
		t.Fatalf("unexpected created heading: %+v", newHeading)
	}

	byRef := make(map[string]Note, len(repo.createdNotes))
	for _, n := range repo.createdNotes {
		byRef[n.SourceRefID] = n
	}
	if n := byRef["bookmark:bm_sec1"]; n.FolderID != "f_ch1" || n.HeadingID != "h_renamed" || n.SortOrder != 4 {
		t.Fatalf("expected bm_sec1 in renamed heading with sortOrder=4, got %+v", n)
	}
	if n := byRef["review:rv_sec2"]; n.FolderID != "f_ch1" || n.HeadingID != newHeading.HeadingID || n.SortOrder != 1 {
		t.Fatalf("expected rv_sec2 in new heading with sortOrder=1, got %+v", n)
	}
	if n := byRef["bookmark:bm_top"]; n.FolderID != "f_ch1" || n.HeadingID != "" || n.SortOrder != 1 {
		t.Fatalf("expected bm_top in folder root with sortOrder=1, got %+v", n)
	}
}

type prefixRuleTransformer struct {
	base SyncNoteTransformer
}

func (p prefixRuleTransformer) Transform(source NoteSource, rawNotes []RawExternalNote, fallbackURL string) []SyncCandidate {
	candidates := p.base.Transform(source, rawNotes, fallbackURL)
	for i := range candidates {
		if candidates[i].Type == NoteTypeInsight && strings.HasPrefix(candidates[i].Content, "问:") {
			candidates[i].Type = NoteTypeQuestion
		}
	}
	return candidates
}

func TestNoteSyncDomainService_CustomTransformerExtension(t *testing.T) {
	now := time.Date(2026, 12, 30, 6, 0, 0, 0, time.UTC)
	repo := &stubNoteSyncRepo{}
	svc := NewNoteSyncDomainService(repo, prefixRuleTransformer{base: NewDefaultSyncNoteTransformer()})

	res, err := svc.SyncBookNotes(context.Background(), "u_1", "bk_1", "https://weread.qq.com/web/reader/abc", NoteSourceWeReadSync, []RawExternalNote{
		{
			SourceRefID:  "review:q1",
			ChapterRef:   "weread:1",
			ChapterTitle: "第一章",
			Kind:         ExternalNoteKindThought,
			ThoughtText:  "问:为什么分税制会推动土地财政？",
		},
	}, now)
	if err != nil {
		t.Fatalf("SyncBookNotes() error = %v", err)
	}
	if res.CreatedCount != 1 || len(repo.createdNotes) != 1 || repo.createdNotes[0].Type != NoteTypeQuestion {
		t.Fatalf("expected custom transformer to map type=question, got res=%+v notes=%+v", res, repo.createdNotes)
	}
}
