# 首页极简搜索页实现文档

参考 Infinity 新标签页的极简体验，实现纯前端搜索首页：居中偏上展示实时时钟与深色通透毛玻璃搜索栏，默认百度搜索，支持切换常用搜索引擎并在新标签页打开结果。

## 1. 功能与交互规范

### 1.1 内置搜索引擎

默认引擎为百度（`baidu`），选中结果持久化至 `localStorage`（键名 `wasteland:search-engine`，读写均做异常兜底以兼容隐私模式）。

| ID | 名称 | 占位文案 | 搜索 URL 模板 |
| :--- | :--- | :--- | :--- |
| `baidu` | 百度（默认） | 百度一下，你就知道 | `https://www.baidu.com/s?wd={query}` |
| `bing` | Bing | 使用 Bing 搜索... | `https://www.bing.com/search?q={query}` |
| `google` | Google | 在 Google 上搜索... | `https://www.google.com/search?q={query}` |
| `github` | GitHub | 搜索 GitHub 仓库与代码... | `https://github.com/search?q={query}` |
| `zhihu` | 知乎 | 搜索知乎问答与文章... | `https://www.zhihu.com/search?type=content&q={query}` |
| `bilibili` | Bilibili | 搜索 Bilibili 视频与 UP 主... | `https://search.bilibili.com/all?keyword={query}` |

### 1.2 核心交互与无障碍约束

- **聚焦与快捷键**：页面加载默认聚焦输入框；非可编辑元素（排除 `INPUT`、`TEXTAREA`、`SELECT`、`contentEditable`）下按 `/` 快速聚焦。
- **输入与提交**：输入非空时展示清空按钮；处理中文输入法 `compositionstart` / `compositionend` 状态防止选词回车误提交；提交时对关键词 `trim()` 并 `encodeURIComponent()`，以 `window.open(url, '_blank', 'noopener,noreferrer')` 在新标签页打开（空白输入不跳转）。
- **引擎菜单控制**：仅在菜单展开时挂载全局 `pointerdown`（兼容鼠标与触屏）与 `Escape` 监听，点击外部或按 `Esc` 收起菜单；选定后自动聚焦输入框。
- **ARIA 语义**：触发按钮通过 `aria-controls` 关联 `ul[role="listbox"]`，`li` 标记 `role="presentation"`，实际交互 `<button>` 承载 `role="option"` 与 `aria-selected`。
- **实时时钟**：展示 `HH:mm:ss` 与中文日期星期（如 `12月9日 星期三`）；按 `1000 - (Date.now() % 1000)` 递归 `setTimeout` 整秒对齐防跳秒，并监听 `visibilitychange` 在标签页切回前台时立即校准；提供 `metaSlot` 副行插槽承载天气挂件，保持主时间绝对居中。
- **实时天气**：融合在日期同一行右侧，每次进入页面请求一次浏览器定位并调用 Open-Meteo 实时查询（免 API Key、无缓存、无弹层交互）；仅在授权定位且查询成功后，以轻柔淡入展示彩色扁平天气图标与当前温度（`· [图标] 18°`），未授权或失败时不展示。
- **常用网站快捷入口**：位于搜索框下方亲密分组内，默认内置 `Bilibili`、`樱花动漫`、`微信读书` 三个快捷入口，登录后支持在设置页「快捷入口」自由增删改、拖拽/按钮排序与一键恢复默认（配置随账号云端同步，主动清空时首页自动留白）；采用去外投影的轻薄独立流式胶囊（内置项沿用定制 SVG、自定义站点自动加载 Favicon 并回退首字彩色徽章、`--glass-pill-*` 轻烟熏微玻璃 + `blur(16px)`），天然适配多链接换行且清晰隔绝壁纸纹理，点击均在新标签页打开（`noopener,noreferrer`），悬停柔和提亮无弹跳位移。
- **每日壁纸与一键切换**：默认加载国内 Bing 镜像 1920 每日壁纸并附带国内风景 API 多源主备降级（支持 `VITE_HOME_BG_URL` 覆盖首位），顶栏右上角提供与其余顶部按钮等高同材质的圆形切换按钮（清空右下角），点击在最近 8 天壁纸间顺次循环切换；切换采用双层交叉淡入避免黑屏闪烁，当日所选序号持久化至 `localStorage`（键名 `wasteland:wallpaper-slot`，按本地日期自动重置回当日最新壁纸，读写异常兜底）；主源失败自动切备源，全部失败时保留当前壁纸并展示 `FeedbackBubble` 轻提示，首屏失败则静默回退深蓝渐变兜底。
- **顶部左 2 右 2 对称圆钮布局**：顶部两端分别收拢个人区（左上：`用户头像` + `阅读进度`）与发现/环境区（右上：`资讯` + `换壁纸`），4 枚圆形按钮统一为 `clamp(40px, 2.6vw, 48px)`（移动端 `44px`）、同款 `--glass-chip-*` 深色烟熏微玻璃材质及统一 `--icon-lg`（`clamp(18px, 1.25vw, 22px)`）线性图标规范，底部四角清空仅保留居中名言。
- **左上角个人阅读进度浮窗**：仅在**已登录且已绑定微信读书密钥**时展示于头像右侧（未登录或未配置密钥时不展示），对接后端 `GET /api/reading/progress` 个人进度只读快照（挂载时静默拉取并在展开浮窗时按 2 分钟保鲜窗口静默校准）。圆形微玻璃触发器采用与顶栏其余图标统一比例的纯书本线框图标（存在搁置超过 7 天书目或后端返回 `READING_WEREAD_KEY_INVALID` 密钥失效时右上角浮现暖琥珀指示点）；点击在左上角下方展开紧凑无框毛玻璃浮窗（`292px~376px`，移动端铺满 `min(380px, calc(100vw - 32px))`），每本书按用户本地自然日换算停滞天数并以极简两行展示「单行省略书名 + 分档停滞状态（今天 / 昨天 / N 天前 / N 天未读 / 搁置 N 天）」与「3.5px~4px 微光进度条 + 百分比」，底部同步展示快照更新时间与微信读书入口；宽屏悬浮到被截断书名时在浮窗右侧浮现完整标题毛玻璃气泡，点击直达微信读书续读；针对首次同步等待（`503 READING_PROGRESS_UNAVAILABLE`）、密钥失效（`400 READING_WEREAD_KEY_INVALID`，引导直达 `/settings?tab=weread`）、近 30 天无在读书与通用异常提供温和状态提示与重试动作，并在收到 `401` 或 `READING_WEREAD_UNBOUND` 时自动同步清空登录或绑定状态。
- **右上角资讯悬浮抽屉（热点 + 阅读榜单）**：点击右上角资讯图标或非输入态按 `]` 开关右侧悬浮圆角毛玻璃抽屉（宽 `360px~500px`，移动端留边全宽并兼容 `safe-area-inset`，展开期间锁定背景滚动，支持点击遮罩与 `Escape` 关闭并回退焦点）。顶栏合一展示一级板块「热点（默认）」与「阅读榜单」及刷新/关闭动作；内部通过等宽三等分内嵌毛玻璃分段槽（配统一 `--icon-sm` 流体线性微标）切换子榜（热点：`新闻 / 科技 / 开发`；阅读榜单：`飙升 / 热搜 / 新书`）；每条采用单行省略标题 + 同源通透微玻璃状态气泡（新 / 飙升 / 沸 / 热）+ 单行副标题，桌面端悬浮时在抽屉正左侧平滑浮现一句话概要毛玻璃浮卡（按剩余空间自适应宽度并上下夹逼防溢出）。
- **底部自由名言**：内置 12 条自由主题文学与哲学名言（含出处）；打开时随机展示一条，点击或键盘聚焦触发顺次切换至下一句，悬停柔和提亮并兼容 `prefers-reduced-motion`。
- **左上角用户头像气泡与扫码登录浮窗**：绝对定位在首页左上角（独立 `z-index: 20` 不干扰居中搜索重心）；采用扁平克制的半透明气泡，区分未登录与已登录态，当前登录用户展示资料仅在 `entities/user` Redux 切片中以纯内存态维护（不在 `localStorage` 持久化任何认证信息，真实会话凭证与 OAuth `state` 均由后端 `HttpOnly` Cookie 托管）。应用初始化时静默调用 `GET /api/users/me` 恢复会话态与最新用户主档；**未登录态**点击左上角头像在头像下方展开毛玻璃扫码登录浮窗（`QrLoginPanel`，定位、圆角、阴影与入场动效与用户菜单面板完全一致），支持「飞书」与「微信（敬请期待）」渠道切换：飞书渠道调用后端 `POST /api/auth/lark/authorize` 获取由后端统一组装的 `gotoUrl`（同时下发短时 `HttpOnly` `wasteland_oauth_state` Cookie，未配置或异常时提供清晰提示），按需动态加载飞书官方 `LarkSSOSDKWebQRCode-1.0.3.js` 并通过 `window.QRLogin` 渲染二维码；扫码确认后提取 `tmp_code` 跳转至飞书授权地址，由飞书 302 直接回调至后端 `GET /api/auth/lark/callback` 完成换票、会话 Cookie 签发并 `302` 跳转回首页 `/`（无前端中间页；若授权取消或登录失败则重定向至 `/?auth_error=<code>`，首页按白名单映射中文提示在左上角头像旁以警示红毛玻璃异常气泡展示 5 秒并立即清理地址栏 query 参数）；支持再次点击头像、点击外部 `pointerdown` 或 `Escape` 键收起并回退焦点。**已登录态**点击头像在同位置展开毛玻璃下拉菜单（顶部身份卡片左侧头像、右侧双行排布「用户名」与「登录渠道徽章 + 不可点击的微信读书绑定徽章」，下方对称极简单行「设置」与「退出登录」）：点击「设置」关闭菜单并跳转至独立设置页 `/settings`（未绑定微信读书时默认直达 `/settings?tab=weread`，已绑定时默认进入「账号」）；设置页采用沉静深海蓝底与居中定宽无框双栏布局（容器 `max-width: clamp(880px, 66vw, 1080px)`，顶栏承载返回首页与页面标题，下方 `1:3` 左侧分组导航：`个人 -> 账号`、`集成与偏好 -> 微信读书 / 首页偏好` 与右侧精致卡片主画布，消除超宽大屏割裂感且无需大屏特例断点；`<= 640px` 小屏兼容安全区留白并自动收拢为顶部三等分内嵌毛玻璃分段槽与 `44px` 全宽操作热区）；「账号」以精炼一体身份卡展示头像、昵称、紧邻的登录渠道徽章、联系邮箱（有值时）与退出登录操作，「微信读书」支持 `wrk-` 格式校验、外链直达微信读书 Skill 密钥页、脱敏展示、更换密钥与行内二次确认解绑，「首页偏好」以上下两张独立配置卡片统一承载「搜索引擎（1..8）」与「快捷入口（0..12）」，均支持拖拽手柄与上下移双模式排序（防抖合并与无变化跳过 + `localStorage` 首帧本地缓存）、内联添加与编辑、精选预设库一键选取及行内二次确认恢复默认；退出登录同步调用 `POST /api/auth/logout` 销毁服务端会话并清空内存态与本地偏好缓存，仅在菜单展开时监听外部 `pointerdown`、`Escape` 关闭与 `ArrowUp` / `ArrowDown` / `Home` / `End` 键盘焦点导航。

## 2. 视觉与响应式规范

### 2.1 深色通透毛玻璃令牌

所有核心视觉变量与 5 档流体字号阶梯收拢在 [tokens.css](../../frontend/src/shared/styles/tokens.css)（多端断点与字号规范详见 [responsive_and_typography.md](../05_ux_specification/responsive_and_typography.md)）：

| 维度 | 规范值 | 说明 |
| :--- | :--- | :--- |
| 背景风格 | 国内 Bing 镜像 + 风景 API 多源壁纸（`1920`）+ 暗色遮罩与渐变兜底 | 纯前端国内多源直链主备降级（支持 `VITE_HOME_BG_URL` 覆盖与近 8 天顺次循环切换），双层 `<img>` 交叉淡入并叠加半透明暗色可读性遮罩，加载中或异常时自动回退深蓝灰多层径向光晕渐变 |
| 搜索框表面 | 常态 `42%` → 悬停 `50%` → 聚焦 `58%` 深色烟熏半透明（`rgba(15, 23, 42, ...)`） | 适配任意明暗摄影壁纸，防止亮壁纸发白发灰，保留顶部 `1px` 柔白内高光与柔和边框梯度 |
| 轻交互表面 | 四角圆形按钮采用 `34%` → `50%` 深色烟熏微玻璃（`--glass-chip-*`）；常用网站独立轻胶囊采用更轻薄无投影的 `28%` → `44%` 烟熏微玻璃（`--glass-pill-*`）+ `blur(16px)`；底部名言常态无框透明、悬停浮现 `--glass-chip-*`；面板内部子槽保留 `6%` 柔白内嵌（`--glass-subtle-*`） | 兼顾摄影壁纸图底分离、多链接流式扩展性与清晰的视觉轻重层级 |
| 裸字可读性 | 主文字 `#f8fafc`（100%）、次级浅冷白 `rgba(226, 232, 240, 0.88)`、弱化实感冷灰 `rgba(168, 184, 206, 0.86)` + 统一双层暗影令牌（`--text-shadow-hero` / `--text-shadow-on-wallpaper`） | 以高实度冷灰替代纯白降透明，在亮部摄影壁纸下既抗透底清晰可读，又与纯白主标题自然拉开视觉主次 |
| 毛玻璃滤镜 | `blur(28px) saturate(160%)` | 搭配顶部 `1px` 内高光与柔和弥散阴影 |
| 下拉面板与浮窗 | `rgba(15, 23, 42, 0.72)` + `rgba(255, 255, 255, 0.20)` 柔白细边 + 统一 `--accent-*` / `--danger-*` 语义强调令牌 | 搜索引擎菜单、用户菜单、扫码框、阅读进度与资讯抽屉通透材质、对比度与强调配色完全统一，二维码就绪底采用柔和 `#f8fafc` |
| 引擎图标 | 饱满简洁品牌彩色 SVG + `drop-shadow` | 内联矢量无裂图，百度渐变使用 `useId()` 隔离 ID |
| 动效降级 | `@media (prefers-reduced-motion: reduce)` | 尊重系统减弱动态效果偏好 |

### 2.2 全尺寸黄金视线位布局

覆盖移动端、Mac 13 寸（1280/1440）与 1080p/2K/4K 大屏，顺应风景壁纸“上空下实”的三分法构图，将主时钟锚定于约 `15%` 视口高度、搜索框锚定于约 `31% ~ 34%` 视口高度，完整让出下方大片壁纸主体，且 13 寸矮视口展开 6 项下拉菜单游刃有余：

| 元素 | CSS 规则 | 效果说明 |
| :--- | :--- | :--- |
| 页面垂直定位 | `min-height: 100dvh; display: flex; flex-direction: column; padding: clamp(24px, 4vh, 48px) 24px clamp(20px, 3.6vh, 40px)`，主区 `flex: 1 0 auto; justify-content: flex-start; padding-top: clamp(56px, 11vh, 160px)`（移动端 `clamp(68px, 10vh, 104px)`），搜索栏与快捷入口收拢于 `.home-search-group`（`gap: clamp(14px, 1.8vh, 20px)`） | 顺应风景壁纸上方留白构图，顶部弹性锚定消除异步天气加载导致的主时钟垂直抖动，释放下方约 60% 壁纸主体并与底部名言自然落位不重叠 |
| 常用网站层级 | `.search-bar-wrapper` 处于 `z-index: 10`，`.quick-links-widget` 处于正常文档流无独立层级 | 确保搜索引擎下拉面板展开时始终覆盖在常用网站胶囊之上 |
| 顶栏对称工具组 | `.home-top-bar` 绝对定位锚定顶部左右两端（`z-index: 20`，`pointer-events: none` 避免遮挡中间空白），`.home-top-left`（头像 + 阅读进度）与 `.home-top-right`（资讯 + 壁纸切换）均以 `gap: clamp(8px, 0.7vw, 12px)` 排列独立等高圆钮 | 与居中搜索区解耦，左右视觉对称平衡，登录/进度下拉浮窗与壁纸异常气泡互不遮挡且位于搜索区之上 |
| 背景壁纸与抽屉层级 | `.wallpaper-layer` 固定铺底（`z-index: 0`）；资讯抽屉 `.info-drawer-root` 位于 `z-index: 40`，左侧悬浮概要卡位于 `z-index: 41` | 底层壁纸不遮挡交互层，抽屉展开时覆盖顶栏与搜索区，右侧与四周保留呼吸边距 |
| 底部名言位 | `.home-footer` 处于 `z-index: 1`（低于搜索区 `z-index: 2`），居中承载 `QuoteWidget` | 底部自然落位，搜索引擎下拉面板展开时始终位于名言之上 |
| 时钟与搜索区间距 | `gap: clamp(24px, 3.6vh, 42px)` | 随视口高度自适应呼吸间距，与搜索组内亲密间距拉开层次 |
| 主时间字号 | `clamp(44px, min(5.2vw, 9.6vh), 96px)` + `tabular-nums` | 宽高联合约束，兼顾 13 寸矮屏收束与大屏气场 |
| 搜索框尺寸 | `max-width: clamp(560px, 44vw, 760px); height: clamp(52px, 4.2vw, 66px)` | 内部字号、按钮、图标与下拉面板宽度同步流体缩放 |

## 3. FSD 代码结构

模块严格遵循 Feature-Sliced Design 单向依赖（`pages` → `widgets` / `features` → `entities` → `shared`），跨层仅通过各模块 `index.ts` 导出访问：

| 分层 | 文件 | 职责 |
| :--- | :--- | :--- |
| `shared` | [tokens.css](../../frontend/src/shared/styles/tokens.css) / [authProvider.ts](../../frontend/src/shared/config/authProvider.ts) / [preferences.ts](../../frontend/src/shared/config/preferences.ts) / [wallpaper.ts](../../frontend/src/shared/config/wallpaper.ts) / [weread.ts](../../frontend/src/shared/config/weread.ts) / [dom.ts](../../frontend/src/shared/lib/dom.ts) / [time.ts](../../frontend/src/shared/lib/time.ts) / [useDismissableLayer.ts](../../frontend/src/shared/lib/useDismissableLayer.ts) / [httpClient.ts](../../frontend/src/shared/api/httpClient.ts) / [parse.ts](../../frontend/src/shared/api/parse.ts) / [error.ts](../../frontend/src/shared/api/error.ts) / [types.ts](../../frontend/src/shared/api/types.ts) / [Icons.tsx](../../frontend/src/shared/ui/Icons.tsx) / [SiteBadgeIcon.tsx](../../frontend/src/shared/ui/SiteBadgeIcon.tsx) / [SiteBadgeIcon.css](../../frontend/src/shared/ui/SiteBadgeIcon.css) / [FeedbackBubble.tsx](../../frontend/src/shared/ui/FeedbackBubble.tsx) / [FeedbackBubble.css](../../frontend/src/shared/ui/FeedbackBubble.css) / [toastStore.ts](../../frontend/src/shared/ui/toastStore.ts) / [ToastViewport.tsx](../../frontend/src/shared/ui/ToastViewport.tsx) / [ToastViewport.css](../../frontend/src/shared/ui/ToastViewport.css) | 全局视觉/流体字号/流体图标/层级令牌、跨实体登录渠道与用户偏好（快捷入口/搜索引擎）契约与默认/精选预设、Bing 每日壁纸配置、微信读书统一外链与检索链接构造、DOM/相对时间/通用浮层关闭（外部点击 + Escape）工具、后端统一 HTTP 响应解包/公共校验与错误封装（`apiClient` / `ApiError`），以及高频基础微标、站点 Favicon/首字兜底徽章、通用毛玻璃气泡与顶部悬浮全局 Toast 组件 |
| `entities` | [defaults.ts](../../frontend/src/entities/quick-link/model/defaults.ts) / [SiteIcon.tsx](../../frontend/src/entities/quick-link/ui/SiteIcon.tsx) | 快捷入口域名展示工具与站点图标（内置定制 SVG + 自定义站点 Favicon/首字徽章） |
| `entities` | [engines.ts](../../frontend/src/entities/search-engine/model/engines.ts) / [EngineIcon.tsx](../../frontend/src/entities/search-engine/ui/EngineIcon.tsx) | 搜索引擎检索与 URL 构造纯函数与引擎图标（6 个内置彩色 SVG + 自定义引擎 Favicon/首字徽章） |
| `entities` | [types.ts](../../frontend/src/entities/weather/model/types.ts) / [wmoCode.ts](../../frontend/src/entities/weather/model/wmoCode.ts) / [weatherApi.ts](../../frontend/src/entities/weather/api/weatherApi.ts) / [WeatherIcon.tsx](../../frontend/src/entities/weather/ui/WeatherIcon.tsx) | 天气实体模型、WMO 天气码映射、Open-Meteo 实时查询接口与 9 态彩色扁平图标 |
| `entities` | [types.ts](../../frontend/src/entities/user/model/types.ts) / [userApi.ts](../../frontend/src/entities/user/api/userApi.ts) / [userSlice.ts](../../frontend/src/entities/user/model/userSlice.ts) / [preferencesCacheMiddleware.ts](../../frontend/src/entities/user/model/preferencesCacheMiddleware.ts) / [preferencesParser.ts](../../frontend/src/entities/user/lib/preferencesParser.ts) / [preferencesCache.ts](../../frontend/src/entities/user/lib/preferencesCache.ts) / [userDisplay.ts](../../frontend/src/entities/user/lib/userDisplay.ts) / [UserAvatar.tsx](../../frontend/src/entities/user/ui/UserAvatar.tsx) / [UserAvatar.css](../../frontend/src/entities/user/ui/UserAvatar.css) | 当前用户纯内存视图模型（含 `GET /api/users/me` 返回的微信读书脱敏绑定摘要 `weread` 与个人偏好 `preferences`）、微信读书密钥及快捷入口/搜索引擎偏好同步 API、Redux 用户切片、纯展示偏好的 `localStorage` 首帧本地缓存与自动同步中间件（不含任何认证与身份敏感信息）、首字/渠道展示纯函数与头像组件 |
| `entities` | [types.ts](../../frontend/src/entities/qr/model/types.ts) / [useFeishuQrCode.ts](../../frontend/src/entities/qr/model/useFeishuQrCode.ts) / [channels.ts](../../frontend/src/entities/qr/config/channels.ts) / [feishuQrSdk.ts](../../frontend/src/entities/qr/api/feishuQrSdk.ts) / [QrProviderIcon.tsx](../../frontend/src/entities/qr/ui/QrProviderIcon.tsx) / [FeishuQrCode.tsx](../../frontend/src/entities/qr/ui/FeishuQrCode.tsx) / [FeishuQrCode.css](../../frontend/src/entities/qr/ui/FeishuQrCode.css) | 标准化二维码实体、飞书 SDK 状态管理 Hook、渠道配置、官方 QRLogin SDK 加载器、品牌图标与二维码纯展示组件 |
| `entities` | [types.ts](../../frontend/src/entities/hot-topics/model/types.ts) / [categories.ts](../../frontend/src/entities/hot-topics/config/categories.ts) / [hotTopicsApi.ts](../../frontend/src/entities/hot-topics/api/hotTopicsApi.ts) | 热点实体模型、新闻/科技/开发三分类配置与后端热点快照查询接口 |
| `entities` | [types.ts](../../frontend/src/entities/reading-rank/model/types.ts) / [categories.ts](../../frontend/src/entities/reading-rank/config/categories.ts) / [readingRankApi.ts](../../frontend/src/entities/reading-rank/api/readingRankApi.ts) | 阅读榜单实体模型、飙升/热搜/新书三榜配置与后端阅读榜单查询接口 |
| `entities` | [types.ts](../../frontend/src/entities/reading-progress/model/types.ts) / [readingProgressApi.ts](../../frontend/src/entities/reading-progress/api/readingProgressApi.ts) / [stagnation.ts](../../frontend/src/entities/reading-progress/lib/stagnation.ts) | 个人阅读进度实体模型与业务错误码、后端 `GET /api/reading/progress` 快照查询与校验接口，以及按本地自然日换算停滞天数与柔和提醒映射纯函数 |
| `features` | [authApi.ts](../../frontend/src/features/auth/api/authApi.ts) / [authFeedback.ts](../../frontend/src/features/auth/model/authFeedback.ts) / [useAuthRouteFeedback.ts](../../frontend/src/features/auth/model/useAuthRouteFeedback.ts) / [useAuthActions.ts](../../frontend/src/features/auth/model/useAuthActions.ts) / [useAuthSessionBootstrap.ts](../../frontend/src/features/auth/model/useAuthSessionBootstrap.ts) / [QrLoginPanel.tsx](../../frontend/src/features/auth/ui/QrLoginPanel.tsx) / [QrLoginPanel.css](../../frontend/src/features/auth/ui/QrLoginPanel.css) | 认证接口请求层（`authorize` / `logout`）、登录异常错误码白名单映射与消费 Hook、退出登录防重入动作、首页会话恢复与头像下方毛玻璃多渠道扫码登录浮窗 |
| `features` | [keyFormat.ts](../../frontend/src/features/weread-binding/lib/keyFormat.ts) / [useWeReadBinding.ts](../../frontend/src/features/weread-binding/model/useWeReadBinding.ts) / [WeReadBindingPanel.tsx](../../frontend/src/features/weread-binding/ui/WeReadBindingPanel.tsx) / [WeReadBindingPanel.css](../../frontend/src/features/weread-binding/ui/WeReadBindingPanel.css) | 微信读书 `wrk-` 密钥前置校验、对接 `PUT / DELETE /api/users/me/weread` 的异步绑定/更换/解绑 Hook 与密钥配置表单面板 |
| `features` | [reorder.ts](../../frontend/src/features/preferences/lib/reorder.ts) / [validation.ts](../../frontend/src/features/preferences/lib/validation.ts) / [usePreferenceListSync.ts](../../frontend/src/features/preferences/model/usePreferenceListSync.ts) / [useListDragSort.ts](../../frontend/src/features/preferences/model/useListDragSort.ts) / [useQuickLinksSettings.ts](../../frontend/src/features/preferences/model/useQuickLinksSettings.ts) / [useSearchEnginesSettings.ts](../../frontend/src/features/preferences/model/useSearchEnginesSettings.ts) / [QuickLinksSettingsPanel.tsx](../../frontend/src/features/preferences/ui/QuickLinksSettingsPanel.tsx) / [SearchEnginesSettingsPanel.tsx](../../frontend/src/features/preferences/ui/SearchEnginesSettingsPanel.tsx) / [PreferenceIcons.tsx](../../frontend/src/features/preferences/ui/PreferenceIcons.tsx) / [PreferencesPanel.css](../../frontend/src/features/preferences/ui/PreferencesPanel.css) | 快捷入口与搜索引擎的表单校验、拖拽/按钮双模式排序、防抖合并与无变化跳过串行同步（卸载前自动 flush）、行内增删改与一键恢复默认配置面板 |
| `features` | [useSearchEngine.ts](../../frontend/src/features/search/model/useSearchEngine.ts) | 当前选中引擎状态管理与 `localStorage` 持久化 |
| `features` | [SearchBar.tsx](../../frontend/src/features/search/ui/SearchBar.tsx) / [SearchBar.css](../../frontend/src/features/search/ui/SearchBar.css) | 毛玻璃搜索栏、引擎下拉切换与键盘/触屏交互 |
| `widgets` | [UserMenuWidget.tsx](../../frontend/src/widgets/user-menu/ui/UserMenuWidget.tsx) / [UserMenuWidget.css](../../frontend/src/widgets/user-menu/ui/UserMenuWidget.css) | 左上角用户头像气泡、精简下拉菜单（含「设置」入口与微信读书绑定标识）、轻量提示与无障碍键盘交互挂件 |
| `widgets` | [ClockWidget.tsx](../../frontend/src/widgets/clock/ui/ClockWidget.tsx) / [ClockWidget.css](../../frontend/src/widgets/clock/ui/ClockWidget.css) | 整秒对齐实时时钟、日期星期与 `metaSlot` 副行插槽组件 |
| `widgets` | [useWeather.ts](../../frontend/src/widgets/weather/model/useWeather.ts) / [WeatherWidget.tsx](../../frontend/src/widgets/weather/ui/WeatherWidget.tsx) / [WeatherWidget.css](../../frontend/src/widgets/weather/ui/WeatherWidget.css) | 进页单次定位查天气与纯静态图标/温度展示挂件 |
| `widgets` | [QuickLinksWidget.tsx](../../frontend/src/widgets/quick-links/ui/QuickLinksWidget.tsx) / [QuickLinksWidget.css](../../frontend/src/widgets/quick-links/ui/QuickLinksWidget.css) | 消费用户有效快捷入口配置的极简轻胶囊挂件 |
| `widgets` | [freedomQuotes.ts](../../frontend/src/widgets/quote/config/freedomQuotes.ts) / [QuoteWidget.tsx](../../frontend/src/widgets/quote/ui/QuoteWidget.tsx) / [QuoteWidget.css](../../frontend/src/widgets/quote/ui/QuoteWidget.css) | 自由主题名言静态语料库、随机展示与点击切换挂件 |
| `widgets` | [useReadingProgress.ts](../../frontend/src/widgets/reading-progress/model/useReadingProgress.ts) / [ReadingProgressWidget.tsx](../../frontend/src/widgets/reading-progress/ui/ReadingProgressWidget.tsx) / [ReadingProgressWidget.css](../../frontend/src/widgets/reading-progress/ui/ReadingProgressWidget.css) | 左上角纯书本触发按钮、毛玻璃个人阅读进度浮窗与溢出书名右侧完整标题气泡挂件 |
| `widgets` | [sections.ts](../../frontend/src/widgets/info-drawer/config/sections.ts) / [useInfoDrawer.ts](../../frontend/src/widgets/info-drawer/model/useInfoDrawer.ts) / [useSnapshotBoard.ts](../../frontend/src/widgets/info-drawer/model/useSnapshotBoard.ts) / [useHotTopicsBoard.ts](../../frontend/src/widgets/info-drawer/model/useHotTopicsBoard.ts) / [useReadingRankBoard.ts](../../frontend/src/widgets/info-drawer/model/useReadingRankBoard.ts) / [useHoverPreview.ts](../../frontend/src/widgets/info-drawer/model/useHoverPreview.ts) / [InfoIcons.tsx](../../frontend/src/widgets/info-drawer/ui/InfoIcons.tsx) / [InfoTriggerButton.tsx](../../frontend/src/widgets/info-drawer/ui/InfoTriggerButton.tsx) / [InfoDrawer.tsx](../../frontend/src/widgets/info-drawer/ui/InfoDrawer.tsx) / [SnapshotBoardShell.tsx](../../frontend/src/widgets/info-drawer/ui/SnapshotBoardShell.tsx) / [HotTopicsBoard.tsx](../../frontend/src/widgets/info-drawer/ui/HotTopicsBoard.tsx) / [ReadingRankBoard.tsx](../../frontend/src/widgets/info-drawer/ui/ReadingRankBoard.tsx) / [InfoDrawer.css](../../frontend/src/widgets/info-drawer/ui/InfoDrawer.css) | 右上角资讯触发按钮、快捷键 `]`、线性微标集、通用分类榜单状态机与共享双榜壳层、悬浮圆角毛玻璃资讯抽屉（热点与阅读榜单双一级板块）及左侧悬浮概要预览卡挂件 |
| `widgets` | [useDailyWallpaper.ts](../../frontend/src/widgets/wallpaper/model/useDailyWallpaper.ts) / [WallpaperWidget.tsx](../../frontend/src/widgets/wallpaper/ui/WallpaperWidget.tsx) / [WallpaperWidget.css](../../frontend/src/widgets/wallpaper/ui/WallpaperWidget.css) | Bing 近 8 天每日壁纸主备直链加载、当日切换记忆、双层无缝交叉淡入、暗色可读性遮罩（`WallpaperLayer`）与右上角圆形切换按钮（`WallpaperSwitchButton`） |
| `pages` | [HomePage.tsx](../../frontend/src/pages/home/ui/HomePage.tsx) / [HomePage.css](../../frontend/src/pages/home/ui/HomePage.css) | 首页装配（深色氛围兜底渐变、每日壁纸背景与黄金重心两段式布局） |
| `pages` | [SettingsPage.tsx](../../frontend/src/pages/settings/ui/SettingsPage.tsx) / [SettingsPage.css](../../frontend/src/pages/settings/ui/SettingsPage.css) / [AccountSettingsPanel.tsx](../../frontend/src/pages/settings/ui/AccountSettingsPanel.tsx) / [AccountSettingsPanel.css](../../frontend/src/pages/settings/ui/AccountSettingsPanel.css) / [sections.ts](../../frontend/src/pages/settings/config/sections.ts) | 独立深色极简用户设置页（`/settings`，居中定宽无框双栏导航 + 右侧单层精致卡片，承载账号信息、微信读书密钥绑定、搜索引擎与快捷入口配置） |

## 4. 构建与验证

```bash
cd frontend
npm run dev    # 本地预览
npm run build  # TypeScript 严格模式检查（tsc --noEmit）与 Vite 生产打包
```
