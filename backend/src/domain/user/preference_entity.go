package user

import (
	"strings"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// MaxQuickLinks 定义单用户允许配置的快捷入口数量上限。
	MaxQuickLinks = 12
	// MinSearchEngines 定义单用户必须保留的搜索引擎数量下限。
	MinSearchEngines = 1
	// MaxSearchEngines 定义单用户允许配置的搜索引擎数量上限。
	MaxSearchEngines = 8

	// SearchQueryPlaceholder 定义搜索引擎模板中关键词占位符。
	SearchQueryPlaceholder = "{query}"

	maxPreferenceIDLen      = 64
	maxPreferenceNameLen    = 32
	maxPreferenceURLLen     = 512
	maxSearchPlaceholderLen = 80
)

// QuickLink 表示单条首页常用网站快捷入口值对象（不携带序列化或 ORM 标签）。
type QuickLink struct {
	ID   string
	Name string
	URL  string
}

// SearchEngine 表示单条首页搜索引擎值对象（不携带序列化或 ORM 标签）。
type SearchEngine struct {
	ID                string
	Name              string
	SearchUrlTemplate string
	Placeholder       string
}

// Preferences 表示用户个人偏好配置值对象；字段指针为 nil 表示未自定义（客户端回退系统默认）。
type Preferences struct {
	QuickLinks    *[]QuickLink
	SearchEngines *[]SearchEngine
}

// Validate 校验用户偏好配置中已自定义列表的领域不变式。
func (p Preferences) Validate() error {
	if p.QuickLinks != nil {
		if err := validateQuickLinkSlice(*p.QuickLinks); err != nil {
			return err
		}
	}
	if p.SearchEngines != nil {
		if err := validateSearchEngineSlice(*p.SearchEngines); err != nil {
			return err
		}
	}
	return nil
}

// NormalizeQuickLinks 清洗首尾空白并严格校验快捷入口有序列表（允许空切片表示主动清空，拒绝 nil）。
func NormalizeQuickLinks(items []QuickLink) ([]QuickLink, error) {
	if items == nil || len(items) > MaxQuickLinks {
		return nil, ErrInvalidQuickLinks
	}

	normalized := make([]QuickLink, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		clean := QuickLink{
			ID:   strings.TrimSpace(item.ID),
			Name: strings.TrimSpace(item.Name),
			URL:  strings.TrimSpace(item.URL),
		}
		if err := validateQuickLinkItem(clean); err != nil {
			return nil, err
		}
		if _, dup := seen[clean.ID]; dup {
			return nil, ErrInvalidQuickLinks
		}
		seen[clean.ID] = struct{}{}
		normalized = append(normalized, clean)
	}
	return normalized, nil
}

// NormalizeSearchEngines 清洗首尾空白并严格校验搜索引擎有序列表（数量 1..8）。
func NormalizeSearchEngines(items []SearchEngine) ([]SearchEngine, error) {
	if len(items) < MinSearchEngines || len(items) > MaxSearchEngines {
		return nil, ErrInvalidSearchEngines
	}

	normalized := make([]SearchEngine, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		clean := SearchEngine{
			ID:                strings.TrimSpace(item.ID),
			Name:              strings.TrimSpace(item.Name),
			SearchUrlTemplate: strings.TrimSpace(item.SearchUrlTemplate),
			Placeholder:       strings.TrimSpace(item.Placeholder),
		}
		if err := validateSearchEngineItem(clean); err != nil {
			return nil, err
		}
		if _, dup := seen[clean.ID]; dup {
			return nil, ErrInvalidSearchEngines
		}
		seen[clean.ID] = struct{}{}
		normalized = append(normalized, clean)
	}
	return normalized, nil
}

func validateQuickLinkSlice(items []QuickLink) error {
	if len(items) > MaxQuickLinks {
		return ErrInvalidQuickLinks
	}
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if err := validateQuickLinkItem(item); err != nil {
			return err
		}
		if _, dup := seen[item.ID]; dup {
			return ErrInvalidQuickLinks
		}
		seen[item.ID] = struct{}{}
	}
	return nil
}

func validateQuickLinkItem(item QuickLink) error {
	if !isPreferenceID(item.ID) ||
		item.Name == "" || strings.TrimSpace(item.Name) != item.Name ||
		utf8.RuneCountInString(item.Name) > maxPreferenceNameLen || utils.HasControlRune(item.Name) ||
		item.URL == "" || strings.TrimSpace(item.URL) != item.URL ||
		len(item.URL) > maxPreferenceURLLen || utils.HasWhitespaceOrControl(item.URL) {
		return ErrInvalidQuickLinks
	}
	if _, err := utils.ParseHTTPURL(item.URL); err != nil {
		return ErrInvalidQuickLinks
	}
	return nil
}

func validateSearchEngineSlice(items []SearchEngine) error {
	if len(items) < MinSearchEngines || len(items) > MaxSearchEngines {
		return ErrInvalidSearchEngines
	}
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if err := validateSearchEngineItem(item); err != nil {
			return err
		}
		if _, dup := seen[item.ID]; dup {
			return ErrInvalidSearchEngines
		}
		seen[item.ID] = struct{}{}
	}
	return nil
}

func validateSearchEngineItem(item SearchEngine) error {
	if !isPreferenceID(item.ID) ||
		item.Name == "" || strings.TrimSpace(item.Name) != item.Name ||
		utf8.RuneCountInString(item.Name) > maxPreferenceNameLen || utils.HasControlRune(item.Name) ||
		item.SearchUrlTemplate == "" || strings.TrimSpace(item.SearchUrlTemplate) != item.SearchUrlTemplate ||
		len(item.SearchUrlTemplate) > maxPreferenceURLLen || utils.HasWhitespaceOrControl(item.SearchUrlTemplate) ||
		!strings.Contains(item.SearchUrlTemplate, SearchQueryPlaceholder) ||
		strings.TrimSpace(item.Placeholder) != item.Placeholder ||
		utf8.RuneCountInString(item.Placeholder) > maxSearchPlaceholderLen || utils.HasControlRune(item.Placeholder) {
		return ErrInvalidSearchEngines
	}
	sampleURL := strings.ReplaceAll(item.SearchUrlTemplate, SearchQueryPlaceholder, "wasteland")
	if _, err := utils.ParseHTTPURL(sampleURL); err != nil {
		return ErrInvalidSearchEngines
	}
	return nil
}

func isPreferenceID(id string) bool {
	if len(id) == 0 || len(id) > maxPreferenceIDLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		isLower := c >= 'a' && c <= 'z'
		isUpper := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isUpper && !isDigit && c != '-' && c != '_' {
			return false
		}
	}
	return true
}
