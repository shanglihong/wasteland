package reading

import (
	"slices"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// RankCategoryID 表示阅读榜单的分类枚举。
type RankCategoryID string

const (
	// RankCategoryRising 飙升榜。
	RankCategoryRising RankCategoryID = "rising"
	// RankCategoryHotSearch 热搜榜。
	RankCategoryHotSearch RankCategoryID = "hot-search"
	// RankCategoryNewBooks 新书榜。
	RankCategoryNewBooks RankCategoryID = "new-books"
)

// RankSignalType 表示阅读榜单条目的变化信号类型。
type RankSignalType string

const (
	// RankSignalRising 排名明显上升（附上升位数）。
	RankSignalRising RankSignalType = "rising"
	// RankSignalNew 相对上一版基准快照新进入榜单。
	RankSignalNew RankSignalType = "new"
	// RankSignalHot 跨多榜命中或常驻本榜前列。
	RankSignalHot RankSignalType = "hot"
)

// RankCategory 定义有序展示的阅读榜单分类元数据。
type RankCategory struct {
	ID    RankCategoryID
	Label string
}

// DefaultRankCategories 返回系统固定支持的有序阅读榜单分类定义。
func DefaultRankCategories() []RankCategory {
	return []RankCategory{
		{ID: RankCategoryRising, Label: "飙升"},
		{ID: RankCategoryHotSearch, Label: "热搜"},
		{ID: RankCategoryNewBooks, Label: "新书"},
	}
}

// IsValid 校验阅读榜单分类标识是否在允许集合内。
func (c RankCategoryID) IsValid() bool {
	return c == RankCategoryRising || c == RankCategoryHotSearch || c == RankCategoryNewBooks
}

// IsValid 校验变化信号类型是否在允许集合内。
func (s RankSignalType) IsValid() bool {
	return s == RankSignalRising || s == RankSignalNew || s == RankSignalHot
}

// RankSignal 描述榜单条目的变化信号标签。
type RankSignal struct {
	Type  RankSignalType
	Label string
}

// RawRankBook 表示单个外部阅读榜单抓取并清洗后的原始标准化书籍条目。
type RawRankBook struct {
	CategoryID  RankCategoryID
	BookID      string
	Title       string
	Author      string
	Cover       string
	Genre       string
	RatingLabel string
	Summary     string
	URL         string
}

// IsValid 校验单条原始书籍条目是否具备入榜的最小合法字段集合（原始作者允许为空，由领域服务兜底）。
func (r RawRankBook) IsValid() bool {
	if !r.CategoryID.IsValid() ||
		strings.TrimSpace(r.BookID) == "" ||
		strings.TrimSpace(r.Title) == "" ||
		utils.SanitizeHTTPURL(r.URL, false) == "" {
		return false
	}
	return strings.TrimSpace(r.Cover) == "" || utils.SanitizeHTTPURL(r.Cover, false) != ""
}

// RankBatch 表示单个子榜一次拉取的有序书籍条目批次。
type RankBatch struct {
	CategoryID RankCategoryID
	Books      []RawRankBook
}

// RankItem 表示对外展示的阅读榜单条目领域实体。
type RankItem struct {
	ID          string
	BookID      string
	CategoryID  RankCategoryID
	Rank        int
	Title       string
	Author      string
	Cover       string
	Genre       string
	RatingLabel string
	Summary     string
	Signal      *RankSignal
	URL         string
}

// RankSnapshot 表示某一时刻完整的阅读榜单快照。
// RankIndex 仅用于内部持久化及与下一轮对比计算准确上升位数，不对外 API 暴露。
type RankSnapshot struct {
	UpdatedAt  time.Time
	Categories []RankCategory
	Items      []RankItem
	RankIndex  map[RankCategoryID]map[string]int
}

// Validate 校验阅读榜单快照核心结构合法性。
func (s *RankSnapshot) Validate() error {
	if s == nil || s.UpdatedAt.IsZero() || len(s.Categories) == 0 {
		return ErrInvalidRankSnapshot
	}
	for _, cat := range s.Categories {
		if !cat.ID.IsValid() || strings.TrimSpace(cat.Label) == "" {
			return ErrInvalidRankSnapshot
		}
	}
	for _, item := range s.Items {
		if strings.TrimSpace(item.ID) == "" ||
			strings.TrimSpace(item.BookID) == "" ||
			!item.CategoryID.IsValid() ||
			item.Rank <= 0 ||
			strings.TrimSpace(item.Title) == "" ||
			strings.TrimSpace(item.Author) == "" ||
			utils.SanitizeHTTPURL(item.URL, false) == "" ||
			(strings.TrimSpace(item.Cover) != "" && utils.SanitizeHTTPURL(item.Cover, false) == "") ||
			(item.Signal != nil && (!item.Signal.Type.IsValid() || strings.TrimSpace(item.Signal.Label) == "")) {
			return ErrInvalidRankSnapshot
		}
	}
	for catID, index := range s.RankIndex {
		if !catID.IsValid() {
			return ErrInvalidRankSnapshot
		}
		for bookID, rank := range index {
			if strings.TrimSpace(bookID) == "" || rank <= 0 {
				return ErrInvalidRankSnapshot
			}
		}
	}
	return nil
}

// HasSameDisplayOrder 判断两份快照各分类展示条目的 BookID 序列是否完全一致。
func (s *RankSnapshot) HasSameDisplayOrder(other *RankSnapshot) bool {
	if s == nil || other == nil || len(s.Items) != len(other.Items) {
		return false
	}
	leftByCat := groupDisplayBookIDs(s.Items)
	rightByCat := groupDisplayBookIDs(other.Items)
	if len(leftByCat) != len(rightByCat) {
		return false
	}
	for catID, leftIDs := range leftByCat {
		if !slices.Equal(leftIDs, rightByCat[catID]) {
			return false
		}
	}
	return true
}

func groupDisplayBookIDs(items []RankItem) map[RankCategoryID][]string {
	grouped := make(map[RankCategoryID][]string, 3)
	for _, item := range items {
		grouped[item.CategoryID] = append(grouped[item.CategoryID], item.BookID)
	}
	return grouped
}
