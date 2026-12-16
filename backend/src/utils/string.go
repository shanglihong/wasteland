package utils

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// HasWhitespace 判断字符串中是否包含任意空白字符。
func HasWhitespace(value string) bool {
	return strings.IndexFunc(value, unicode.IsSpace) >= 0
}

// HasControlRune 判断字符串中是否包含任意控制字符。
func HasControlRune(value string) bool {
	return strings.IndexFunc(value, unicode.IsControl) >= 0
}

// HasWhitespaceOrControl 判断字符串中是否包含空白字符或控制字符。
func HasWhitespaceOrControl(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0
}

// IsStrictToken 校验紧凑标识/令牌字符串是否非空、不含空白与控制字符；
// 当 maxLen > 0 时同时校验字节长度与字符数均不超过 maxLen。
func IsStrictToken(value string, maxLen int) bool {
	if value == "" {
		return false
	}
	if maxLen > 0 && (len(value) > maxLen || utf8.RuneCountInString(value) > maxLen) {
		return false
	}
	return !HasWhitespaceOrControl(value)
}

// FirstNonEmpty 返回首个去除首尾空白后非空的字符串。
func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
