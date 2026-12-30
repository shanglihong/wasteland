package utils

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestWrapLoggingTransport_RedactsAndRestoresBodies(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	var receivedReqBody string
	rt := WrapLoggingTransport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read request body: %v", err)
		}
		receivedReqBody = string(b)
		return &http.Response{
			StatusCode: 499,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"errcode":-2003,"errmsg":"invalid api_name"}`)),
		}, nil
	}), logger)

	req, err := http.NewRequest(http.MethodPost, "https://i.weread.qq.com/api/agent/gateway?token=secret_q", strings.NewReader(`{"api_name":"/review/list/mine","app_secret":"top_secret","bookId":"123"}`))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer wrk-plain-secret-key")
	req.Header.Set("Content-Type", "application/json")

	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// 确认原始请求体和响应体均完整无损送达
	if !strings.Contains(receivedReqBody, `"app_secret":"top_secret"`) {
		t.Fatalf("upstream did not receive intact request body: %s", receivedReqBody)
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if string(respBody) != `{"errcode":-2003,"errmsg":"invalid api_name"}` {
		t.Fatalf("caller did not receive intact response body: %s", string(respBody))
	}

	logOutput := logBuf.String()
	// 确认敏感信息全部脱敏
	for _, secret := range []string{"wrk-plain-secret-key", "top_secret", "secret_q"} {
		if strings.Contains(logOutput, secret) {
			t.Fatalf("log leaked sensitive value %q: %s", secret, logOutput)
		}
	}
	// 确认打印了方向标识、原生嵌套 JSON 请求结构与异常响应结构（无双重转义反斜杠）
	if !strings.Contains(logOutput, `"direction":"outbound"`) || !strings.Contains(logOutput, `"outbound http abnormal response"`) {
		t.Fatalf("expected outbound direction and abnormal response message, got: %s", logOutput)
	}
	if strings.Contains(logOutput, `\"method\"`) || !strings.Contains(logOutput, `"method":"POST"`) || !strings.Contains(logOutput, `"errcode":-2003`) {
		t.Fatalf("expected unescaped nested JSON log output, got: %s", logOutput)
	}

	// 验证超过 4KiB 且包含敏感字段的 JSON 体不会被截断明文泄露
	oversized := `{"secret":"must_not_leak","pad":"` + strings.Repeat("a", MaxHTTPLogBodyBytes+100) + `"}`
	reqLog := BuildHTTPRequestLog(req, []byte(oversized), false)
	if strings.Contains(reqLog.RawBody, "must_not_leak") || !strings.Contains(reqLog.RawBody, "body omitted") {
		t.Fatalf("oversized body should be omitted to prevent redaction bypass, got: %+v", reqLog)
	}
}
