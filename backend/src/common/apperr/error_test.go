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
}
