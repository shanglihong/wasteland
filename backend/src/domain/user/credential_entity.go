package user

import (
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// CredentialProvider 表示用户绑定的外部服务凭据渠道枚举。
type CredentialProvider string

const (
	// CredentialProviderWeRead 表示微信读书外部服务凭据渠道。
	CredentialProviderWeRead CredentialProvider = "weread"

	// WeReadAPIKeyPrefix 定义微信读书官方 Skill API Key 的标准前缀。
	WeReadAPIKeyPrefix = "wrk-"

	minWeReadAPIKeyLen         = 8
	maxWeReadAPIKeyLen         = 256
	maxCredentialCiphertextLen = 512
	maxCredentialSecretMaskLen = 64
)

// IsValid 判断外部服务凭据渠道枚举值是否合法。
func (p CredentialProvider) IsValid() bool {
	switch p {
	case CredentialProviderWeRead:
		return true
	default:
		return false
	}
}

// ParseCredentialProvider 规范化并解析外部服务凭据渠道枚举。
func ParseCredentialProvider(raw string) (CredentialProvider, bool) {
	provider := CredentialProvider(strings.ToLower(strings.TrimSpace(raw)))
	return provider, provider.IsValid()
}

// ValidateCredentialSecret 按渠道规则校验并规范化外部服务明文密钥。
func ValidateCredentialSecret(provider CredentialProvider, raw string) (string, error) {
	switch provider {
	case CredentialProviderWeRead:
		return validateWeReadAPIKey(raw)
	default:
		return "", ErrInvalidCredential
	}
}

// MaskCredentialSecret 按渠道规则生成面向前端安全展示的脱敏摘要。
func MaskCredentialSecret(provider CredentialProvider, normalizedSecret string) string {
	switch provider {
	case CredentialProviderWeRead:
		return maskWeReadAPIKey(normalizedSecret)
	default:
		runes := []rune(normalizedSecret)
		if len(runes) <= 4 {
			return "••••"
		}
		return "••••••••" + string(runes[len(runes)-4:])
	}
}

func validateWeReadAPIKey(raw string) (string, error) {
	normalized := strings.TrimSpace(raw)
	if !strings.HasPrefix(normalized, WeReadAPIKeyPrefix) ||
		utf8.RuneCountInString(normalized) < minWeReadAPIKeyLen ||
		!utils.IsStrictToken(normalized, maxWeReadAPIKeyLen) {
		return "", ErrInvalidCredentialSecret
	}
	return normalized, nil
}

func maskWeReadAPIKey(normalizedKey string) string {
	body := strings.TrimPrefix(normalizedKey, WeReadAPIKeyPrefix)
	runes := []rune(body)
	if len(runes) <= 4 {
		return WeReadAPIKeyPrefix + "••••"
	}
	return WeReadAPIKeyPrefix + "••••••••" + string(runes[len(runes)-4:])
}

// Credential 表示用户绑定的通用外部服务凭据子实体（严禁向前端暴露密文或明文）。
type Credential struct {
	ID               uint64
	UserID           string
	Provider         CredentialProvider
	SecretCiphertext string `json:"-"`
	SecretMask       string
	// Secret 为领域服务加载聚合根时按需解密还原的明文密钥（仅限服务端内存流转，不落库、不序列化）。
	Secret    string `json:"-"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// String 返回脱敏后的凭据文本表示，严禁输出明文或密文。
func (c Credential) String() string {
	return fmt.Sprintf("Credential{user_id:%s provider:%s secret_mask:%s}", c.UserID, c.Provider, c.SecretMask)
}

// LogValue 实现 slog.LogValuer 接口，确保结构化日志中仅记录脱敏元数据，严禁泄露明文或密文。
func (c Credential) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("user_id", c.UserID),
		slog.String("provider", string(c.Provider)),
		slog.String("secret_mask", c.SecretMask),
	)
}

// NewCredential 构造并校验合法的外部服务凭据子实体。
func NewCredential(
	userID string,
	provider CredentialProvider,
	secretCiphertext string,
	secretMask string,
	createdAt time.Time,
	updatedAt time.Time,
) (Credential, error) {
	cred := Credential{
		UserID:           strings.TrimSpace(userID),
		Provider:         provider,
		SecretCiphertext: strings.TrimSpace(secretCiphertext),
		SecretMask:       strings.TrimSpace(secretMask),
		CreatedAt:        createdAt.UTC(),
		UpdatedAt:        updatedAt.UTC(),
	}
	if err := cred.Validate(); err != nil {
		return Credential{}, err
	}
	return cred, nil
}

// Validate 校验外部服务凭据子实体的领域不变式。
func (c Credential) Validate() error {
	if !utils.IsStrictToken(c.UserID, maxUserIDLen) ||
		!c.Provider.IsValid() ||
		!utils.IsStrictToken(c.SecretCiphertext, maxCredentialCiphertextLen) ||
		c.SecretMask == "" || utf8.RuneCountInString(c.SecretMask) > maxCredentialSecretMaskLen || utils.HasControlRune(c.SecretMask) ||
		c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
		return ErrInvalidCredential
	}
	return nil
}
