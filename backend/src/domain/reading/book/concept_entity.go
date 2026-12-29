package book

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// MaxConceptNameRunes 书籍核心概念名称的最大字符数（按 Unicode 字符计数）。
	MaxConceptNameRunes = 30
	// MaxConceptDescriptionRunes 书籍核心概念说明的最大字符数（按 Unicode 字符计数）。
	MaxConceptDescriptionRunes = 300
	// DefaultMaxConceptsPerBook 默认单本书籍可创建的核心概念数量上限。
	DefaultMaxConceptsPerBook = 50
)

// ValidateConceptName 校验并规整核心概念名称（必填，去首尾空白后 1..30 字符，不含控制字符）。
func ValidateConceptName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxConceptNameRunes {
		return "", ErrInvalidBookConcept
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", ErrInvalidBookConcept
		}
	}
	return trimmed, nil
}

// ValidateConceptDescription 校验并规整核心概念说明（选填，去首尾空白后 0..300 字符）。
func ValidateConceptDescription(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxConceptDescriptionRunes {
		return "", ErrInvalidBookConcept
	}
	return trimmed, nil
}

// BookConcept 表示单本书籍主页上的核心概念词条实体。
type BookConcept struct {
	ID          uint64
	ConceptID   string
	BookID      string
	UserID      string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewBookConcept 构造并校验新的书籍核心概念实体。
func NewBookConcept(conceptID, bookID, userID, name, description string, now time.Time) (*BookConcept, error) {
	validName, err := ValidateConceptName(name)
	if err != nil {
		return nil, err
	}
	validDesc, err := ValidateConceptDescription(description)
	if err != nil {
		return nil, err
	}
	utcNow := utils.NowUTCOr(now)
	concept := &BookConcept{
		ConceptID:   strings.TrimSpace(conceptID),
		BookID:      strings.TrimSpace(bookID),
		UserID:      strings.TrimSpace(userID),
		Name:        validName,
		Description: validDesc,
		CreatedAt:   utcNow,
		UpdatedAt:   utcNow,
	}
	if err := concept.Validate(); err != nil {
		return nil, err
	}
	return concept, nil
}

// Validate 校验核心概念实体不变式。
func (c *BookConcept) Validate() error {
	if c == nil {
		return ErrInvalidBookConcept
	}
	if !utils.IsStrictToken(c.ConceptID, MaxShelfEntityIDLen) ||
		!utils.IsStrictToken(c.BookID, MaxShelfEntityIDLen) ||
		!utils.IsStrictToken(c.UserID, maxProgressUserIDLen) {
		return ErrInvalidBookConcept
	}
	if _, err := ValidateConceptName(c.Name); err != nil {
		return err
	}
	if _, err := ValidateConceptDescription(c.Description); err != nil {
		return err
	}
	if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
		return ErrInvalidBookConcept
	}
	return nil
}
