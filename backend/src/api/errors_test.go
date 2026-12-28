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
			name:        "invalid quick links kind",
			err:         apperr.Of(apperr.KindUserInvalidQuickLinks, errors.New("too many")),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeUserInvalidParams,
			wantMessage: "快捷入口配置格式无效，请检查名称、链接与数量限制",
		},
		{
			name:        "invalid search engines kind",
			err:         apperr.Of(apperr.KindUserInvalidSearchEngines, errors.New("missing query")),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeUserInvalidParams,
			wantMessage: "搜索引擎配置格式无效，请检查名称、搜索模板与数量限制",
		},
		{
			name:        "preferences save failed kind",
			err:         apperr.Of(apperr.KindUserPreferencesSaveFailed, errors.New("mysql down")),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    apperr.CodeInternalError,
			wantMessage: "保存偏好配置失败，请稍后重试",
		},
		{
			name:        "preferences reset failed kind",
			err:         apperr.Of(apperr.KindUserPreferencesResetFailed, errors.New("mysql down")),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    apperr.CodeInternalError,
			wantMessage: "恢复默认配置失败，请稍后重试",
		},
		{
			name:        "auth user disabled kind",
			err:         apperr.Of(apperr.KindAuthUserDisabled, nil),
			wantStatus:  http.StatusForbidden,
			wantCode:    apperr.CodeAuthUserDisabled,
			wantMessage: "当前账号已被禁用，请联系管理员",
		},
		{
			name:        "auth provider error kind",
			err:         apperr.Of(apperr.KindAuthProviderError, nil),
			wantStatus:  http.StatusBadGateway,
			wantCode:    apperr.CodeAuthProviderError,
			wantMessage: "飞书认证服务暂时异常，请稍后重试",
		},
		{
			name:        "hot topic unavailable kind",
			err:         apperr.Of(apperr.KindHotTopicUnavailable, nil),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    apperr.CodeHotTopicUnavailable,
			wantMessage: "热点榜单正在更新中，请稍后重试",
		},
		{
			name:        "hot topic refresh in progress kind",
			err:         apperr.Of(apperr.KindHotTopicRefreshInProgress, nil),
			wantStatus:  http.StatusConflict,
			wantCode:    apperr.CodeHotTopicRefreshInProgress,
			wantMessage: "热点榜单正在刷新中，请勿重复触发",
		},
		{
			name:        "reading rank unavailable kind",
			err:         apperr.Of(apperr.KindReadingRankUnavailable, nil),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    apperr.CodeReadingRankUnavailable,
			wantMessage: "阅读榜单正在更新中，请稍后重试",
		},
		{
			name:        "reading rank refresh in progress kind",
			err:         apperr.Of(apperr.KindReadingRankRefreshInProgress, nil),
			wantStatus:  http.StatusConflict,
			wantCode:    apperr.CodeReadingRankRefreshInProgress,
			wantMessage: "阅读榜单正在刷新中，请勿重复触发",
		},
		{
			name:        "reading weread unbound kind",
			err:         apperr.Of(apperr.KindReadingWeReadUnbound, nil),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeReadingWeReadUnbound,
			wantMessage: "尚未绑定微信读书密钥，请先前往设置完成绑定",
		},
		{
			name:        "reading weread key invalid kind",
			err:         apperr.Of(apperr.KindReadingWeReadKeyInvalid, nil),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeReadingWeReadKeyInvalid,
			wantMessage: "微信读书密钥已失效，请前往设置重新绑定",
		},
		{
			name:        "reading weread unavailable kind",
			err:         apperr.Of(apperr.KindReadingWeReadUnavailable, nil),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    apperr.CodeReadingWeReadUnavailable,
			wantMessage: "微信读书服务暂时不可用，请稍后重试",
		},
		{
			name:        "reading weread book not found kind",
			err:         apperr.Of(apperr.KindReadingWeReadBookNotFound, nil),
			wantStatus:  http.StatusNotFound,
			wantCode:    apperr.CodeReadingWeReadBookNotFound,
			wantMessage: "未在你的微信读书书架中找到该书籍",
		},
		{
			name:        "reading book not found kind",
			err:         apperr.Of(apperr.KindReadingBookNotFound, nil),
			wantStatus:  http.StatusNotFound,
			wantCode:    apperr.CodeReadingBookNotFound,
			wantMessage: "书架中不存在该书籍",
		},
		{
			name:        "reading book already in shelf kind",
			err:         apperr.Of(apperr.KindReadingBookAlreadyInShelf, nil),
			wantStatus:  http.StatusConflict,
			wantCode:    apperr.CodeReadingBookAlreadyInShelf,
			wantMessage: "该书籍已在书架中，请勿重复添加",
		},
		{
			name:        "reading book weread not finished kind",
			err:         apperr.Of(apperr.KindReadingBookWeReadNotFinished, nil),
			wantStatus:  http.StatusBadRequest,
			wantCode:    apperr.CodeReadingBookWeReadNotFinished,
			wantMessage: "微信读书尚未读完，暂不能将书架状态切换为已完成",
		},
		{
			name:        "reading tag not found kind",
			err:         apperr.Of(apperr.KindReadingTagNotFound, nil),
			wantStatus:  http.StatusNotFound,
			wantCode:    apperr.CodeReadingTagNotFound,
			wantMessage: "指定书架标签不存在",
		},
		{
			name:        "reading tag already exists kind",
			err:         apperr.Of(apperr.KindReadingTagAlreadyExists, nil),
			wantStatus:  http.StatusConflict,
			wantCode:    apperr.CodeReadingTagAlreadyExists,
			wantMessage: "同名书架标签已存在",
		},
		{
			name:        "reading progress unavailable kind",
			err:         apperr.Of(apperr.KindReadingProgressUnavailable, nil),
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    apperr.CodeReadingProgressUnavailable,
			wantMessage: "阅读进度正在同步中，请稍后查看",
		},
		{
			name:        "reading progress refresh in progress kind",
			err:         apperr.Of(apperr.KindReadingProgressRefreshInProgress, nil),
			wantStatus:  http.StatusConflict,
			wantCode:    apperr.CodeReadingProgressRefreshInProgress,
			wantMessage: "阅读进度正在刷新中，请勿重复触发",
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

func TestAllApperrKindsMappedInKindErrorSpecs(t *testing.T) {
	allKinds := apperr.AllKinds()
	if len(allKinds) == 0 {
		t.Fatal("apperr.AllKinds() must not be empty")
	}
	for _, kind := range allKinds {
		spec, ok := kindErrorSpecs[kind]
		if !ok {
			t.Errorf("apperr.Kind %q is missing in api.kindErrorSpecs", kind)
			continue
		}
		if spec.HTTPStatus < 400 || spec.HTTPStatus > 599 {
			t.Errorf("apperr.Kind %q has invalid HTTP status %d", kind, spec.HTTPStatus)
		}
		if spec.Message == "" {
			t.Errorf("apperr.Kind %q has empty message in api.kindErrorSpecs", kind)
		}
		resolved := resolveHTTPError(apperr.Of(kind, nil))
		if resolved.HTTPStatus != spec.HTTPStatus || resolved.Message != spec.Message || resolved.Code == "" {
			t.Errorf("resolveHTTPError(%q) = %+v, want status=%d msg=%q", kind, resolved, spec.HTTPStatus, spec.Message)
		}
	}
}
