package apperr

import (
	"errors"
	"net/http"
	"slices"
)

const (
	CodeInvalidParams                    = "INVALID_PARAMS"
	CodeRequestBodyTooLarge              = "REQUEST_BODY_TOO_LARGE"
	CodeAuthInvalidParams                = "AUTH_INVALID_PARAMS"
	CodeAuthRedirectURIMismatch          = "AUTH_REDIRECT_URI_MISMATCH"
	CodeAuthInvalidCode                  = "AUTH_INVALID_CODE"
	CodeAuthStateInvalid                 = "AUTH_STATE_INVALID"
	CodeAuthCancelled                    = "AUTH_CANCELLED"
	CodeAuthUnauthorized                 = "AUTH_UNAUTHORIZED"
	CodeAuthProviderError                = "AUTH_PROVIDER_ERROR"
	CodeAuthProviderUnconfigured         = "AUTH_PROVIDER_UNCONFIGURED"
	CodeAuthUserDisabled                 = "AUTH_USER_DISABLED"
	CodeUserInvalidParams                = "USER_INVALID_PARAMS"
	CodeUserNotFound                     = "USER_NOT_FOUND"
	CodeUserCredentialUnconfigured       = "USER_CREDENTIAL_UNCONFIGURED"
	CodeUserWeReadKeyInvalid             = "USER_WEREAD_KEY_INVALID"
	CodeUserWeReadUnavailable            = "USER_WEREAD_UNAVAILABLE"
	CodeHotTopicUnavailable              = "HOT_TOPIC_UNAVAILABLE"
	CodeHotTopicRefreshInProgress        = "HOT_TOPIC_REFRESH_IN_PROGRESS"
	CodeReadingRankUnavailable           = "READING_RANK_UNAVAILABLE"
	CodeReadingRankRefreshInProgress     = "READING_RANK_REFRESH_IN_PROGRESS"
	CodeReadingWeReadUnbound             = "READING_WEREAD_UNBOUND"
	CodeReadingWeReadKeyInvalid          = "READING_WEREAD_KEY_INVALID"
	CodeReadingWeReadUnavailable         = "READING_WEREAD_UNAVAILABLE"
	CodeReadingWeReadBookNotFound        = "READING_WEREAD_BOOK_NOT_FOUND"
	CodeReadingBookNotFound              = "READING_BOOK_NOT_FOUND"
	CodeReadingBookAlreadyInShelf        = "READING_BOOK_ALREADY_IN_SHELF"
	CodeReadingBooksLimitExceeded        = "READING_BOOKS_LIMIT_EXCEEDED"
	CodeReadingTagNotFound               = "READING_TAG_NOT_FOUND"
	CodeReadingTagAlreadyExists          = "READING_TAG_ALREADY_EXISTS"
	CodeReadingTagsLimitExceeded         = "READING_TAGS_LIMIT_EXCEEDED"
	CodeReadingConceptNotFound           = "READING_CONCEPT_NOT_FOUND"
	CodeReadingConceptAlreadyExists      = "READING_CONCEPT_ALREADY_EXISTS"
	CodeReadingConceptsLimitExceeded     = "READING_CONCEPTS_LIMIT_EXCEEDED"
	CodeReadingMindmapVersionConflict    = "READING_MINDMAP_VERSION_CONFLICT"
	CodeReadingNotesSyncInProgress       = "READING_NOTES_SYNC_IN_PROGRESS"
	CodeReadingNoteFolderNotFound        = "READING_NOTE_FOLDER_NOT_FOUND"
	CodeReadingNoteFolderAlreadyExists   = "READING_NOTE_FOLDER_ALREADY_EXISTS"
	CodeReadingNoteFolderNotEmpty        = "READING_NOTE_FOLDER_NOT_EMPTY"
	CodeReadingNoteHeadingNotFound       = "READING_NOTE_HEADING_NOT_FOUND"
	CodeReadingNoteNotFound              = "READING_NOTE_NOT_FOUND"
	CodeReadingProgressRefreshInProgress = "READING_PROGRESS_REFRESH_IN_PROGRESS"
	CodeLanTransferInvalidRoomCode       = "LAN_TRANSFER_INVALID_ROOM_CODE"
	CodeLanTransferRoomNotFound          = "LAN_TRANSFER_ROOM_NOT_FOUND"
	CodeLanTransferLanOnly               = "LAN_TRANSFER_LAN_ONLY"
	CodeLanTransferForbidden             = "LAN_TRANSFER_FORBIDDEN"
	CodeLanTransferRoomLimitExceeded     = "LAN_TRANSFER_ROOM_LIMIT_EXCEEDED"
	CodeLanTransferPeerNotFound          = "LAN_TRANSFER_PEER_NOT_FOUND"
	CodeLanTransferInvalidSignal         = "LAN_TRANSFER_INVALID_SIGNAL"
	CodeInternalError                    = "INTERNAL_ERROR"
)

// Kind 表示协议无关的纯业务错误标识，由驱动层（如 api）集中映射为 HTTP 状态码与面向用户的提示文案。
type Kind string

const (
	KindInvalidParams                    Kind = "common.invalid_params"
	KindEmptyRequestBody                 Kind = "common.empty_request_body"
	KindInvalidRequestBody               Kind = "common.invalid_request_body"
	KindRequestBodyTooLarge              Kind = "common.request_body_too_large"
	KindAuthInvalidParams                Kind = "auth.invalid_params"
	KindAuthRedirectURIMismatch          Kind = "auth.redirect_uri_mismatch"
	KindAuthInvalidCode                  Kind = "auth.invalid_code"
	KindAuthStateInvalid                 Kind = "auth.state_invalid"
	KindAuthCancelled                    Kind = "auth.cancelled"
	KindAuthUnauthorized                 Kind = "auth.unauthorized"
	KindAuthProviderError                Kind = "auth.provider_error"
	KindAuthProviderUnconfigured         Kind = "auth.provider_unconfigured"
	KindAuthUserDisabled                 Kind = "auth.user_disabled"
	KindAuthServiceFailed                Kind = "auth.service_failed"
	KindSessionMiddlewareMisconfigured   Kind = "auth.session_middleware_misconfigured"
	KindSchedulerUnauthorized            Kind = "scheduler.unauthorized"
	KindUserNotFound                     Kind = "user.not_found"
	KindUserInvalidWeReadKey             Kind = "user.invalid_weread_key"
	KindUserWeReadKeyRejected            Kind = "user.weread_key_rejected"
	KindUserWeReadUnavailable            Kind = "user.weread_unavailable"
	KindUserCredentialUnconfigured       Kind = "user.credential_unconfigured"
	KindUserWeReadSaveFailed             Kind = "user.weread_save_failed"
	KindUserWeReadUnbindFailed           Kind = "user.weread_unbind_failed"
	KindUserInvalidQuickLinks            Kind = "user.invalid_quick_links"
	KindUserInvalidSearchEngines         Kind = "user.invalid_search_engines"
	KindUserPreferencesSaveFailed        Kind = "user.preferences_save_failed"
	KindUserPreferencesResetFailed       Kind = "user.preferences_reset_failed"
	KindUserServiceFailed                Kind = "user.service_failed"
	KindHotTopicUnavailable              Kind = "hottopic.unavailable"
	KindHotTopicRefreshInProgress        Kind = "hottopic.refresh_in_progress"
	KindHotTopicServiceFailed            Kind = "hottopic.service_failed"
	KindHotTopicRefreshFailed            Kind = "hottopic.refresh_failed"
	KindReadingRankUnavailable           Kind = "reading.rank_unavailable"
	KindReadingRankRefreshInProgress     Kind = "reading.rank_refresh_in_progress"
	KindReadingRankServiceFailed         Kind = "reading.rank_service_failed"
	KindReadingRankRefreshFailed         Kind = "reading.rank_refresh_failed"
	KindReadingWeReadUnbound             Kind = "reading.weread_unbound"
	KindReadingWeReadKeyInvalid          Kind = "reading.weread_key_invalid"
	KindReadingWeReadUnavailable         Kind = "reading.weread_unavailable"
	KindReadingWeReadBookNotFound        Kind = "reading.weread_book_not_found"
	KindReadingBookNotFound              Kind = "reading.book_not_found"
	KindReadingBookAlreadyInShelf        Kind = "reading.book_already_in_shelf"
	KindReadingBooksLimitExceeded        Kind = "reading.books_limit_exceeded"
	KindReadingTagNotFound               Kind = "reading.tag_not_found"
	KindReadingTagAlreadyExists          Kind = "reading.tag_already_exists"
	KindReadingTagsLimitExceeded         Kind = "reading.tags_limit_exceeded"
	KindReadingConceptNotFound           Kind = "reading.concept_not_found"
	KindReadingConceptAlreadyExists      Kind = "reading.concept_already_exists"
	KindReadingConceptsLimitExceeded     Kind = "reading.concepts_limit_exceeded"
	KindReadingMindmapVersionConflict    Kind = "reading.mindmap_version_conflict"
	KindReadingNotesSyncInProgress       Kind = "reading.notes_sync_in_progress"
	KindReadingNotesSyncFailed           Kind = "reading.notes_sync_failed"
	KindReadingNoteFolderNotFound        Kind = "reading.note_folder_not_found"
	KindReadingNoteFolderAlreadyExists   Kind = "reading.note_folder_already_exists"
	KindReadingNoteFolderNotEmpty        Kind = "reading.note_folder_not_empty"
	KindReadingNoteHeadingNotFound       Kind = "reading.note_heading_not_found"
	KindReadingNoteNotFound              Kind = "reading.note_not_found"
	KindReadingShelfServiceFailed        Kind = "reading.shelf_service_failed"
	KindReadingProgressRefreshInProgress Kind = "reading.progress_refresh_in_progress"
	KindReadingProgressServiceFailed     Kind = "reading.progress_service_failed"
	KindReadingProgressRefreshFailed     Kind = "reading.progress_refresh_failed"
	KindLanTransferInvalidRoomCode       Kind = "lan_transfer.invalid_room_code"
	KindLanTransferRoomNotFound          Kind = "lan_transfer.room_not_found"
	KindLanTransferLanOnly               Kind = "lan_transfer.lan_only"
	KindLanTransferForbidden             Kind = "lan_transfer.forbidden"
	KindLanTransferRoomLimitExceeded     Kind = "lan_transfer.room_limit_exceeded"
	KindLanTransferPeerNotFound          Kind = "lan_transfer.peer_not_found"
	KindLanTransferInvalidSignal         Kind = "lan_transfer.invalid_signal"
	KindInternal                         Kind = "internal"
)

var kindToCode = map[Kind]string{
	KindInvalidParams:                    CodeInvalidParams,
	KindEmptyRequestBody:                 CodeInvalidParams,
	KindInvalidRequestBody:               CodeInvalidParams,
	KindRequestBodyTooLarge:              CodeRequestBodyTooLarge,
	KindAuthInvalidParams:                CodeAuthInvalidParams,
	KindAuthRedirectURIMismatch:          CodeAuthRedirectURIMismatch,
	KindAuthInvalidCode:                  CodeAuthInvalidCode,
	KindAuthStateInvalid:                 CodeAuthStateInvalid,
	KindAuthCancelled:                    CodeAuthCancelled,
	KindAuthUnauthorized:                 CodeAuthUnauthorized,
	KindAuthProviderError:                CodeAuthProviderError,
	KindAuthProviderUnconfigured:         CodeAuthProviderUnconfigured,
	KindAuthUserDisabled:                 CodeAuthUserDisabled,
	KindAuthServiceFailed:                CodeInternalError,
	KindSessionMiddlewareMisconfigured:   CodeInternalError,
	KindSchedulerUnauthorized:            CodeAuthUnauthorized,
	KindUserNotFound:                     CodeUserNotFound,
	KindUserInvalidWeReadKey:             CodeUserInvalidParams,
	KindUserWeReadKeyRejected:            CodeUserWeReadKeyInvalid,
	KindUserWeReadUnavailable:            CodeUserWeReadUnavailable,
	KindUserCredentialUnconfigured:       CodeUserCredentialUnconfigured,
	KindUserWeReadSaveFailed:             CodeInternalError,
	KindUserWeReadUnbindFailed:           CodeInternalError,
	KindUserInvalidQuickLinks:            CodeUserInvalidParams,
	KindUserInvalidSearchEngines:         CodeUserInvalidParams,
	KindUserPreferencesSaveFailed:        CodeInternalError,
	KindUserPreferencesResetFailed:       CodeInternalError,
	KindUserServiceFailed:                CodeInternalError,
	KindHotTopicUnavailable:              CodeHotTopicUnavailable,
	KindHotTopicRefreshInProgress:        CodeHotTopicRefreshInProgress,
	KindHotTopicServiceFailed:            CodeInternalError,
	KindHotTopicRefreshFailed:            CodeInternalError,
	KindReadingRankUnavailable:           CodeReadingRankUnavailable,
	KindReadingRankRefreshInProgress:     CodeReadingRankRefreshInProgress,
	KindReadingRankServiceFailed:         CodeInternalError,
	KindReadingRankRefreshFailed:         CodeInternalError,
	KindReadingWeReadUnbound:             CodeReadingWeReadUnbound,
	KindReadingWeReadKeyInvalid:          CodeReadingWeReadKeyInvalid,
	KindReadingWeReadUnavailable:         CodeReadingWeReadUnavailable,
	KindReadingWeReadBookNotFound:        CodeReadingWeReadBookNotFound,
	KindReadingBookNotFound:              CodeReadingBookNotFound,
	KindReadingBookAlreadyInShelf:        CodeReadingBookAlreadyInShelf,
	KindReadingBooksLimitExceeded:        CodeReadingBooksLimitExceeded,
	KindReadingTagNotFound:               CodeReadingTagNotFound,
	KindReadingTagAlreadyExists:          CodeReadingTagAlreadyExists,
	KindReadingTagsLimitExceeded:         CodeReadingTagsLimitExceeded,
	KindReadingConceptNotFound:           CodeReadingConceptNotFound,
	KindReadingConceptAlreadyExists:      CodeReadingConceptAlreadyExists,
	KindReadingConceptsLimitExceeded:     CodeReadingConceptsLimitExceeded,
	KindReadingMindmapVersionConflict:    CodeReadingMindmapVersionConflict,
	KindReadingNotesSyncInProgress:       CodeReadingNotesSyncInProgress,
	KindReadingNotesSyncFailed:           CodeInternalError,
	KindReadingNoteFolderNotFound:        CodeReadingNoteFolderNotFound,
	KindReadingNoteFolderAlreadyExists:   CodeReadingNoteFolderAlreadyExists,
	KindReadingNoteFolderNotEmpty:        CodeReadingNoteFolderNotEmpty,
	KindReadingNoteHeadingNotFound:       CodeReadingNoteHeadingNotFound,
	KindReadingNoteNotFound:              CodeReadingNoteNotFound,
	KindReadingShelfServiceFailed:        CodeInternalError,
	KindReadingProgressRefreshInProgress: CodeReadingProgressRefreshInProgress,
	KindReadingProgressServiceFailed:     CodeInternalError,
	KindReadingProgressRefreshFailed:     CodeInternalError,
	KindLanTransferInvalidRoomCode:       CodeLanTransferInvalidRoomCode,
	KindLanTransferRoomNotFound:          CodeLanTransferRoomNotFound,
	KindLanTransferLanOnly:               CodeLanTransferLanOnly,
	KindLanTransferForbidden:             CodeLanTransferForbidden,
	KindLanTransferRoomLimitExceeded:     CodeLanTransferRoomLimitExceeded,
	KindLanTransferPeerNotFound:          CodeLanTransferPeerNotFound,
	KindLanTransferInvalidSignal:         CodeLanTransferInvalidSignal,
	KindInternal:                         CodeInternalError,
}

// AllKinds 返回全部已注册业务错误标识的有序拷贝，供驱动层单测校验映射完整性。
func AllKinds() []Kind {
	kinds := make([]Kind, 0, len(kindToCode))
	for k := range kindToCode {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	return kinds
}

// Error 表示面向应用层与驱动层的标准业务错误。
// Cause 仅用于服务端日志与错误链判定，不对外序列化。
type Error struct {
	Kind       Kind   `json:"-"`
	HTTPStatus int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Cause      error  `json:"-"`
}

// Error 返回面向服务端日志的可读错误描述。
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	base := e.Code
	if base == "" {
		base = string(e.Kind)
	}
	if e.Message != "" {
		base = base + ": " + e.Message
	}
	if e.Cause != nil {
		if base == "" {
			return e.Cause.Error()
		}
		return base + ": " + e.Cause.Error()
	}
	return base
}

// Unwrap 暴露底层错误原因，支持 errors.Is / errors.As。
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Of 构造协议无关的纯业务错误（不含 HTTP 状态码与展示文案，由 api 协议层统一查表渲染）。
func Of(kind Kind, cause error) *Error {
	code, ok := kindToCode[kind]
	if !ok {
		code = CodeInternalError
	}
	return &Error{
		Kind:  kind,
		Code:  code,
		Cause: cause,
	}
}

// IsKind 判断错误链中是否包含指定业务错误标识 Kind。
func IsKind(err error, kind Kind) bool {
	target, ok := As(err)
	return ok && target.Kind == kind
}

// New 构造带显式 HTTP 状态码与提示文案的标准业务错误。
func New(httpStatus int, code, message string, cause error) *Error {
	return &Error{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
		Cause:      cause,
	}
}

// BadRequest 构造 400 参数或请求校验错误（仅供驱动协议层使用）。
func BadRequest(code, message string, cause error) *Error {
	return New(http.StatusBadRequest, code, message, cause)
}

// Unauthorized 构造 401 未认证或凭据无效错误（仅供驱动协议层使用）。
func Unauthorized(code, message string, cause error) *Error {
	return New(http.StatusUnauthorized, code, message, cause)
}

// Internal 构造 500 服务端内部错误（仅供驱动协议层使用）。
func Internal(message string, cause error) *Error {
	return New(http.StatusInternalServerError, CodeInternalError, message, cause)
}

// As 尝试从错误链中提取非空的标准业务错误。
func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) && target != nil {
		return target, true
	}
	return nil, false
}
