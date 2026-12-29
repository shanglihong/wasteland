package book

import "errors"

var (
	// ErrProgressWeReadKeyRejected 表示微信读书官方网关拒绝了用户的密钥（已失效或无权限）。
	ErrProgressWeReadKeyRejected = errors.New("reading progress weread key rejected")
	// ErrProgressUpstreamUnavailable 表示微信读书上游暂不可达或返回异常响应。
	ErrProgressUpstreamUnavailable = errors.New("reading progress upstream unavailable")

	// ErrWeReadBookNotFound 表示用户微信读书个人书架中未找到目标书籍（或为私密书籍）。
	ErrWeReadBookNotFound = errors.New("weread book not found in user shelf")

	// ErrBookNotFound 表示书架中不存在指定书籍或不属于当前用户。
	ErrBookNotFound = errors.New("shelf book not found")
	// ErrBookAlreadyInShelf 表示同一用户同一来源书籍已存在于书架中。
	ErrBookAlreadyInShelf = errors.New("book already in shelf")
	// ErrReadingBooksLimitExceeded 表示用户同时处于在读状态的书架书籍数量已达上限。
	ErrReadingBooksLimitExceeded = errors.New("reading books limit exceeded")
	// ErrInvalidShelfBook 表示书架书籍实体或入参不满足领域不变式。
	ErrInvalidShelfBook = errors.New("invalid shelf book")

	// ErrTagNotFound 表示指定书架标签不存在或不属于当前用户。
	ErrTagNotFound = errors.New("shelf tag not found")
	// ErrTagAlreadyExists 表示同一用户下已存在同名书架标签。
	ErrTagAlreadyExists = errors.New("shelf tag already exists")
	// ErrTagsLimitExceeded 表示用户创建的自定义书架标签数量已达上限。
	ErrTagsLimitExceeded = errors.New("shelf tags limit exceeded")
	// ErrInvalidShelfTag 表示书架标签名称或属性不满足领域不变式。
	ErrInvalidShelfTag = errors.New("invalid shelf tag")

	// ErrConceptNotFound 表示指定书籍核心概念不存在或不属于当前用户与书籍。
	ErrConceptNotFound = errors.New("book concept not found")
	// ErrConceptAlreadyExists 表示同一本书籍下已存在同名核心概念（忽略大小写）。
	ErrConceptAlreadyExists = errors.New("book concept already exists")
	// ErrConceptsLimitExceeded 表示单本书籍的核心概念数量已达上限。
	ErrConceptsLimitExceeded = errors.New("book concepts limit exceeded")
	// ErrInvalidBookConcept 表示核心概念名称、说明或属性不满足领域不变式。
	ErrInvalidBookConcept = errors.New("invalid book concept")
)
