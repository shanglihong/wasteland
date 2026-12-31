package note

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

type noteSyncDomainService struct {
	repo        NoteSyncRepository
	transformer SyncNoteTransformer
}

// NewNoteSyncDomainService 创建笔记同步领域服务实例；未传入自定义转换器时默认使用通用转换策略。
func NewNoteSyncDomainService(repo NoteSyncRepository, transformers ...SyncNoteTransformer) NoteSyncDomainService {
	var transformer SyncNoteTransformer
	for _, t := range transformers {
		if t != nil {
			transformer = t
			break
		}
	}
	if transformer == nil {
		transformer = NewDefaultSyncNoteTransformer()
	}
	return &noteSyncDomainService{
		repo:        repo,
		transformer: transformer,
	}
}

// LatestSyncedNoteTime 返回指定书籍在某外部来源下已同步笔记（含软删墓碑）的最新创建时间。
func (s *noteSyncDomainService) LatestSyncedNoteTime(
	ctx context.Context,
	userID string,
	bookID string,
	source NoteSource,
) (time.Time, error) {
	if s == nil || s.repo == nil {
		return time.Time{}, ErrInvalidSyncNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	if trimmedUserID == "" || trimmedBookID == "" || source == "" || source == NoteSourceManual {
		return time.Time{}, ErrInvalidSyncNote
	}
	return s.repo.LatestSyncedNoteTime(ctx, trimmedUserID, trimmedBookID, source)
}

// SyncBookNotes 执行单书外部笔记增量同步：
// 1. 同段合并与默认类型映射；
// 2. 结合已有及已软删 source_ref_id 去重防复活；
// 3. 按一级章节 source_chapter_ref -> 章节名 -> 来源默认兜底目录自动落位，并按需在目标目录下匹配或新建二级小节（level=1）；
// 4. 事务批量写入新目录、新小节与新笔记（不覆写任何本地已编辑内容）。
func (s *noteSyncDomainService) SyncBookNotes(
	ctx context.Context,
	userID string,
	bookID string,
	fallbackURL string,
	source NoteSource,
	rawNotes []RawExternalNote,
	now time.Time,
) (NoteSyncResult, error) {
	if s == nil || s.repo == nil {
		return NoteSyncResult{}, ErrInvalidSyncNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	if trimmedUserID == "" || trimmedBookID == "" || source == "" || source == NoteSourceManual {
		return NoteSyncResult{}, ErrInvalidSyncNote
	}
	utcNow := utils.NowUTCOr(now)

	candidates := s.transformer.Transform(source, rawNotes, fallbackURL)
	if len(candidates) == 0 {
		return NoteSyncResult{SyncedAt: utcNow}, nil
	}

	existingRefs, err := s.repo.ListSourceRefIDsByBook(ctx, trimmedUserID, trimmedBookID, source)
	if err != nil {
		return NoteSyncResult{}, err
	}

	newCandidates := make([]SyncCandidate, 0, len(candidates))
	skippedCount := 0
	for _, cand := range candidates {
		if _, exists := existingRefs[cand.SourceRefID]; exists {
			skippedCount++
			continue
		}
		newCandidates = append(newCandidates, cand)
	}
	if len(newCandidates) == 0 {
		return NoteSyncResult{
			SkippedCount: skippedCount,
			SyncedAt:     utcNow,
		}, nil
	}

	existingFolders, err := s.repo.ListFoldersByBook(ctx, trimmedUserID, trimmedBookID)
	if err != nil {
		return NoteSyncResult{}, err
	}

	folderByChapterRef := make(map[string]NoteFolder, len(existingFolders))
	folderByLowerName := make(map[string]NoteFolder, len(existingFolders))
	var maxFolderOrder uint32
	for _, f := range existingFolders {
		if f.SourceChapterRef != "" {
			folderByChapterRef[f.SourceChapterRef] = f
		}
		if f.Name != "" {
			folderByLowerName[strings.ToLower(f.Name)] = f
		}
		if f.SortOrder > maxFolderOrder {
			maxFolderOrder = f.SortOrder
		}
	}

	existingHeadings, err := s.repo.ListHeadingsByBook(ctx, trimmedUserID, trimmedBookID)
	if err != nil {
		return NoteSyncResult{}, err
	}

	type folderHeadingKey struct {
		folderID string
		key      string
	}
	headingByChapterRef := make(map[folderHeadingKey]NoteHeading, len(existingHeadings))
	headingByLowerTitle := make(map[folderHeadingKey]NoteHeading, len(existingHeadings))
	maxHeadingOrderByFolder := make(map[string]uint32)
	for _, h := range existingHeadings {
		if h.Level != 1 {
			continue
		}
		if h.SourceChapterRef != "" {
			headingByChapterRef[folderHeadingKey{folderID: h.FolderID, key: h.SourceChapterRef}] = h
		}
		if h.Title != "" {
			headingByLowerTitle[folderHeadingKey{folderID: h.FolderID, key: strings.ToLower(h.Title)}] = h
		}
		if h.SortOrder > maxHeadingOrderByFolder[h.FolderID] {
			maxHeadingOrderByFolder[h.FolderID] = h.SortOrder
		}
	}

	groupNoteSeq, err := s.repo.MaxNoteSortOrderByGroup(ctx, trimmedUserID, trimmedBookID)
	if err != nil {
		return NoteSyncResult{}, err
	}
	if groupNoteSeq == nil {
		groupNoteSeq = make(map[NoteGroupKey]uint32)
	}

	foldersToCreate := make([]NoteFolder, 0)
	headingsToCreate := make([]NoteHeading, 0)
	notesToCreate := make([]Note, 0, len(newCandidates))

	for _, cand := range newCandidates {
		chapterRef := cand.ChapterRef
		folderName := cand.ChapterTitle
		isFallback := false
		if folderName == "" {
			folderName = source.DefaultFallbackFolderName()
			chapterRef = source.DefaultFallbackChapterRef()
			isFallback = true
		}

		targetFolder, matched := matchFolder(chapterRef, folderName, folderByChapterRef, folderByLowerName)
		if !matched {
			folderID, genErr := utils.GenerateSnowflakeID()
			if genErr != nil {
				return NoteSyncResult{}, fmt.Errorf("generate note folder id: %w", genErr)
			}
			uniqueName := allocateUniqueFolderName(folderName, folderByLowerName)
			var folderOrder uint32
			if !isFallback && cand.ChapterOrder > 0 {
				folderOrder = uint32(cand.ChapterOrder)
				if folderOrder > maxFolderOrder {
					maxFolderOrder = folderOrder
				}
			} else {
				maxFolderOrder++
				folderOrder = maxFolderOrder
			}
			targetFolder = NoteFolder{
				FolderID:         folderID,
				BookID:           trimmedBookID,
				UserID:           trimmedUserID,
				Name:             uniqueName,
				SourceChapterRef: chapterRef,
				SortOrder:        folderOrder,
				CreatedAt:        utcNow,
				UpdatedAt:        utcNow,
			}
			foldersToCreate = append(foldersToCreate, targetFolder)
			if targetFolder.SourceChapterRef != "" {
				folderByChapterRef[targetFolder.SourceChapterRef] = targetFolder
			}
			folderByLowerName[strings.ToLower(targetFolder.Name)] = targetFolder
		}

		// 若携带二级章节信息，则在目标目录下自动匹配或新建一级小节标题（level = 1）；否则落入章顶默认区。
		targetHeadingID := ""
		if !isFallback && cand.HeadingTitle != "" {
			var (
				targetHeading NoteHeading
				headingFound  bool
			)
			if cand.HeadingRef != "" {
				targetHeading, headingFound = headingByChapterRef[folderHeadingKey{folderID: targetFolder.FolderID, key: cand.HeadingRef}]
			}
			if !headingFound {
				targetHeading, headingFound = headingByLowerTitle[folderHeadingKey{folderID: targetFolder.FolderID, key: strings.ToLower(cand.HeadingTitle)}]
			}
			if !headingFound {
				headingID, genErr := utils.GenerateSnowflakeID()
				if genErr != nil {
					return NoteSyncResult{}, fmt.Errorf("generate note heading id: %w", genErr)
				}
				var headingOrder uint32
				if cand.HeadingOrder > 0 {
					headingOrder = uint32(cand.HeadingOrder)
					if headingOrder > maxHeadingOrderByFolder[targetFolder.FolderID] {
						maxHeadingOrderByFolder[targetFolder.FolderID] = headingOrder
					}
				} else {
					maxHeadingOrderByFolder[targetFolder.FolderID]++
					headingOrder = maxHeadingOrderByFolder[targetFolder.FolderID]
				}
				targetHeading = NoteHeading{
					HeadingID:        headingID,
					FolderID:         targetFolder.FolderID,
					BookID:           trimmedBookID,
					UserID:           trimmedUserID,
					Level:            1,
					ParentID:         "",
					Title:            cand.HeadingTitle,
					SourceChapterRef: cand.HeadingRef,
					SortOrder:        headingOrder,
					CreatedAt:        utcNow,
					UpdatedAt:        utcNow,
				}
				headingsToCreate = append(headingsToCreate, targetHeading)
				if targetHeading.SourceChapterRef != "" {
					headingByChapterRef[folderHeadingKey{folderID: targetFolder.FolderID, key: targetHeading.SourceChapterRef}] = targetHeading
				}
				headingByLowerTitle[folderHeadingKey{folderID: targetFolder.FolderID, key: strings.ToLower(targetHeading.Title)}] = targetHeading
			}
			targetHeadingID = targetHeading.HeadingID
		}

		noteID, genErr := utils.GenerateSnowflakeID()
		if genErr != nil {
			return NoteSyncResult{}, fmt.Errorf("generate note id: %w", genErr)
		}
		groupKey := NoteGroupKey{FolderID: targetFolder.FolderID, HeadingID: targetHeadingID}
		groupNoteSeq[groupKey]++
		createdAt := cand.CreatedAt
		if createdAt.IsZero() {
			createdAt = utcNow
		}

		notesToCreate = append(notesToCreate, Note{
			NoteID:      noteID,
			BookID:      trimmedBookID,
			UserID:      trimmedUserID,
			FolderID:    targetFolder.FolderID,
			HeadingID:   targetHeadingID,
			Type:        cand.Type,
			Content:     cand.Content,
			SourceQuote: cand.SourceQuote,
			Location:    cand.Location,
			Source:      source,
			SourceRefID: cand.SourceRefID,
			SourceURL:   cand.SourceURL,
			SortOrder:   groupNoteSeq[groupKey],
			CreatedAt:   createdAt,
			UpdatedAt:   utcNow,
		})
	}

	createdFolders, createdNotes, err := s.repo.BatchCreateSyncData(ctx, foldersToCreate, headingsToCreate, notesToCreate)
	if err != nil {
		return NoteSyncResult{}, err
	}
	if diff := len(notesToCreate) - createdNotes; diff > 0 {
		skippedCount += diff
	}

	return NoteSyncResult{
		CreatedCount:       createdNotes,
		SkippedCount:       skippedCount,
		FolderCreatedCount: createdFolders,
		SyncedAt:           utcNow,
	}, nil
}

func matchFolder(
	chapterRef string,
	folderName string,
	byChapterRef map[string]NoteFolder,
	byLowerName map[string]NoteFolder,
) (NoteFolder, bool) {
	if chapterRef != "" {
		if f, ok := byChapterRef[chapterRef]; ok {
			return f, true
		}
	}
	if folderName != "" {
		if f, ok := byLowerName[strings.ToLower(folderName)]; ok {
			return f, true
		}
	}
	return NoteFolder{}, false
}

func allocateUniqueFolderName(base string, usedLower map[string]NoteFolder) string {
	trimmed := truncateRunes(strings.TrimSpace(base), MaxFolderNameRunes)
	if trimmed == "" {
		trimmed = DefaultWeReadFolderName
	}
	if _, exists := usedLower[strings.ToLower(trimmed)]; !exists {
		return trimmed
	}
	for i := 2; i < 1000; i++ {
		suffix := fmt.Sprintf(" (%d)", i)
		maxBase := MaxFolderNameRunes - utf8.RuneCountInString(suffix)
		candidate := truncateRunes(trimmed, maxBase) + suffix
		if _, exists := usedLower[strings.ToLower(candidate)]; !exists {
			return candidate
		}
	}
	return trimmed
}
