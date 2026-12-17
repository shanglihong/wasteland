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

// QuickLinkView 表示面向前端的快捷入口单项视图。
type QuickLinkView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// SearchEngineView 表示面向前端的搜索引擎单项视图。
type SearchEngineView struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	SearchUrlTemplate string `json:"searchUrlTemplate"`
	Placeholder       string `json:"placeholder,omitempty"`
}

// UserPreferencesView 表示返回给前端的用户个人偏好视图；未自定义的字段省略。
type UserPreferencesView struct {
	QuickLinks    *[]QuickLinkView    `json:"quickLinks,omitempty"`
	SearchEngines *[]SearchEngineView `json:"searchEngines,omitempty"`
}

// CurrentUserView 表示返回给前端的当前登录用户最小展示视图模型（严格不含物理 id、status 及第三方身份 ID）。
type CurrentUserView struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Provider    commonauth.Provider  `json:"provider"`
	AvatarURL   string               `json:"avatarUrl,omitempty"`
	Email       string               `json:"email,omitempty"`
	WeRead      WeReadBindingView    `json:"weread"`
	Preferences *UserPreferencesView `json:"preferences,omitempty"`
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

// UpdateQuickLinksReq 表示全量保存当前登录用户快捷入口列表的请求体。
type UpdateQuickLinksReq struct {
	Items []QuickLinkView `json:"items"`
}

// BindErrorCode 指定请求体 JSON 解码失败时统一返回用户域参数错误码。
func (UpdateQuickLinksReq) BindErrorCode() string {
	return apperr.CodeUserInvalidParams
}

// ResetQuickLinksReq 表示恢复快捷入口为系统默认的空请求。
type ResetQuickLinksReq struct{}

// QuickLinksResp 表示保存或恢复快捷入口后的响应（恢复默认时 quickLinks 序列化为 null）。
type QuickLinksResp struct {
	QuickLinks *[]QuickLinkView `json:"quickLinks"`
}

// UpdateSearchEnginesReq 表示全量保存当前登录用户搜索引擎列表的请求体。
type UpdateSearchEnginesReq struct {
	Items []SearchEngineView `json:"items"`
}

// BindErrorCode 指定请求体 JSON 解码失败时统一返回用户域参数错误码。
func (UpdateSearchEnginesReq) BindErrorCode() string {
	return apperr.CodeUserInvalidParams
}

// ResetSearchEnginesReq 表示恢复搜索引擎为系统默认的空请求。
type ResetSearchEnginesReq struct{}

// SearchEnginesResp 表示保存或恢复搜索引擎后的响应（恢复默认时 searchEngines 序列化为 null）。
type SearchEnginesResp struct {
	SearchEngines *[]SearchEngineView `json:"searchEngines"`
}
