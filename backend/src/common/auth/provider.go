package auth

import "strings"

// Provider 定义系统支持的登录渠道枚举。
type Provider string

const (
	ProviderFeishu Provider = "feishu"
	ProviderWechat Provider = "wechat"
)

// IsValid 判断登录渠道枚举值是否在系统支持范围内。
func (p Provider) IsValid() bool {
	switch p {
	case ProviderFeishu, ProviderWechat:
		return true
	default:
		return false
	}
}

// ParseProvider 规范化并解析登录渠道字符串。
func ParseProvider(raw string) (Provider, bool) {
	provider := Provider(strings.ToLower(strings.TrimSpace(raw)))
	return provider, provider.IsValid()
}
