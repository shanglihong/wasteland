package user

import (
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// CurrentUserReq 表示查询当前登录用户主档的应用层空请求（身份从标准 context 读取）。
type CurrentUserReq struct{}

// WeReadBindingView 表示返回给前端的微信读书密钥脱敏绑定状态视图（严禁包含明文或密文密钥）。
type WeReadBindingView struct {
	Bound     bool   `json:"bound"`
	KeyMask   string `json:"keyMask,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// CurrentUserView 表示返回给前端的当前登录用户最小展示视图模型（严格不含物理 id、status 及第三方身份 ID）。
type CurrentUserView struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Provider  commonauth.Provider `json:"provider"`
	AvatarURL string              `json:"avatarUrl,omitempty"`
	Email     string              `json:"email,omitempty"`
	WeRead    WeReadBindingView   `json:"weread"`
}

// CurrentUserResp 表示当前登录用户的最小展示视图响应。
type CurrentUserResp struct {
	User CurrentUserView `json:"user"`
}

// BindWeReadReq 表示当前登录用户绑定或更换微信读书 Skill 密钥的请求体。
type BindWeReadReq struct {
	APIKey string `json:"apiKey"`
}

// BindErrorCode 指定请求体 JSON 解码失败时统一返回用户域参数错误码。
func (BindWeReadReq) BindErrorCode() string {
	return apperr.CodeUserInvalidParams
}

// UnbindWeReadReq 表示解除当前登录用户微信读书密钥绑定的空请求。
type UnbindWeReadReq struct{}

// WeReadBindingResp 表示绑定、更新或解除微信读书密钥后的状态响应。
type WeReadBindingResp struct {
	WeRead WeReadBindingView `json:"weread"`
}
