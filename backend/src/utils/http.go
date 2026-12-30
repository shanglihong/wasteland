package utils

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const (
	drainBodyLimitBytes int64 = 4 << 10
	maxPublicFetchHops        = 5
)

// ErrHTTPBodyTooLarge 表示 HTTP 响应体字节数超出允许上限。
var ErrHTTPBodyTooLarge = errors.New("http response body exceeds size limit")

// CloneNoRedirectClient 安全拷贝 HTTP 客户端，补齐默认超时并默认禁止 3xx 自动重定向以防凭据泄露。
func CloneNoRedirectClient(base *http.Client, defaultTimeout time.Duration) *http.Client {
	var copied http.Client
	if base != nil {
		copied = *base
	}
	if copied.Timeout <= 0 && defaultTimeout > 0 {
		copied.Timeout = defaultTimeout
	}
	if copied.CheckRedirect == nil {
		copied.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	copied.Transport = WrapLoggingTransport(copied.Transport, nil)
	return &copied
}

// DrainAndClose 排空少量尾部数据并关闭 HTTP 响应体，保障底层连接复用且不泄露句柄。
func DrainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, drainBodyLimitBytes))
	_ = body.Close()
}

// ReadLimitedBody 按上限安全读取 HTTP 响应体，并在结束时排空少量尾部数据后关闭连接句柄。
func ReadLimitedBody(body io.ReadCloser, maxBytes int64) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	defer DrainAndClose(body)

	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w (%d bytes)", ErrHTTPBodyTooLarge, maxBytes)
	}
	return data, nil
}

// ParseHTTPURL 解析并校验绝对 HTTP/HTTPS URL（要求非空、含 Host 且协议为 http 或 https）。
func ParseHTTPURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("url must not be empty")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("invalid http url %q", raw)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme %q", parsed.Scheme)
	}
	return parsed, nil
}

// SanitizeHTTPURL 校验并清洗外部 HTTP/HTTPS 链接；allowProtocolRelative 为 true 时自动为 "//" 补全 https 协议。
func SanitizeHTTPURL(raw string, allowProtocolRelative bool) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if allowProtocolRelative && strings.HasPrefix(trimmed, "//") {
		trimmed = "https:" + trimmed
	}
	if _, err := ParseHTTPURL(trimmed); err != nil {
		return ""
	}
	return trimmed
}

// CheckPublicFetchRedirect 限制公开内容抓取客户端的 3xx 重定向行为：
// 最多跟随 5 跳，仅允许 http/https 协议，并拒绝跳向 localhost、回环、私网、链路本地或未指定 IP 字面量。
func CheckPublicFetchRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxPublicFetchHops {
		return fmt.Errorf("stopped after %d redirects", maxPublicFetchHops)
	}
	if req == nil || req.URL == nil {
		return errors.New("redirect target url is empty")
	}
	scheme := strings.ToLower(req.URL.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("redirect to unsupported scheme %q is not allowed", req.URL.Scheme)
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(req.URL.Hostname()), "."))
	if host == "" {
		return errors.New("redirect target host is empty")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("redirect to local host %q is not allowed", host)
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		addr = addr.Unmap()
		if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified() {
			return fmt.Errorf("redirect to non-public ip %q is not allowed", host)
		}
	}
	return nil
}
