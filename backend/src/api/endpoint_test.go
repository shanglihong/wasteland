package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type echoReq struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type authEchoReq struct {
	Name string `json:"name"`
}

func (authEchoReq) BindErrorCode() string {
	return apperr.CodeAuthInvalidParams
}

type echoResp struct {
	Greeting string `json:"greeting"`
	Age      int    `json:"age,omitempty"`
}

func TestHandleJSONBindingAndErrors(t *testing.T) {
	router, err := NewRouter(gin.TestMode, nil)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	router.POST("/echo", Handle(func(_ context.Context, req echoReq) (echoResp, error) {
		return echoResp{Greeting: "hello " + req.Name, Age: req.Age}, nil
	}))
	router.POST("/auth-echo", Handle(func(_ context.Context, req authEchoReq) (echoResp, error) {
		return echoResp{Greeting: req.Name}, nil
	}))
	router.POST("/biz-err", Handle(func(_ context.Context, _ struct{}) (struct{}, error) {
		return struct{}{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录", errors.New("secret"))
	}))
	router.POST("/no-content", Handle(func(_ context.Context, _ struct{}) (struct{}, error) {
		return struct{}{}, nil
	}))
	router.POST("/nil-fn", Handle[struct{}, struct{}](nil))

	// 正常 JSON 请求与通用 Response 响应
	postReq := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"name":"alice","age":20}`))
	postReq.Header.Set("Content-Type", "application/json")
	postRec := httptest.NewRecorder()
	router.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST /echo status = %d, want 200, body=%s", postRec.Code, postRec.Body.String())
	}
	var got struct {
		Code string   `json:"code"`
		Data echoResp `json:"data"`
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	if got.Code != CodeOK || got.Data.Greeting != "hello alice" || got.Data.Age != 20 {
		t.Fatalf("unexpected POST /echo response: %+v", got)
	}

	// 默认 JSON 解析失败返回 INVALID_PARAMS
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{broken`)))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad json status = %d, want 400", badRec.Code)
	}
	var badBody ResponseErr
	if err := json.Unmarshal(badRec.Body.Bytes(), &badBody); err != nil {
		t.Fatalf("json.Unmarshal(bad json) failed: %v", err)
	}
	if badBody.Code != apperr.CodeInvalidParams || badBody.Message == "" {
		t.Fatalf("bad json body = %+v, want code=%q", badBody, apperr.CodeInvalidParams)
	}

	// 自定义 BindErrorCode() 生效，且拒绝空体、损坏与拼接 JSON
	for _, raw := range []string{"", "{broken", `{"name":"a"}{"extra":1}`} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth-echo", strings.NewReader(raw)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body=%q status = %d, want 400", raw, rec.Code)
		}
		var body ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body=%q json.Unmarshal() failed: %v", raw, err)
		}
		if body.Code != apperr.CodeAuthInvalidParams || body.Message == "" {
			t.Fatalf("body=%q errResp = %+v, want code=%q", raw, body, apperr.CodeAuthInvalidParams)
		}
	}

	// 超大请求体返回 413 REQUEST_BODY_TOO_LARGE
	oversizedBody := `{"name":"` + strings.Repeat("a", int(defaultMaxJSONBodyBytes)+128) + `"}`
	bigRec := httptest.NewRecorder()
	router.ServeHTTP(bigRec, httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(oversizedBody)))
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized json status = %d, want 413, body=%s", bigRec.Code, bigRec.Body.String())
	}
	var bigBody ResponseErr
	if err := json.Unmarshal(bigRec.Body.Bytes(), &bigBody); err != nil {
		t.Fatalf("json.Unmarshal(oversized json) failed: %v", err)
	}
	if bigBody.Code != apperr.CodeRequestBodyTooLarge || bigBody.Message == "" {
		t.Fatalf("oversized json body = %+v, want code=%q", bigBody, apperr.CodeRequestBodyTooLarge)
	}

	// 业务错误不泄露底层 Cause
	bizRec := httptest.NewRecorder()
	router.ServeHTTP(bizRec, httptest.NewRequest(http.MethodPost, "/biz-err", nil))
	if bizRec.Code != http.StatusUnauthorized || strings.Contains(bizRec.Body.String(), "secret") {
		t.Fatalf("/biz-err = (%d, %s)", bizRec.Code, bizRec.Body.String())
	}
	var bizBody ResponseErr
	if err := json.Unmarshal(bizRec.Body.Bytes(), &bizBody); err != nil {
		t.Fatalf("json.Unmarshal(/biz-err) failed: %v", err)
	}
	if bizBody.Code != apperr.CodeAuthUnauthorized || bizBody.Message != "未登录" {
		t.Fatalf("unexpected /biz-err body: %+v", bizBody)
	}

	// 空响应结构体返回 200 OK 且省略 data 字段
	ncRec := httptest.NewRecorder()
	router.ServeHTTP(ncRec, httptest.NewRequest(http.MethodPost, "/no-content", nil))
	if ncRec.Code != http.StatusOK {
		t.Fatalf("/no-content status = %d, want 200, body=%q", ncRec.Code, ncRec.Body.String())
	}
	var emptyResp map[string]any
	if err := json.Unmarshal(ncRec.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("json.Unmarshal(/no-content) failed: %v", err)
	}
	if emptyResp["code"] != CodeOK || len(emptyResp) != 1 {
		t.Fatalf("unexpected empty response body: %+v", emptyResp)
	}

	// nil fn 安全返 500
	nilRec := httptest.NewRecorder()
	router.ServeHTTP(nilRec, httptest.NewRequest(http.MethodPost, "/nil-fn", nil))
	if nilRec.Code != http.StatusInternalServerError {
		t.Fatalf("/nil-fn status = %d, want 500", nilRec.Code)
	}
}

func TestHasJSONFieldsEdgeCases(t *testing.T) {
	type ignoredOnly struct {
		Hidden string `json:"-"`
	}
	type withOptionTag struct {
		Value string `json:"value,omitempty"`
	}
	type embeddedBase struct {
		ID string `json:"id"`
	}
	type withAnonymous struct {
		embeddedBase
	}
	type selfEmbedded struct {
		*selfEmbedded
	}

	if hasJSONFields(reflect.TypeFor[struct{}]()) {
		t.Fatal("empty struct expected false")
	}
	if hasJSONFields(reflect.TypeFor[ignoredOnly]()) {
		t.Fatal("json:\"-\" only struct expected false")
	}
	if !hasJSONFields(reflect.TypeFor[withOptionTag]()) {
		t.Fatal("struct with json option tag expected true")
	}
	if !hasJSONFields(reflect.TypeFor[withAnonymous]()) {
		t.Fatal("struct with anonymous embedded fields expected true")
	}
	if hasJSONFields(reflect.TypeFor[selfEmbedded]()) {
		t.Fatal("self-embedded empty struct expected false")
	}
	if !hasJSONFields(reflect.TypeFor[time.Time]()) {
		t.Fatal("time.Time (json.Marshaler) expected true")
	}
}
