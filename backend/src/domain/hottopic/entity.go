package hottopic

import (
	"errors"
	"strings"
	"time"
)

// CategoryID 表示热点榜单的领域分类枚举。
type CategoryID string

const (
	// CategoryNews 新闻分类。
	CategoryNews CategoryID = "news"
	// CategoryTech 科技分类。
	CategoryTech CategoryID = "tech"
	// CategoryDev 开发分类。
	CategoryDev CategoryID = "dev"
)

// SignalType 表示榜单条目的变化信号类型。
type SignalType string

const (
	// SignalHot 沸：跨多源命中或稳居前列的热点。
	SignalHot SignalType = "hot"
	// SignalRising 飙升：连续在榜且排名明显上升。
	SignalRising SignalType = "rising"
	// SignalNew 新：相较上一批快照新进入榜单。
	SignalNew SignalType = "new"
)

var (
	// ErrSnapshotNotFound 表示当前尚未生成或缓存已过期而无可用快照。
	ErrSnapshotNotFound = errors.New("hot topic snapshot not found")
	// ErrInvalidSnapshot 表示快照数据不合法或已损坏。
	ErrInvalidSnapshot = errors.New("invalid hot topic snapshot")
	// ErrEmptySnapshot 表示本轮聚合未产出有效热点条目。
	ErrEmptySnapshot = errors.New("built hot topic snapshot has no valid items")
)

// Category 定义有序展示的分类元数据。
type Category struct {
	ID    CategoryID
	Label string
}

// DefaultCategories 返回系统固定支持的有序分类定义。
func DefaultCategories() []Category {
	return []Category{
		{ID: CategoryNews, Label: "新闻"},
		{ID: CategoryTech, Label: "科技"},
		{ID: CategoryDev, Label: "开发"},
	}
}

// IsValid 校验分类标识是否在允许集合内。
func (c CategoryID) IsValid() bool {
	return c == CategoryNews || c == CategoryTech || c == CategoryDev
}

// IsValid 校验变化信号类型是否在允许集合内。
func (s SignalType) IsValid() bool {
	return s == SignalHot || s == SignalRising || s == SignalNew
}

// Signal 描述榜单条目的变化信号标签。
type Signal struct {
	Type  SignalType
	Label string
}

// RawTopic 表示单个外部信源抓取并清洗后的原始标准化条目。
type RawTopic struct {
	SourceKey   string
	SourceName  string
	CategoryID  CategoryID
	ExternalID  string
	Title       string
	URL         string
	Summary     string
	HeatLabel   string
	PublishedAt *time.Time
}

// SourceBatch 表示单个信源一次拉取的有序条目批次。
type SourceBatch struct {
	SourceKey  string
	CategoryID CategoryID
	Topics     []RawTopic
}

// TopicItem 表示聚合排序与信号计算后的榜单条目领域实体。
type TopicItem struct {
	ID          string
	CategoryID  CategoryID
	Rank        int
	Title       string
	Source      string
	HeatLabel   string
	PublishedAt *time.Time
	Summary     string
	Signal      *Signal
	URL         string
}

// Snapshot 表示某一时刻完整的热点榜单快照。
type Snapshot struct {
	UpdatedAt  time.Time
	Categories []Category
	Items      []TopicItem
}

// Validate 校验快照核心结构合法性。
func (s *Snapshot) Validate() error {
	if s == nil {
		return ErrInvalidSnapshot
	}
	if s.UpdatedAt.IsZero() {
		return ErrInvalidSnapshot
	}
	if len(s.Categories) == 0 {
		return ErrInvalidSnapshot
	}
	for _, cat := range s.Categories {
		if !cat.ID.IsValid() || strings.TrimSpace(cat.Label) == "" {
			return ErrInvalidSnapshot
		}
	}
	for _, item := range s.Items {
		trimmedURL := strings.TrimSpace(item.URL)
		if strings.TrimSpace(item.ID) == "" ||
			!item.CategoryID.IsValid() ||
			item.Rank <= 0 ||
			strings.TrimSpace(item.Title) == "" ||
			strings.TrimSpace(item.Source) == "" ||
			!(strings.HasPrefix(trimmedURL, "http://") || strings.HasPrefix(trimmedURL, "https://")) {
			return ErrInvalidSnapshot
		}
		if item.Signal != nil && (!item.Signal.Type.IsValid() || strings.TrimSpace(item.Signal.Label) == "") {
			return ErrInvalidSnapshot
		}
	}
	return nil
}

// IsValid 校验单条原始抓取条目是否具备入榜的最小字段集合。
func (r RawTopic) IsValid() bool {
	if strings.TrimSpace(r.SourceKey) == "" ||
		strings.TrimSpace(r.SourceName) == "" ||
		!r.CategoryID.IsValid() ||
		strings.TrimSpace(r.ExternalID) == "" ||
		strings.TrimSpace(r.Title) == "" {
		return false
	}
	trimmedURL := strings.TrimSpace(r.URL)
	return strings.HasPrefix(trimmedURL, "http://") || strings.HasPrefix(trimmedURL, "https://")
}
