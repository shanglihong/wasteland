package apperr

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestErrorJSONAndUnwrap(t *testing.T) {
	rootErr := errors.New("secret db error")
	err := Unauthorized(CodeAuthInvalidCode, "授权码无效或已过期，请重新扫码登录", rootErr)

	if !errors.Is(err, rootErr) {
		t.Fatal("expected errors.Is to match wrapped cause")
	}

	extracted, ok := As(err)
	if !ok || extracted.HTTPStatus != http.StatusUnauthorized || extracted.Code != CodeAuthInvalidCode {
		t.Fatalf("unexpected extracted error: ok=%v err=%+v", ok, extracted)
	}

	raw, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		t.Fatalf("json.Marshal() unexpected error: %v", marshalErr)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() unexpected error: %v", err)
	}
	if len(decoded) != 2 || decoded["code"] != CodeAuthInvalidCode || decoded["message"] != "授权码无效或已过期，请重新扫码登录" {
		t.Fatalf("unexpected serialized apperr payload: %+v", decoded)
	}

	var typedNil *Error
	if got, ok := As(typedNil); ok || got != nil {
		t.Fatalf("As(typedNil) = (%v, %v), want (nil, false)", got, ok)
	}

	unavail := ServiceUnavailable(CodeAuthProviderUnconfigured, "飞书登录服务尚未配置", nil)
	if unavail.HTTPStatus != http.StatusServiceUnavailable || unavail.Code != CodeAuthProviderUnconfigured {
		t.Fatalf("unexpected ServiceUnavailable error: %+v", unavail)
	}

	forbidden := Forbidden(CodeAuthUserDisabled, "账号已被禁用", nil)
	if forbidden.HTTPStatus != http.StatusForbidden || forbidden.Code != CodeAuthUserDisabled {
		t.Fatalf("unexpected Forbidden error: %+v", forbidden)
	}

	notFound := NotFound(CodeUserNotFound, "用户不存在", nil)
	if notFound.HTTPStatus != http.StatusNotFound || notFound.Code != CodeUserNotFound {
		t.Fatalf("unexpected NotFound error: %+v", notFound)
	}

	conflict := Conflict(CodeUserIdentityConflict, "第三方身份已绑定", nil)
	if conflict.HTTPStatus != http.StatusConflict || conflict.Code != CodeUserIdentityConflict {
		t.Fatalf("unexpected Conflict error: %+v", conflict)
	}
}

func TestErrorOfAndIsKind(t *testing.T) {
	rootErr := errors.New("invalid prefix")
	err := Of(KindUserInvalidWeReadKey, rootErr)

	if !IsKind(err, KindUserInvalidWeReadKey) {
		t.Fatalf("expected IsKind(KindUserInvalidWeReadKey) to be true, got %+v", err)
	}
	if IsKind(err, KindAuthUnauthorized) {
		t.Fatal("expected IsKind(KindAuthUnauthorized) to be false")
	}
	if err.Code != CodeUserInvalidParams || err.HTTPStatus != 0 || err.Message != "" {
		t.Fatalf("expected protocol-agnostic error from Of(), got %+v", err)
	}
	if !errors.Is(err, rootErr) {
		t.Fatal("expected errors.Is to match wrapped cause")
	}
	if got := err.Error(); got != "USER_INVALID_PARAMS: invalid prefix" {
		t.Fatalf("Error() = %q, want %q", got, "USER_INVALID_PARAMS: invalid prefix")
	}
}
