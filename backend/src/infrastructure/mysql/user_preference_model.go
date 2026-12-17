package mysql

import (
	"encoding/json"
	"fmt"
	"time"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// userPreferenceDO 为 user_preferences 表的物理落库模型（DO），仅在包内使用，不对外导出。
type userPreferenceDO struct {
	ID                uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID            string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_id"`
	QuickLinksJSON    *string   `gorm:"column:quick_links_json;type:json"`
	SearchEnginesJSON *string   `gorm:"column:search_engines_json;type:json"`
	CreatedAt         time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt         time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (userPreferenceDO) TableName() string {
	return "user_preferences"
}

type quickLinkRecord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type searchEngineRecord struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	SearchURLTemplate string `json:"searchUrlTemplate"`
	Placeholder       string `json:"placeholder,omitempty"`
}

func marshalQuickLinks(items []domainuser.QuickLink) (string, error) {
	records := make([]quickLinkRecord, 0, len(items))
	for _, item := range items {
		records = append(records, quickLinkRecord{
			ID:   item.ID,
			Name: item.Name,
			URL:  item.URL,
		})
	}
	raw, err := json.Marshal(records)
	if err != nil {
		return "", fmt.Errorf("marshal quick links json: %w", err)
	}
	return string(raw), nil
}

func marshalSearchEngines(items []domainuser.SearchEngine) (string, error) {
	records := make([]searchEngineRecord, 0, len(items))
	for _, item := range items {
		records = append(records, searchEngineRecord{
			ID:                item.ID,
			Name:              item.Name,
			SearchURLTemplate: item.SearchURLTemplate,
			Placeholder:       item.Placeholder,
		})
	}
	raw, err := json.Marshal(records)
	if err != nil {
		return "", fmt.Errorf("marshal search engines json: %w", err)
	}
	return string(raw), nil
}

func toDomainPreferences(row *userPreferenceDO) (domainuser.Preferences, error) {
	if row == nil {
		return domainuser.Preferences{}, nil
	}

	var prefs domainuser.Preferences
	if row.QuickLinksJSON != nil {
		var records []quickLinkRecord
		if err := json.Unmarshal([]byte(*row.QuickLinksJSON), &records); err != nil {
			return domainuser.Preferences{}, fmt.Errorf("corrupted user preference quick_links_json (id=%d): %w", row.ID, err)
		}
		if records == nil {
			return domainuser.Preferences{}, fmt.Errorf("corrupted user preference quick_links_json (id=%d): expected json array", row.ID)
		}
		items := make([]domainuser.QuickLink, 0, len(records))
		for _, rec := range records {
			items = append(items, domainuser.QuickLink{
				ID:   rec.ID,
				Name: rec.Name,
				URL:  rec.URL,
			})
		}
		prefs.QuickLinks = &items
	}

	if row.SearchEnginesJSON != nil {
		var records []searchEngineRecord
		if err := json.Unmarshal([]byte(*row.SearchEnginesJSON), &records); err != nil {
			return domainuser.Preferences{}, fmt.Errorf("corrupted user preference search_engines_json (id=%d): %w", row.ID, err)
		}
		if records == nil {
			return domainuser.Preferences{}, fmt.Errorf("corrupted user preference search_engines_json (id=%d): expected json array", row.ID)
		}
		items := make([]domainuser.SearchEngine, 0, len(records))
		for _, rec := range records {
			items = append(items, domainuser.SearchEngine{
				ID:                rec.ID,
				Name:              rec.Name,
				SearchURLTemplate: rec.SearchURLTemplate,
				Placeholder:       rec.Placeholder,
			})
		}
		prefs.SearchEngines = &items
	}

	if err := prefs.Validate(); err != nil {
		return domainuser.Preferences{}, fmt.Errorf("corrupted user preference record (id=%d): %s", row.ID, err.Error())
	}
	return prefs, nil
}
