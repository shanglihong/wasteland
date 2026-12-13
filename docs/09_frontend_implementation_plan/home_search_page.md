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
- **常用网站快捷入口**：位于搜索框下方亲密分组内，内置 `Bilibili`、`樱花动漫`、`微信读书` 三个快捷入口，采用去外投影的轻薄独立流式胶囊（`16px` 统一线面微标 + 站点名、`--glass-pill-*` 轻烟熏微玻璃 + `blur(16px)`），天然适配多链接换行且清晰隔绝壁纸纹理，点击均在新标签页打开（`noopener,noreferrer`），悬停柔和提亮无弹跳位移。
- **每日壁纸与一键切换**：默认加载国内 Bing 镜像 1920 每日壁纸并附带国内风景 API 多源主备降级（支持 `VITE_HOME_BG_URL` 覆盖首位），右下角（移动端自动移至右上角避开底部名言）提供低存在感毛玻璃切换按钮，点击在最近 8 天壁纸间顺次循环切换；切换采用双层交叉淡入避免黑屏闪烁，当日所选序号持久化至 `localStorage`（键名 `wasteland:wallpaper-slot`，按本地日期自动重置回当日最新壁纸，读写异常兜底）；主源失败自动切备源，全部失败时保留当前壁纸并展示 `FeedbackBubble` 轻提示，首屏失败则静默回退深蓝渐变兜底。
- **底部自由名言**：内置 12 条自由主题文学与哲学名言（含出处）；打开时随机展示一条，点击或键盘聚焦触发顺次切换至下一句，悬停柔和提亮并兼容 `prefers-reduced-motion`。
- **左上角用户头像气泡与扫码登录浮窗**：绝对定位在首页左上角（独立 `z-index: 20` 不干扰居中搜索重心）；采用扁平克制的半透明气泡，区分未登录与已登录态，当前登录用户展示资料仅在 `entities/user` Redux 切片中以纯内存态维护（不在 `localStorage` 持久化任何认证信息，真实会话凭证与 OAuth `state` 均由后端 `HttpOnly` Cookie 托管）。应用初始化时静默调用 `GET /api/users/me` 恢复会话态与最新用户主档；**未登录态**点击左上角头像在头像下方展开毛玻璃扫码登录浮窗（`QrLoginPanel`，定位、圆角、阴影与入场动效与用户菜单面板完全一致），支持「飞书」与「微信（敬请期待）」渠道切换：飞书渠道调用后端 `POST /api/auth/lark/authorize` 获取由后端统一组装的 `gotoUrl`（同时下发短时 `HttpOnly` `wasteland_oauth_state` Cookie，未配置或异常时提供清晰提示），按需动态加载飞书官方 `LarkSSOSDKWebQRCode-1.0.3.js` 并通过 `window.QRLogin` 渲染二维码；扫码确认后提取 `tmp_code` 跳转至飞书授权地址，由飞书 302 直接回调至后端 `GET /api/auth/lark/callback` 完成换票、会话 Cookie 签发并 `302` 跳转回首页 `/`（无前端中间页；若授权取消或登录失败则重定向至 `/?auth_error=<code>`，首页按白名单映射中文提示在左上角头像旁以警示红毛玻璃异常气泡展示 5 秒并立即清理地址栏 query 参数）；支持再次点击头像、点击外部 `pointerdown` 或 `Escape` 键收起并回退焦点。**已登录态**点击头像在同位置展开毛玻璃下拉菜单（身份概览、快捷入口管理、偏好设置、退出登录），退出登录同步调用 `POST /api/auth/logout` 销毁服务端会话并清空内存态，仅在菜单展开时监听外部 `pointerdown`、`Escape` 关闭与 `ArrowUp` / `ArrowDown` / `Home` / `End` 键盘焦点导航。

## 2. 视觉与响应式规范

### 2.1 深色通透毛玻璃令牌

所有核心视觉变量与 5 档流体字号阶梯收拢在 [tokens.css](../../frontend/src/shared/styles/tokens.css)（多端断点与字号规范详见 [responsive_and_typography.md](../05_ux_specification/responsive_and_typography.md)）：

| 维度 | 规范值 | 说明 |
| :--- | :--- | :--- |
| 背景风格 | 国内 Bing 镜像 + 风景 API 多源壁纸（`1920`）+ 暗色遮罩与渐变兜底 | 纯前端国内多源直链主备降级（支持 `VITE_HOME_BG_URL` 覆盖与近 8 天顺次循环切换），双层 `<img>` 交叉淡入并叠加半透明暗色可读性遮罩，加载中或异常时自动回退深蓝灰多层径向光晕渐变 |
| 搜索框表面 | 常态 `42%` → 悬停 `50%` → 聚焦 `58%` 深色烟熏半透明（`rgba(15, 23, 42, ...)`） | 适配任意明暗摄影壁纸，防止亮壁纸发白发灰，保留顶部 `1px` 柔白内高光与柔和边框梯度 |
| 轻交互表面 | 四角圆形按钮采用 `34%` → `50%` 深色烟熏微玻璃（`--glass-chip-*`）；常用网站独立轻胶囊采用更轻薄无投影的 `28%` → `44%` 烟熏微玻璃（`--glass-pill-*`）+ `blur(16px)`；底部名言常态无框透明、悬停浮现 `--glass-chip-*`；面板内部子槽保留 `6%` 柔白内嵌（`--glass-subtle-*`） | 兼顾摄影壁纸图底分离、多链接流式扩展性与清晰的视觉轻重层级 |
| 裸字可读性 | 次级文字 `86%`、弱化文字 `68%` + 统一双层暗影令牌（`--text-shadow-hero` / `--text-shadow-on-wallpaper`） | 保障时钟、日期、天气与底部名言在亮部摄影壁纸下均保持高对比度 |
| 毛玻璃滤镜 | `blur(28px) saturate(160%)` | 搭配顶部 `1px` 内高光与柔和弥散阴影 |
| 下拉面板与浮窗 | `rgba(15, 23, 42, 0.64)` + `rgba(255, 255, 255, 0.20)` 柔白细边 + 统一 `--accent-*` / `--danger-*` 语义强调令牌 | 搜索引擎菜单、用户菜单与扫码框通透材质与强调配色完全统一，二维码就绪底采用柔和 `#f8fafc` |
| 引擎图标 | 饱满简洁品牌彩色 SVG + `drop-shadow` | 内联矢量无裂图，百度渐变使用 `useId()` 隔离 ID |
| 动效降级 | `@media (prefers-reduced-motion: reduce)` | 尊重系统减弱动态效果偏好 |

### 2.2 全尺寸黄金视线位布局

覆盖移动端、Mac 13 寸（1280/1440）与 1080p/2K/4K 大屏，顺应风景壁纸“上空下实”的三分法构图，将主时钟锚定于约 `15%` 视口高度、搜索框锚定于约 `31% ~ 34%` 视口高度，完整让出下方大片壁纸主体，且 13 寸矮视口展开 6 项下拉菜单游刃有余：

| 元素 | CSS 规则 | 效果说明 |
| :--- | :--- | :--- |
| 页面垂直定位 | `min-height: 100dvh; display: flex; flex-direction: column; padding: clamp(24px, 4vh, 48px) 24px clamp(20px, 3.6vh, 40px)`，主区 `flex: 1 0 auto; justify-content: flex-start; padding-top: clamp(56px, 11vh, 160px)`（移动端 `clamp(68px, 10vh, 104px)`），搜索栏与快捷入口收拢于 `.home-search-group`（`gap: clamp(14px, 1.8vh, 20px)`） | 顺应风景壁纸上方留白构图，顶部弹性锚定消除异步天气加载导致的主时钟垂直抖动，释放下方约 60% 壁纸主体并与底部名言自然落位不重叠 |
| 常用网站层级 | `.search-bar-wrapper` 处于 `z-index: 10`，`.quick-links-widget` 处于正常文档流无独立层级 | 确保搜索引擎下拉面板展开时始终覆盖在常用网站胶囊之上 |
| 左上角用户菜单 | `.home-top-bar` 采用绝对定位（`z-index: 20`）锚定页面左上角，移动端保留顶部安全留白 | 与居中搜索区解耦，展开下拉菜单始终位于搜索区与名言之上且不遮挡视觉重心 |
| 背景壁纸与切换按钮 | `.wallpaper-layer` 固定铺底（`z-index: 0`）；`.wallpaper-controls` 桌面端固定于右下角（`z-index: 15`），移动端改为绝对定位右上角且按钮为 `44px × 44px` | 底层壁纸不遮挡交互层，移动端与左上角头像气泡保持完全对称且避开底部名言 |
| 底部名言位 | `.home-footer` 处于 `z-index: 1`（低于搜索区 `z-index: 2`），居中承载 `QuoteWidget` | 底部自然落位，搜索引擎下拉面板展开时始终位于名言之上 |
| 时钟与搜索区间距 | `gap: clamp(24px, 3.6vh, 42px)` | 随视口高度自适应呼吸间距，与搜索组内亲密间距拉开层次 |
| 主时间字号 | `clamp(44px, min(5.2vw, 9.6vh), 96px)` + `tabular-nums` | 宽高联合约束，兼顾 13 寸矮屏收束与大屏气场 |
| 搜索框尺寸 | `max-width: clamp(560px, 44vw, 760px); height: clamp(52px, 4.2vw, 66px)` | 内部字号、按钮、图标与下拉面板宽度同步流体缩放 |

## 3. FSD 代码结构

模块严格遵循 Feature-Sliced Design 单向依赖（`pages` → `widgets` / `features` → `entities` → `shared`），跨层仅通过各模块 `index.ts` 导出访问：

| 分层 | 文件 | 职责 |
| :--- | :--- | :--- |
| `shared` | [tokens.css](../../frontend/src/shared/styles/tokens.css) / [authProvider.ts](../../frontend/src/shared/config/authProvider.ts) / [wallpaper.ts](../../frontend/src/shared/config/wallpaper.ts) / [httpClient.ts](../../frontend/src/shared/api/httpClient.ts) / [error.ts](../../frontend/src/shared/api/error.ts) / [types.ts](../../frontend/src/shared/api/types.ts) / [FeedbackBubble.tsx](../../frontend/src/shared/ui/FeedbackBubble.tsx) / [FeedbackBubble.css](../../frontend/src/shared/ui/FeedbackBubble.css) | 全局视觉令牌、跨实体登录渠道枚举、Bing 每日壁纸直链与环境变量配置、后端统一 HTTP 响应解包与错误封装（`apiClient` / `ApiError`），以及通用提示/异常毛玻璃气泡组件（`FeedbackBubble`） |
| `entities` | [types.ts](../../frontend/src/entities/search-engine/model/types.ts) | `SearchEngineId` 与 `SearchEngine` 类型定义 |
| `entities` | [engines.ts](../../frontend/src/entities/search-engine/model/engines.ts) | 内置引擎列表、类型守卫与 `buildSearchUrl` 纯函数 |
| `entities` | [EngineIcon.tsx](../../frontend/src/entities/search-engine/ui/EngineIcon.tsx) | 6 个搜索引擎的彩色内联 SVG 图标组件 |
| `entities` | [types.ts](../../frontend/src/entities/weather/model/types.ts) / [wmoCode.ts](../../frontend/src/entities/weather/model/wmoCode.ts) / [weatherApi.ts](../../frontend/src/entities/weather/api/weatherApi.ts) / [WeatherIcon.tsx](../../frontend/src/entities/weather/ui/WeatherIcon.tsx) | 天气实体模型、WMO 天气码映射、Open-Meteo 实时查询接口与 9 态彩色扁平图标 |
| `entities` | [types.ts](../../frontend/src/entities/user/model/types.ts) / [userSlice.ts](../../frontend/src/entities/user/model/userSlice.ts) / [userDisplay.ts](../../frontend/src/entities/user/lib/userDisplay.ts) / [UserAvatar.tsx](../../frontend/src/entities/user/ui/UserAvatar.tsx) / [UserAvatar.css](../../frontend/src/entities/user/ui/UserAvatar.css) | 当前用户纯内存视图模型（详见 [auth_entities.md](../07_data_model/auth_entities.md)）、Redux 用户切片、首字/渠道展示纯函数与头像组件 |
| `entities` | [types.ts](../../frontend/src/entities/qr/model/types.ts) / [useFeishuQrCode.ts](../../frontend/src/entities/qr/model/useFeishuQrCode.ts) / [channels.ts](../../frontend/src/entities/qr/config/channels.ts) / [feishuQrSdk.ts](../../frontend/src/entities/qr/api/feishuQrSdk.ts) / [QrProviderIcon.tsx](../../frontend/src/entities/qr/ui/QrProviderIcon.tsx) / [FeishuQrCode.tsx](../../frontend/src/entities/qr/ui/FeishuQrCode.tsx) / [FeishuQrCode.css](../../frontend/src/entities/qr/ui/FeishuQrCode.css) | 标准化二维码实体、飞书 SDK 状态管理 Hook、渠道配置、官方 QRLogin SDK 加载器、品牌图标与二维码纯展示组件 |
| `features` | [authApi.ts](../../frontend/src/features/auth/api/authApi.ts) / [authFeedback.ts](../../frontend/src/features/auth/model/authFeedback.ts) / [useAuthRouteFeedback.ts](../../frontend/src/features/auth/model/useAuthRouteFeedback.ts) / [useAuthActions.ts](../../frontend/src/features/auth/model/useAuthActions.ts) / [useAuthSessionBootstrap.ts](../../frontend/src/features/auth/model/useAuthSessionBootstrap.ts) / [QrLoginPanel.tsx](../../frontend/src/features/auth/ui/QrLoginPanel.tsx) / [QrLoginPanel.css](../../frontend/src/features/auth/ui/QrLoginPanel.css) | 认证接口请求层（`authorize` / `me` / `logout`）、登录异常错误码白名单映射与消费 Hook、退出登录防重入动作、首页会话恢复与头像下方毛玻璃多渠道扫码登录浮窗 |
| `features` | [useSearchEngine.ts](../../frontend/src/features/search/model/useSearchEngine.ts) | 当前选中引擎状态管理与 `localStorage` 持久化 |
| `features` | [SearchBar.tsx](../../frontend/src/features/search/ui/SearchBar.tsx) / [SearchBar.css](../../frontend/src/features/search/ui/SearchBar.css) | 毛玻璃搜索栏、引擎下拉切换与键盘/触屏交互 |
| `widgets` | [UserMenuWidget.tsx](../../frontend/src/widgets/user-menu/ui/UserMenuWidget.tsx) / [UserMenuWidget.css](../../frontend/src/widgets/user-menu/ui/UserMenuWidget.css) | 左上角用户头像气泡、下拉菜单面板、轻量提示与无障碍键盘交互挂件 |
| `widgets` | [ClockWidget.tsx](../../frontend/src/widgets/clock/ui/ClockWidget.tsx) / [ClockWidget.css](../../frontend/src/widgets/clock/ui/ClockWidget.css) | 整秒对齐实时时钟、日期星期与 `metaSlot` 副行插槽组件 |
| `widgets` | [useWeather.ts](../../frontend/src/widgets/weather/model/useWeather.ts) / [WeatherWidget.tsx](../../frontend/src/widgets/weather/ui/WeatherWidget.tsx) / [WeatherWidget.css](../../frontend/src/widgets/weather/ui/WeatherWidget.css) | 进页单次定位查天气与纯静态图标/温度展示挂件 |
| `widgets` | [sites.ts](../../frontend/src/widgets/quick-links/config/sites.ts) / [SiteIcon.tsx](../../frontend/src/widgets/quick-links/ui/SiteIcon.tsx) / [QuickLinksWidget.tsx](../../frontend/src/widgets/quick-links/ui/QuickLinksWidget.tsx) / [QuickLinksWidget.css](../../frontend/src/widgets/quick-links/ui/QuickLinksWidget.css) | 常用网站快捷入口配置、统一线面微标与极简轻胶囊挂件 |
| `widgets` | [freedomQuotes.ts](../../frontend/src/widgets/quote/config/freedomQuotes.ts) / [QuoteWidget.tsx](../../frontend/src/widgets/quote/ui/QuoteWidget.tsx) / [QuoteWidget.css](../../frontend/src/widgets/quote/ui/QuoteWidget.css) | 自由主题名言静态语料库、随机展示与点击切换挂件 |
| `widgets` | [useDailyWallpaper.ts](../../frontend/src/widgets/wallpaper/model/useDailyWallpaper.ts) / [WallpaperWidget.tsx](../../frontend/src/widgets/wallpaper/ui/WallpaperWidget.tsx) / [WallpaperWidget.css](../../frontend/src/widgets/wallpaper/ui/WallpaperWidget.css) | Bing 近 8 天每日壁纸主备直链加载、当日切换记忆、双层无缝交叉淡入、暗色可读性遮罩与右下角切换按钮挂件 |
| `pages` | [HomePage.tsx](../../frontend/src/pages/home/ui/HomePage.tsx) / [HomePage.css](../../frontend/src/pages/home/ui/HomePage.css) | 首页装配（深色氛围兜底渐变、每日壁纸背景与黄金重心两段式布局） |

## 4. 构建与验证

```bash
cd frontend
npm run dev    # 本地预览
npm run build  # TypeScript 严格模式检查（tsc --noEmit）与 Vite 生产打包
```
