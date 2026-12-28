package book

import (
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultProgressAuthor = "佚名"
	maxProgressUserIDLen  = 64
)

// RawShelfBook 表示从微信读书书架同步接口（/shelf/sync）清洗后的原始电子书条目。
type RawShelfBook struct {
	BookID         string
	Title          string
	Author         string
	Cover          string
	Genre          string
	ReadUpdateTime time.Time
	FinishReading  bool
	Secret         bool
	URL            string
}

// Normalize 规整书架条目的文本空白与 UTC 时间，不改变语义状态。
func (b RawShelfBook) Normalize() RawShelfBook {
	return RawShelfBook{
		BookID:         strings.TrimSpace(b.BookID),
		Title:          strings.TrimSpace(b.Title),
		Author:         strings.TrimSpace(b.Author),
		Cover:          strings.TrimSpace(b.Cover),
		Genre:          strings.TrimSpace(b.Genre),
		ReadUpdateTime: utils.NormalizeUTC(b.ReadUpdateTime),
		FinishReading:  b.FinishReading,
		Secret:         b.Secret,
		URL:            strings.TrimSpace(b.URL),
	}
}

// RawShelfBooks 表示用户微信读书书架电子书列表的一等集合类型。
type RawShelfBooks []RawShelfBook

// RawBookProgress 表示从微信读书单书进度接口（/book/getprogress）解析的精确进度信息。
type RawBookProgress struct {
	BookID         string
	Progress       int
	UpdateTime     time.Time
	ReadingSeconds int
}

// IsFinished 判断微信读书单书进度是否已达到 100%。
func (p RawBookProgress) IsFinished() bool {
	return p.Progress >= 100
}

// LatestReadAt 结合书架兜底时间，返回较新的非零 UTC 阅读时间。
func (p RawBookProgress) LatestReadAt(fallback time.Time) time.Time {
	return utils.LatestTimeUTC(fallback, p.UpdateTime)
}

// ProgressItem 表示对外展示的单本当前在读书籍进度领域实体。
type ProgressItem struct {
	BookID       string
	SourceBookID string
	Title        string
	Author       string
	Progress     int
	LastReadAt   time.Time
	URL          string
}

// NewProgressItemFromShelfBook 将书架在读书籍实体投影为首页阅读进度条目。
func NewProgressItemFromShelfBook(book ShelfBook) ProgressItem {
	author := strings.TrimSpace(book.Author)
	if author == "" {
		author = defaultProgressAuthor
	}
	return ProgressItem{
		BookID:       strings.TrimSpace(book.BookID),
		SourceBookID: strings.TrimSpace(book.SourceBookID),
		Title:        strings.TrimSpace(book.Title),
		Author:       author,
		Progress:     clampProgress(book.Progress),
		LastReadAt:   NormalizeLastReadAt(book.LastReadAt),
		URL:          strings.TrimSpace(book.URL),
	}
}
