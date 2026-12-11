package auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// DefaultOAuthStateCookieName 定义 OAuth 防 CSRF 短时状态 Cookie 名称。
	DefaultOAuthStateCookieName = "wasteland_oauth_state"
)

// CookieConfig 定义认证会话 Cookie 的协议属性配置。
type CookieConfig struct {
	Name   string
	Secure bool
}

// Validate 校验 Cookie 名称是否符合 RFC 6265 token 规范。
func (c CookieConfig) Validate() error {
	if !utils.IsValidCookieName(c.Name) {
		return fmt.Errorf("invalid cookie name %q", c.Name)
	}
	return nil
}

// ReadSessionCookie 从 HTTP 请求中读取会话 Cookie 原值；未携带时返回空字符串。
func ReadSessionCookie(r *http.Request, cookieName string) string {
	if r == nil || cookieName == "" {
		return ""
	}
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// SetSessionCookie 向 HTTP 响应写入 HttpOnly 会话 Cookie。
// 当 sessionID 为空或 maxAge 非正数时退化为清除 Cookie，避免 Go net/http 省略 Max-Age 形成会话级 Cookie。
func SetSessionCookie(w http.ResponseWriter, cfg CookieConfig, sessionID string, maxAge time.Duration) {
	if sessionID == "" || maxAge <= 0 {
		ClearSessionCookie(w, cfg)
		return
	}

	maxAgeSec := int(maxAge / time.Second)
	if maxAgeSec == 0 {
		maxAgeSec = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cfg.Name,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   maxAgeSec,
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie 向 HTTP 响应写入立即过期的清 Cookie 响应头（Max-Age=0）。
func ClearSessionCookie(w http.ResponseWriter, cfg CookieConfig) {
	http.SetCookie(w, &http.Cookie{
		Name:     cfg.Name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ReadOAuthStateCookie 从 HTTP 回调请求中读取 OAuth 防 CSRF 状态 Cookie。
func ReadOAuthStateCookie(r *http.Request) string {
	return ReadSessionCookie(r, DefaultOAuthStateCookieName)
}

// SetOAuthStateCookie 写入仅对飞书回调路径生效的短时 HttpOnly 状态 Cookie。
func SetOAuthStateCookie(w http.ResponseWriter, secure bool, state string, maxAge time.Duration) {
	if state == "" || maxAge <= 0 {
		ClearOAuthStateCookie(w, secure)
		return
	}

	maxAgeSec := int(maxAge / time.Second)
	if maxAgeSec == 0 {
		maxAgeSec = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     DefaultOAuthStateCookieName,
		Value:    state,
		Path:     LarkCallbackPath,
		MaxAge:   maxAgeSec,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearOAuthStateCookie 立即清除飞书回调路径下的状态 Cookie，防止重放。
func ClearOAuthStateCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     DefaultOAuthStateCookieName,
		Value:    "",
		Path:     LarkCallbackPath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}
