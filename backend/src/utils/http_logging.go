package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// MaxHTTPLogBodyBytes 单条 HTTP 日志请求/响应体最大预览字节数（4 KiB）。
	MaxHTTPLogBodyBytes = 4 << 10
	redactedValue       = "***"
)

type loggingRoundTripper struct {
	base   http.RoundTripper
	logger *slog.Logger
}

// HTTPRequestLog 表示脱敏后的标准化 HTTP 请求日志结构（供入站与外部出站日志共用）。
type HTTPRequestLog struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    json.RawMessage   `json:"body,omitempty"`
	RawBody string            `json:"rawBody,omitempty"`
}

// HTTPResponseLog 表示脱敏后的标准化 HTTP 异常响应日志结构（供入站与外部出站日志共用）。
type HTTPResponseLog struct {
	Status  int             `json:"status"`
	Body    json.RawMessage `json:"body,omitempty"`
	RawBody string          `json:"rawBody,omitempty"`
}

// WrapLoggingTransport 包装 http.RoundTripper，统一记录外部 HTTP 请求结构与异常响应结构（JSON 格式，自动脱敏）。
// 若 base 已包装过则直接复用；logger 为 nil 时默认使用 slog.Default()。
func WrapLoggingTransport(base http.RoundTripper, logger *slog.Logger) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	if _, already := base.(*loggingRoundTripper); already {
		return base
	}
	return &loggingRoundTripper{
		base:   base,
		logger: logger,
	}
}

func (t *loggingRoundTripper) activeLogger() *slog.Logger {
	if t != nil && t.logger != nil {
		return t.logger
	}
	return slog.Default()
}

func (t *loggingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if t == nil || t.base == nil || req == nil {
		return http.DefaultTransport.RoundTrip(req)
	}

	reqBodyBytes := PeekRequestBody(req, MaxHTTPLogBodyBytes+1)
	reqLog := BuildHTTPRequestLog(req, reqBodyBytes, true)

	start := time.Now()
	resp, err := t.base.RoundTrip(req)
	durationMs := time.Since(start).Milliseconds()

	logger := t.activeLogger()
	ctx := req.Context()

	if err != nil {
		logger.WarnContext(ctx, "outbound http request failed",
			slog.String("direction", "outbound"),
			slog.Int64("duration_ms", durationMs),
			slog.String("error", err.Error()),
			slog.Any("request", reqLog),
		)
		return nil, err
	}

	if resp == nil {
		return nil, nil
	}

	// 异常响应判定：HTTP 状态码 >= 400，或 2xx JSON 响应中包含非零 errcode/errCode。
	shouldLogResp := resp.StatusCode >= http.StatusBadRequest
	var respPreview []byte
	if shouldLogResp || isJSONContentType(resp.Header.Get("Content-Type")) {
		respPreview = peekAndRestoreResponseBody(resp, MaxHTTPLogBodyBytes+1)
		if !shouldLogResp && hasNonZeroJSONErrCode(respPreview) {
			shouldLogResp = true
		}
	}

	if shouldLogResp {
		respLog := BuildHTTPResponseLog(resp.StatusCode, respPreview)
		logger.WarnContext(ctx, "outbound http abnormal response",
			slog.String("direction", "outbound"),
			slog.Int("status", resp.StatusCode),
			slog.Int64("duration_ms", durationMs),
			slog.Any("request", reqLog),
			slog.Any("response", respLog),
		)
		return resp, nil
	}

	logger.InfoContext(ctx, "outbound http request",
		slog.String("direction", "outbound"),
		slog.Int("status", resp.StatusCode),
		slog.Int64("duration_ms", durationMs),
		slog.Any("request", reqLog),
	)
	return resp, nil
}

// PeekRequestBody 无损预读最多 limit 字节的 HTTP 请求体，并通过 MultiReader 还原给下游继续读取。
func PeekRequestBody(req *http.Request, limit int64) []byte {
	if req == nil || req.Body == nil || req.Body == http.NoBody {
		return nil
	}
	if req.GetBody != nil {
		rc, err := req.GetBody()
		if err != nil || rc == nil {
			return nil
		}
		defer func() { _ = rc.Close() }()
		data, _ := io.ReadAll(io.LimitReader(rc, limit))
		return data
	}
	data, err := io.ReadAll(io.LimitReader(req.Body, limit))
	if err != nil {
		return nil
	}
	req.Body = &restoredReadCloser{
		Reader: io.MultiReader(bytes.NewReader(data), req.Body),
		Closer: req.Body,
	}
	return data
}

func peekAndRestoreResponseBody(resp *http.Response, limit int64) []byte {
	if resp == nil || resp.Body == nil || resp.Body == http.NoBody {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil
	}
	resp.Body = &restoredReadCloser{
		Reader: io.MultiReader(bytes.NewReader(data), resp.Body),
		Closer: resp.Body,
	}
	return data
}

type restoredReadCloser struct {
	io.Reader
	io.Closer
}

// BuildHTTPRequestLog 构造脱敏后的标准化 HTTP 请求日志结构；
// includeQuery 为 false 时仅记录 URL.Path（用于入站日志，彻底规避敏感查询参数泄露）。
func BuildHTTPRequestLog(req *http.Request, body []byte, includeQuery bool) HTTPRequestLog {
	if req == nil {
		return HTTPRequestLog{}
	}
	targetURL := ""
	if includeQuery {
		targetURL = sanitizeLogURL(req.URL)
	} else if req.URL != nil {
		targetURL = req.URL.Path
	}
	out := HTTPRequestLog{
		Method:  req.Method,
		URL:     targetURL,
		Headers: sanitizeLogHeaders(req.Header),
	}
	populateBodyFields(body, &out.Body, &out.RawBody)
	return out
}

// BuildHTTPResponseLog 构造脱敏后的标准化 HTTP 响应日志结构。
func BuildHTTPResponseLog(status int, body []byte) HTTPResponseLog {
	out := HTTPResponseLog{
		Status: status,
	}
	populateBodyFields(body, &out.Body, &out.RawBody)
	return out
}

func populateBodyFields(body []byte, jsonTarget *json.RawMessage, rawTarget *string) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return
	}
	// 超出上限的请求/响应体不输出截断原文：既避免大负载（如思维导图）刷屏，又防止截断 JSON 绕过字段脱敏。
	if len(trimmed) > MaxHTTPLogBodyBytes {
		*rawTarget = fmt.Sprintf("<body omitted: exceeds %d bytes>", MaxHTTPLogBodyBytes)
		return
	}
	if json.Valid(trimmed) {
		var parsed any
		if err := json.Unmarshal(trimmed, &parsed); err == nil {
			redacted := redactSensitiveJSON(parsed)
			if encoded, err := json.Marshal(redacted); err == nil {
				*jsonTarget = encoded
				return
			}
		}
	}
	*rawTarget = strings.ToValidUTF8(string(trimmed), "")
}

func sanitizeLogURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	copied := *u
	copied.User = nil
	if copied.RawQuery != "" {
		q := copied.Query()
		for k := range q {
			if isSensitiveQueryKey(k) {
				q.Set(k, redactedValue)
			}
		}
		copied.RawQuery = q.Encode()
	}
	return copied.String()
}

func sanitizeLogHeaders(headers http.Header) map[string]string {
	if len(headers) == 0 {
		return nil
	}
	out := make(map[string]string, len(headers))
	for k, vals := range headers {
		if len(vals) == 0 {
			continue
		}
		if isSensitiveHeader(k) {
			out[k] = redactedValue
			continue
		}
		out[k] = strings.Join(vals, ", ")
	}
	return out
}

func isSensitiveHeader(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "x-api-key", "x-scheduler-token":
		return true
	default:
		return strings.Contains(lower, "token") || strings.Contains(lower, "secret") || strings.Contains(lower, "key")
	}
}

func isSensitiveQueryKey(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "code", "state":
		return true
	default:
		return isSensitiveJSONKey(lower)
	}
}

func isSensitiveJSONKey(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "app_secret", "client_secret", "secret", "password", "token", "access_token", "refresh_token", "api_key", "apikey", "weread_key", "wereadkey", "cookie", "credential":
		return true
	default:
		return strings.Contains(lower, "secret") ||
			strings.Contains(lower, "password") ||
			strings.Contains(lower, "token") ||
			strings.Contains(lower, "apikey") ||
			strings.Contains(lower, "api_key") ||
			strings.Contains(lower, "wereadkey") ||
			strings.Contains(lower, "weread_key") ||
			strings.Contains(lower, "cookie") ||
			strings.Contains(lower, "credential")
	}
}

func redactSensitiveJSON(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			if isSensitiveJSONKey(k) {
				out[k] = redactedValue
				continue
			}
			out[k] = redactSensitiveJSON(val)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = redactSensitiveJSON(item)
		}
		return out
	default:
		return v
	}
}

func isJSONContentType(ct string) bool {
	lower := strings.ToLower(ct)
	return strings.Contains(lower, "application/json") || strings.Contains(lower, "+json")
}

func hasNonZeroJSONErrCode(body []byte) bool {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return false
	}
	for _, key := range []string{"errcode", "errCode"} {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		var code int
		if err := json.Unmarshal(raw, &code); err == nil && code != 0 {
			return true
		}
	}
	return false
}
