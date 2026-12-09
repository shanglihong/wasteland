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
- **实时时钟**：展示 `HH:mm:ss` 与中文日期星期（如 `12月9日 星期三`）；按 `1000 - (Date.now() % 1000)` 递归 `setTimeout` 整秒对齐防跳秒，并监听 `visibilitychange` 在标签页切回前台时立即校准。

## 2. 视觉与响应式规范

### 2.1 深色通透毛玻璃令牌

所有核心视觉变量收拢在 [tokens.css](../../frontend/src/shared/styles/tokens.css)：

| 维度 | 规范值 | 说明 |
| :--- | :--- | :--- |
| 背景风格 | 固定深蓝灰多层径向光晕渐变 | 纯 CSS 实现，零外部图源依赖，无背景切换控件 |
| 搜索框表面 | 常态 `12%` → 悬停 `14%` → 聚焦 `16%` 柔白半透明 | 克制平滑的状态梯度，仅非激活态响应悬停，无生硬外描边 |
| 毛玻璃滤镜 | `blur(28px) saturate(160%)` | 搭配顶部 `1px` 内高光与柔和弥散阴影 |
| 下拉面板 | `rgba(15, 23, 42, 0.78)` + `1px` 柔白细边 | 兼顾通透感与深色背景下的文字可读性 |
| 引擎图标 | 饱满简洁品牌彩色 SVG + `drop-shadow` | 内联矢量无裂图，百度渐变使用 `useId()` 隔离 ID |
| 动效降级 | `@media (prefers-reduced-motion: reduce)` | 尊重系统减弱动态效果偏好 |

### 2.2 全尺寸黄金视线位布局

覆盖移动端、Mac 13 寸（1280/1440）与 1080p/2K/4K 大屏，确保搜索框在桌面各尺寸下统一锚定于约 `45%` 视口高度，且 13 寸矮视口展开 6 项下拉菜单不溢出：

| 元素 | CSS 规则 | 效果说明 |
| :--- | :--- | :--- |
| 页面垂直定位 | `min-height: 100dvh; justify-content: center; padding: clamp(24px, 4vh, 48px) 24px clamp(120px, 22vh, 280px); overflow-x: hidden` | 黄金视线位居中，允许矮屏自然纵向滚动防裁切 |
| 时钟与搜索栏间距 | `gap: clamp(20px, 3.4vh, 42px)` | 随视口高度自适应呼吸间距 |
| 主时间字号 | `clamp(44px, min(5.2vw, 9.6vh), 96px)` + `tabular-nums` | 宽高联合约束，兼顾 13 寸矮屏收束与大屏气场 |
| 搜索框尺寸 | `max-width: clamp(560px, 44vw, 760px); height: clamp(52px, 4.2vw, 66px)` | 内部字号、按钮、图标与下拉面板宽度同步流体缩放 |

## 3. FSD 代码结构

模块严格遵循 Feature-Sliced Design 单向依赖（`pages` → `widgets` / `features` → `entities` → `shared`），跨层仅通过各模块 `index.ts` 导出访问：

| 分层 | 文件 | 职责 |
| :--- | :--- | :--- |
| `shared` | [tokens.css](../../frontend/src/shared/styles/tokens.css) | 全局颜色、毛玻璃表面、阴影与动效令牌 |
| `entities` | [types.ts](../../frontend/src/entities/search-engine/model/types.ts) | `SearchEngineId` 与 `SearchEngine` 类型定义 |
| `entities` | [engines.ts](../../frontend/src/entities/search-engine/model/engines.ts) | 内置引擎列表、类型守卫与 `buildSearchUrl` 纯函数 |
| `entities` | [EngineIcon.tsx](../../frontend/src/entities/search-engine/ui/EngineIcon.tsx) | 6 个搜索引擎的彩色内联 SVG 图标组件 |
| `features` | [useSearchEngine.ts](../../frontend/src/features/search/model/useSearchEngine.ts) | 当前选中引擎状态管理与 `localStorage` 持久化 |
| `features` | [SearchBar.tsx](../../frontend/src/features/search/ui/SearchBar.tsx) / [SearchBar.css](../../frontend/src/features/search/ui/SearchBar.css) | 毛玻璃搜索栏、引擎下拉切换与键盘/触屏交互 |
| `widgets` | [ClockWidget.tsx](../../frontend/src/widgets/clock/ui/ClockWidget.tsx) / [ClockWidget.css](../../frontend/src/widgets/clock/ui/ClockWidget.css) | 整秒对齐实时时钟与日期星期展示组件 |
| `pages` | [HomePage.tsx](../../frontend/src/pages/home/ui/HomePage.tsx) / [HomePage.css](../../frontend/src/pages/home/ui/HomePage.css) | 首页装配、固定深色氛围背景与黄金重心布局 |

## 4. 构建与验证

```bash
cd frontend
npm run dev    # 本地预览
npm run build  # TypeScript 严格模式检查（tsc --noEmit）与 Vite 生产打包
```
