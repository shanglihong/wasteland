package api

import (
	"net/http"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type httpErrorSpec struct {
	HTTPStatus int
	Message    string
}

type resolvedHTTPError struct {
	HTTPStatus int
	Code       string
	Message    string
}

// kindErrorSpecs 集中维护业务错误标识（apperr.Kind）到 HTTP 状态码与面向用户的中文提示文案的映射。
// 协议错误码（Code）统一以 common/apperr 为唯一事实源，避免跨层重复定义。
var kindErrorSpecs = map[apperr.Kind]httpErrorSpec{
	apperr.KindAuthUnauthorized: {
		HTTPStatus: http.StatusUnauthorized,
		Message:    "未登录或会话已失效",
	},
	apperr.KindUserInvalidWeReadKey: {
		HTTPStatus: http.StatusBadRequest,
		Message:    "微信读书密钥格式无效，请输入 wrk- 开头的有效密钥",
	},
	apperr.KindUserWeReadKeyRejected: {
		HTTPStatus: http.StatusBadRequest,
		Message:    "微信读书密钥验证未通过，请确认密钥正确且未失效",
	},
	apperr.KindUserWeReadUnavailable: {
		HTTPStatus: http.StatusBadGateway,
		Message:    "微信读书服务暂时不可用，请稍后重试",
	},
	apperr.KindUserCredentialUnconfigured: {
		HTTPStatus: http.StatusServiceUnavailable,
		Message:    "服务端尚未配置密钥加密能力，暂无法绑定微信读书",
	},
	apperr.KindUserWeReadSaveFailed: {
		HTTPStatus: http.StatusInternalServerError,
		Message:    "保存微信读书密钥失败，请稍后重试",
	},
	apperr.KindUserWeReadUnbindFailed: {
		HTTPStatus: http.StatusInternalServerError,
		Message:    "解除微信读书绑定失败，请稍后重试",
	},
	apperr.KindUserServiceFailed: {
		HTTPStatus: http.StatusInternalServerError,
		Message:    "用户服务处理失败，请稍后重试",
	},
	apperr.KindInternal: {
		HTTPStatus: http.StatusInternalServerError,
		Message:    defaultInternalErrorMessage,
	},
}

func resolveHTTPError(err error) resolvedHTTPError {
	fallback := resolvedHTTPError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       apperr.CodeInternalError,
		Message:    defaultInternalErrorMessage,
	}

	appErr, ok := apperr.As(err)
	if !ok {
		return fallback
	}

	resolved := fallback
	if appErr.Kind != "" {
		if spec, found := kindErrorSpecs[appErr.Kind]; found {
			resolved.HTTPStatus = spec.HTTPStatus
			resolved.Message = spec.Message
		}
	}

	if appErr.HTTPStatus >= 400 && appErr.HTTPStatus <= 599 {
		resolved.HTTPStatus = appErr.HTTPStatus
	}
	if appErr.Code != "" {
		resolved.Code = appErr.Code
	}
	if appErr.Message != "" {
		resolved.Message = appErr.Message
	}
	if resolved.Code == "" {
		resolved.Code = apperr.CodeInternalError
	}
	if resolved.Message == "" {
		resolved.Message = defaultInternalErrorMessage
	}
	return resolved
}
