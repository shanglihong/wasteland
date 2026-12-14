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
	CodeHotTopicUnavailable          = "HOT_TOPIC_UNAVAILABLE"
	CodeHotTopicRefreshInProgress    = "HOT_TOPIC_REFRESH_IN_PROGRESS"
	CodeReadingRankUnavailable       = "READING_RANK_UNAVAILABLE"
	CodeReadingRankRefreshInProgress = "READING_RANK_REFRESH_IN_PROGRESS"
	CodeInternalError                = "INTERNAL_ERROR"
)

// Error 表示面向协议层的标准业务错误。
// Cause 仅用于服务端日志与错误链判定，不对外序列化。
type Error struct {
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
	if e.Cause != nil {
		return e.Code + ": " + e.Message + ": " + e.Cause.Error()
	}
	return e.Code + ": " + e.Message
}

// Unwrap 暴露底层错误原因，支持 errors.Is / errors.As。
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// New 构造标准业务错误。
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
