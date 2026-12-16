package api

import (
	"errors"
	"net/http"
	"testing"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

func TestResolveHTTPErrorByKind(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{
			name:        "auth unauthorized kind",
			err:         apperr.Of(apperr.KindAuthUnauthorized, errors.New("session missing")),
			wantStatus:  http.StatusUnauthorized,
			wantCode:    apperr.CodeAuthUnauthorized,
			wantMessage: "未登录或会话已失效",
		},
		{
			name:        "invalid weread key kind",
			err:         apperr.Of(apperr.KindUserInvalidWeReadKey, errors.New("bad prefix")),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeUserInvalidParams,
			wantMessage: "微信读书密钥格式无效，请输入 wrk- 开头的有效密钥",
		},
		{
			name:        "weread key rejected kind",
			err:         apperr.Of(apperr.KindUserWeReadKeyRejected, errors.New("errcode -2013")),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeUserWeReadKeyInvalid,
			wantMessage: "微信读书密钥验证未通过，请确认密钥正确且未失效",
		},
		{
			name:        "weread unavailable kind",
			err:         apperr.Of(apperr.KindUserWeReadUnavailable, errors.New("gateway timeout")),
			wantStatus:  http.StatusBadGateway,
			wantCode:    apperr.CodeUserWeReadUnavailable,
			wantMessage: "微信读书服务暂时不可用，请稍后重试",
		},
		{
			name:        "credential unconfigured kind",
			err:         apperr.Of(apperr.KindUserCredentialUnconfigured, nil),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    apperr.CodeUserCredentialUnconfigured,
			wantMessage: "服务端尚未配置密钥加密能力，暂无法绑定微信读书",
		},
		{
			name:        "weread save failed kind",
			err:         apperr.Of(apperr.KindUserWeReadSaveFailed, errors.New("mysql down")),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    apperr.CodeInternalError,
			wantMessage: "保存微信读书密钥失败，请稍后重试",
		},
		{
			name:        "weread unbind failed kind",
			err:         apperr.Of(apperr.KindUserWeReadUnbindFailed, errors.New("mysql down")),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    apperr.CodeInternalError,
			wantMessage: "解除微信读书绑定失败，请稍后重试",
		},
		{
			name:        "unknown raw error falls back to internal",
			err:         errors.New("secret db error"),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    apperr.CodeInternalError,
			wantMessage: defaultInternalErrorMessage,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveHTTPError(tc.err)
			if got.HTTPStatus != tc.wantStatus || got.Code != tc.wantCode || got.Message != tc.wantMessage {
				t.Fatalf("resolveHTTPError() = %+v, want status=%d code=%q msg=%q", got, tc.wantStatus, tc.wantCode, tc.wantMessage)
			}
		})
	}
}
