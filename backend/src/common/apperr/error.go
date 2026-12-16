package apperr

import (
	"errors"
	"net/http"
)

const (
	CodeInvalidParams                = "INVALID_PARAMS"
	CodeAuthInvalidParams            = "AUTH_INVALID_PARAMS"
	CodeAuthRedirectURIMismatch      = "AUTH_REDIRECT_URI_MISMATCH"
	CodeAuthInvalidCode              = "AUTH_INVALID_CODE"
	CodeAuthStateInvalid             = "AUTH_STATE_INVALID"
	CodeAuthCancelled                = "AUTH_CANCELLED"
	CodeAuthUnauthorized             = "AUTH_UNAUTHORIZED"
	CodeAuthProviderError            = "AUTH_PROVIDER_ERROR"
	CodeAuthProviderUnconfigured     = "AUTH_PROVIDER_UNCONFIGURED"
	CodeAuthUserDisabled             = "AUTH_USER_DISABLED"
	CodeUserInvalidParams            = "USER_INVALID_PARAMS"
	CodeUserNotFound                 = "USER_NOT_FOUND"
	CodeUserIdentityConflict         = "USER_IDENTITY_CONFLICT"
	CodeUserCredentialUnconfigured   = "USER_CREDENTIAL_UNCONFIGURED"
	CodeUserWeReadKeyInvalid         = "USER_WEREAD_KEY_INVALID"
	CodeUserWeReadUnavailable        = "USER_WEREAD_UNAVAILABLE"
	CodeHotTopicUnavailable          = "HOT_TOPIC_UNAVAILABLE"
	CodeHotTopicRefreshInProgress    = "HOT_TOPIC_REFRESH_IN_PROGRESS"
	CodeReadingRankUnavailable       = "READING_RANK_UNAVAILABLE"
	CodeReadingRankRefreshInProgress = "READING_RANK_REFRESH_IN_PROGRESS"
	CodeInternalError                = "INTERNAL_ERROR"
)

// Kind 表示协议无关的纯业务错误标识，由驱动层（如 api）集中映射为 HTTP 状态码与面向用户的提示文案。
type Kind string

const (
	KindAuthUnauthorized           Kind = "auth.unauthorized"
	KindUserInvalidWeReadKey       Kind = "user.invalid_weread_key"
	KindUserWeReadKeyRejected      Kind = "user.weread_key_rejected"
	KindUserWeReadUnavailable      Kind = "user.weread_unavailable"
	KindUserCredentialUnconfigured Kind = "user.credential_unconfigured"
	KindUserWeReadSaveFailed       Kind = "user.weread_save_failed"
	KindUserWeReadUnbindFailed     Kind = "user.weread_unbind_failed"
	KindUserServiceFailed          Kind = "user.service_failed"
	KindInternal                   Kind = "internal"
)

var kindToCode = map[Kind]string{
	KindAuthUnauthorized:           CodeAuthUnauthorized,
	KindUserInvalidWeReadKey:       CodeUserInvalidParams,
	KindUserWeReadKeyRejected:      CodeUserWeReadKeyInvalid,
	KindUserWeReadUnavailable:      CodeUserWeReadUnavailable,
	KindUserCredentialUnconfigured: CodeUserCredentialUnconfigured,
	KindUserWeReadSaveFailed:       CodeInternalError,
	KindUserWeReadUnbindFailed:     CodeInternalError,
	KindUserServiceFailed:          CodeInternalError,
	KindInternal:                   CodeInternalError,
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
	label := e.Code
	if label == "" {
		label = string(e.Kind)
	}
	var base string
	if e.Message != "" {
		base = label + ": " + e.Message
	} else {
		base = label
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

// BadRequest 构造 400 参数或请求校验错误。
func BadRequest(code, message string, cause error) *Error {
	return New(http.StatusBadRequest, code, message, cause)
}

// Unauthorized 构造 401 未认证或凭据无效错误。
func Unauthorized(code, message string, cause error) *Error {
	return New(http.StatusUnauthorized, code, message, cause)
}

// Forbidden 构造 403 无权限或账号禁用错误。
func Forbidden(code, message string, cause error) *Error {
	return New(http.StatusForbidden, code, message, cause)
}

// NotFound 构造 404 资源不存在错误。
func NotFound(code, message string, cause error) *Error {
	return New(http.StatusNotFound, code, message, cause)
}

// Conflict 构造 409 唯一性冲突或状态冲突错误。
func Conflict(code, message string, cause error) *Error {
	return New(http.StatusConflict, code, message, cause)
}

// BadGateway 构造 502 第三方上游调用失败错误。
func BadGateway(code, message string, cause error) *Error {
	return New(http.StatusBadGateway, code, message, cause)
}

// ServiceUnavailable 构造 503 服务暂不可用或未配置错误。
func ServiceUnavailable(code, message string, cause error) *Error {
	return New(http.StatusServiceUnavailable, code, message, cause)
}

// Internal 构造 500 服务端内部错误。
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
