package api

import (
	"net/http"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type httpErrorSpec struct {
	HTTPStatus int
	Message    string
}

type resolvedHTTPError struct {
	HTTPStatus int
	Code       string
	Message    string
}

// kindErrorSpecs 集中维护业务错误标识（apperr.Kind）到 HTTP 状态码与面向用户的中文提示文案的映射。
// 协议错误码（Code）统一以 common/apperr 为唯一事实源，避免跨层重复定义。
var kindErrorSpecs = map[apperr.Kind]httpErrorSpec{
	apperr.KindInvalidParams:                    {http.StatusBadRequest, "请求参数无效"},
	apperr.KindEmptyRequestBody:                 {http.StatusBadRequest, "请求体不能为空"},
	apperr.KindInvalidRequestBody:               {http.StatusBadRequest, "请求体 JSON 格式无效"},
	apperr.KindRequestBodyTooLarge:              {http.StatusRequestEntityTooLarge, "请求体过大"},
	apperr.KindAuthInvalidParams:                {http.StatusBadRequest, "登录回调参数无效"},
	apperr.KindAuthRedirectURIMismatch:          {http.StatusBadRequest, "回调地址不在允许的白名单内"},
	apperr.KindAuthInvalidCode:                  {http.StatusUnauthorized, "授权码无效或已过期，请重新扫码登录"},
	apperr.KindAuthStateInvalid:                 {http.StatusBadRequest, "登录校验状态已失效或不匹配，请重新扫码登录"},
	apperr.KindAuthCancelled:                    {http.StatusBadRequest, "飞书授权未完成，请重新扫码登录"},
	apperr.KindAuthUnauthorized:                 {http.StatusUnauthorized, "未登录或会话已失效"},
	apperr.KindAuthProviderError:                {http.StatusBadGateway, "飞书认证服务暂时异常，请稍后重试"},
	apperr.KindAuthProviderUnconfigured:         {http.StatusServiceUnavailable, "飞书登录服务尚未配置"},
	apperr.KindAuthUserDisabled:                 {http.StatusForbidden, "当前账号已被禁用，请联系管理员"},
	apperr.KindAuthServiceFailed:                {http.StatusInternalServerError, "登录服务处理失败，请稍后重试"},
	apperr.KindSessionMiddlewareMisconfigured:   {http.StatusInternalServerError, "服务会话配置异常，请稍后重试"},
	apperr.KindSchedulerUnauthorized:            {http.StatusUnauthorized, "定时任务鉴权失败"},
	apperr.KindUserNotFound:                     {http.StatusNotFound, "指定用户不存在或已禁用"},
	apperr.KindUserInvalidWeReadKey:             {http.StatusBadRequest, "微信读书密钥格式无效，请输入 wrk- 开头的有效密钥"},
	apperr.KindUserWeReadKeyRejected:            {http.StatusBadRequest, "微信读书密钥验证未通过，请确认密钥正确且未失效"},
	apperr.KindUserWeReadUnavailable:            {http.StatusBadGateway, "微信读书服务暂时不可用，请稍后重试"},
	apperr.KindUserCredentialUnconfigured:       {http.StatusServiceUnavailable, "服务端尚未配置密钥加密能力，暂无法绑定微信读书"},
	apperr.KindUserWeReadSaveFailed:             {http.StatusInternalServerError, "保存微信读书密钥失败，请稍后重试"},
	apperr.KindUserWeReadUnbindFailed:           {http.StatusInternalServerError, "解除微信读书绑定失败，请稍后重试"},
	apperr.KindUserInvalidQuickLinks:            {http.StatusBadRequest, "快捷入口配置格式无效，请检查名称、链接与数量限制"},
	apperr.KindUserInvalidSearchEngines:         {http.StatusBadRequest, "搜索引擎配置格式无效，请检查名称、搜索模板与数量限制"},
	apperr.KindUserPreferencesSaveFailed:        {http.StatusInternalServerError, "保存偏好配置失败，请稍后重试"},
	apperr.KindUserPreferencesResetFailed:       {http.StatusInternalServerError, "恢复默认配置失败，请稍后重试"},
	apperr.KindUserServiceFailed:                {http.StatusInternalServerError, "用户服务处理失败，请稍后重试"},
	apperr.KindHotTopicUnavailable:              {http.StatusServiceUnavailable, "热点榜单正在更新中，请稍后重试"},
	apperr.KindHotTopicRefreshInProgress:        {http.StatusConflict, "热点榜单正在刷新中，请勿重复触发"},
	apperr.KindHotTopicServiceFailed:            {http.StatusInternalServerError, "读取热点榜单失败，请稍后重试"},
	apperr.KindHotTopicRefreshFailed:            {http.StatusInternalServerError, "刷新热点榜单失败，请稍后重试"},
	apperr.KindReadingRankUnavailable:           {http.StatusServiceUnavailable, "阅读榜单正在更新中，请稍后重试"},
	apperr.KindReadingRankRefreshInProgress:     {http.StatusConflict, "阅读榜单正在刷新中，请勿重复触发"},
	apperr.KindReadingRankServiceFailed:         {http.StatusInternalServerError, "读取阅读榜单失败，请稍后重试"},
	apperr.KindReadingRankRefreshFailed:         {http.StatusInternalServerError, "刷新阅读榜单失败，请稍后重试"},
	apperr.KindReadingWeReadUnbound:             {http.StatusBadRequest, "尚未绑定微信读书密钥，请先前往设置完成绑定"},
	apperr.KindReadingWeReadKeyInvalid:          {http.StatusBadRequest, "微信读书密钥已失效，请前往设置重新绑定"},
	apperr.KindReadingWeReadUnavailable:         {http.StatusServiceUnavailable, "微信读书服务暂时不可用，请稍后重试"},
	apperr.KindReadingWeReadBookNotFound:        {http.StatusNotFound, "未在你的微信读书书架中找到该书籍"},
	apperr.KindReadingBookNotFound:              {http.StatusNotFound, "书架中不存在该书籍"},
	apperr.KindReadingBookAlreadyInShelf:        {http.StatusConflict, "该书籍已在书架中，请勿重复添加"},
	apperr.KindReadingBooksLimitExceeded:        {http.StatusBadRequest, "同时在读书籍数量已达上限，请先将已有书籍标记为已完成或移除后再添加"},
	apperr.KindReadingTagNotFound:               {http.StatusNotFound, "指定书架标签不存在"},
	apperr.KindReadingTagAlreadyExists:          {http.StatusConflict, "同名书架标签已存在"},
	apperr.KindReadingTagsLimitExceeded:         {http.StatusBadRequest, "自定义标签数量已达上限，请先删除不需要的标签"},
	apperr.KindReadingConceptNotFound:           {http.StatusNotFound, "指定核心概念不存在"},
	apperr.KindReadingConceptAlreadyExists:      {http.StatusConflict, "本书已存在同名核心概念"},
	apperr.KindReadingConceptsLimitExceeded:     {http.StatusBadRequest, "本书核心概念数量已达上限，请先清理后再添加"},
	apperr.KindReadingMindmapVersionConflict:    {http.StatusConflict, "思维导图已在其他页面更新，请刷新或覆盖保存"},
	apperr.KindReadingNotesSyncInProgress:       {http.StatusConflict, "笔记正在同步中，请稍后再试"},
	apperr.KindReadingNotesSyncFailed:           {http.StatusInternalServerError, "同步外部笔记失败，请稍后重试"},
	apperr.KindReadingNoteFolderNotFound:        {http.StatusNotFound, "指定碎片目录不存在"},
	apperr.KindReadingNoteFolderAlreadyExists:   {http.StatusConflict, "本书已存在同名碎片目录"},
	apperr.KindReadingNoteFolderNotEmpty:        {http.StatusConflict, "该目录下仍有碎片笔记，请先清空或迁移后再删除"},
	apperr.KindReadingNoteHeadingNotFound:       {http.StatusNotFound, "指定目录小节标题不存在"},
	apperr.KindReadingNoteNotFound:              {http.StatusNotFound, "指定碎片笔记不存在"},
	apperr.KindReadingShelfServiceFailed:        {http.StatusInternalServerError, "书架服务处理失败，请稍后重试"},
	apperr.KindReadingProgressRefreshInProgress: {http.StatusConflict, "阅读进度正在刷新中，请勿重复触发"},
	apperr.KindReadingProgressServiceFailed:     {http.StatusInternalServerError, "读取阅读进度失败，请稍后重试"},
	apperr.KindReadingProgressRefreshFailed:     {http.StatusInternalServerError, "刷新阅读进度失败，请稍后重试"},
	apperr.KindLanTransferInvalidRoomCode:       {http.StatusBadRequest, "房间码格式无效，请输入 6 位字母或数字"},
	apperr.KindLanTransferRoomNotFound:          {http.StatusNotFound, "房间不存在或已过期关闭"},
	apperr.KindLanTransferLanOnly:               {http.StatusForbidden, "当前设备与房主不在同一局域网，无法加入房间"},
	apperr.KindLanTransferForbidden:             {http.StatusForbidden, "仅房主有权解散该房间"},
	apperr.KindLanTransferRoomLimitExceeded:     {http.StatusConflict, "房间数量或在线人数已达上限，请稍后再试"},
	apperr.KindLanTransferPeerNotFound:          {http.StatusNotFound, "目标设备不在线或不在当前房间"},
	apperr.KindLanTransferInvalidSignal:         {http.StatusBadRequest, "信令消息格式无效"},
	apperr.KindInternal:                         {http.StatusInternalServerError, defaultInternalErrorMessage},
}

// ResolveError 将任意应用层或业务错误按驱动层唯一事实源查表解析为标准 HTTP 状态码、协议错误码与中文提示文案。
func ResolveError(err error) (httpStatus int, code string, message string) {
	resolved := resolveHTTPError(err)
	return resolved.HTTPStatus, resolved.Code, resolved.Message
}

func resolveHTTPError(err error) resolvedHTTPError {
	resolved := resolvedHTTPError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       apperr.CodeInternalError,
		Message:    defaultInternalErrorMessage,
	}
	appErr, ok := apperr.As(err)
	if !ok {
		return resolved
	}
	if spec, found := kindErrorSpecs[appErr.Kind]; found {
		resolved.HTTPStatus = spec.HTTPStatus
		resolved.Message = spec.Message
	}
	if appErr.HTTPStatus >= 400 && appErr.HTTPStatus <= 599 {
		resolved.HTTPStatus = appErr.HTTPStatus
	}
	if appErr.Code != "" {
		resolved.Code = appErr.Code
	}
	if appErr.Message != "" {
		resolved.Message = appErr.Message
	}
	return resolved
}
