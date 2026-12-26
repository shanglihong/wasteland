# 前端多端响应式与字号规范

本指南约束 `frontend/` 目录下的小屏（移动端）、标准桌面屏与大屏（1080p / 2K / 4K）的响应式适配与字号阶梯设计，完整规范说明见 [responsive_and_typography.md](../../docs/05_ux_specification/responsive_and_typography.md)。

## 一、 标准视口档位与断点

严禁随意发明散落断点（如 `400px`、`720px`、`1200px`），全站统一以下三档视口划分：

| 档位              | 视口宽度         | 媒体查询                                         | 核心职责                                                                          |
| :---------------- | :--------------- | :----------------------------------------------- | :-------------------------------------------------------------------------------- |
| 小屏（Mobile）    | `<= 640px`       | `@media (max-width: 640px)`                      | 页边安全留白 `16px`，浮层最大宽 `calc(100vw - 32px)`，主要交互热区 `>= 40px~44px` |
| 标准屏（Desktop） | `641px ~ 1679px` | 默认样式                                         | 流体令牌下限至中段，兼顾 13"/14" 笔记本（1280/1440）紧凑比例                      |
| 大屏（Large）     | `>= 1680px`      | `@media (min-width: 1680px)`（仅结构变化时使用） | 常规字号与间距优先由流体令牌自适配至上限，避免重复写大屏覆盖规则                  |

## 二、 统一字号令牌约束

所有常规文本字号**必须**优先引用 [tokens.css](../../frontend/src/shared/styles/tokens.css) 中定义的 5 档流体字号令牌，**禁止**在组件 CSS 中散落手写私有 `clamp()` 字号：

- `--text-xs`：`clamp(11px, 0.72vw, 12px)` — 仅用于紧凑徽章、状态角标、行内代码（全站最低可读字号 `11px`；严禁用于表单字段标题 Label）
- `--text-sm`：`clamp(12px, 0.78vw, 14px)` — 列表副标题、工作区侧栏导航与子目录项、顶栏面包屑、表单字段标题（Label）、状态/百分比、辅助说明、名言出处、提示/异常气泡、底部引导与次级操作链接
- `--text-base`：`clamp(14px, 0.94vw, 16px)` — 弹出菜单项、设置页侧栏导航、Tab、常规操作按钮（含弹框底部按钮）、列表主标题与正文
- `--text-md`：`clamp(15.5px, 1.04vw, 17.5px)` — 浮窗/卡片标题、遮罩状态标题
- `--text-lg`：`clamp(16px, 1.1vw, 19px)` — 搜索输入框、时钟副行、独立过渡页主标题

> 展示型超大数字（如主时钟）可作为特例保留组件独立公式，不纳入常规文本阶梯。全站默认统一使用 `--font-sans`，未引入中文字体包前避免在标题或正文中混用 `--font-serif`（防止 Windows 回退中易宋体伪粗体发虚）。

## 三、 统一流体图标、控件尺寸与层级令牌约束

严禁在组件 CSS 中重复手写私有的图标/按钮 `clamp()` 尺寸、语义色 hex/rgba 或零散 `z-index`，必须统一引用 [tokens.css](../../frontend/src/shared/styles/tokens.css) 令牌：

- **4 档流体图标阶梯**：
  - `--icon-xs`：`clamp(12.5px, 0.85vw, 15px)` — 底栏微标、行内悬停外链箭头
  - `--icon-sm`：`clamp(14px, 0.95vw, 16px)` — 二级 Tab 图标、浮窗关闭与刷新图标
  - `--icon-md`：`clamp(15.5px, 1.05vw, 18px)` — 一级 Tab 图标、常用网站微标、用户菜单项图标、概要卡图标
  - `--icon-lg`：`clamp(18px, 1.25vw, 22px)` — 顶栏圆形主按钮图标（资讯、阅读进度、换壁纸）
- **标准控件、页面布局与浮层边界**：
  - 独立页面容器与留白：`--page-max-width-md`（阅读/表单双栏型独立页）、`--page-max-width-lg`（宽网格/书架型独立页）、`--page-padding-x` / `--page-padding-y`、`--sidebar-width`（独立页统一左侧导航宽度）、`--surface-padding` / `--card-padding`、`--surface-page-bg`（深海渐变页面底色）；严禁在各业务 CSS 中重复手写私有 `@media (min-width: 1680px)` 覆盖宽度。
  - 控件与浮层：`--content-max-width`（主内容黄金阅读宽度）、`--modal-width-sm` / `--modal-width-md`（标准模态弹窗宽度）、`--control-height` / `--control-height-sm` / `--control-padding-x` / `--control-padding-x-sm`、`--badge-height`（所有计数徽章统一复用，禁止手写 `18px` 等固定像素高）、`--top-btn-size`、`--panel-icon-btn-size`、`--panel-max-width-mobile`、`--panel-max-height`。
- **语义状态与层级**：`--accent-*`（全站主按钮唯一标准：常态 `--accent-bg` / `--accent-border` / `--accent-text`，hover `--accent-bg-hover` / `--accent-border-hover`）、`--warning-*`、`--success-*`、`--danger-*`、`--glass-row-divider`、`--scrollbar-thumb*`，以及完整层级阶梯 `--z-base` / `--z-footer` / `--z-content` / `--z-search` / `--z-search-menu` / `--z-top-bar` / `--z-popover` / `--z-tooltip` / `--z-drawer` / `--z-drawer-preview` / `--z-toast`。

## 四、 布局、第三方画布与无障碍红线

1. **第三方固定像素画布**（如飞书 `300px` 二维码 iframe）：使用 `width: min(300px, 100%); aspect-ratio: 1;` 无断点自适应极窄屏，大屏保持原画幅居中并由卡片内边距提供呼吸感，严禁强行拉伸导致失真。
2. **基础组件解耦**：`shared/ui` 通用组件禁止硬编码特定业务容器的边距或留白（如 `calc(100vw - 88px)`），定位与视口上限约束由调用方布局容器承担。
3. **绝对定位折行防塌陷**：附着于窄触发器（如头像按钮）旁的绝对定位多行浮层/气泡，必须配合 `width: max-content` 与 `max-width` 使用，避免窄包含块触发 `min-content` 竖排塌陷；多行气泡顶部应与触发器齐平向下伸展，防止溢出视口顶部。
4. **减弱动效**：所有带 `transition` 或 `animation` 的组件必须声明 `@media (prefers-reduced-motion: reduce)` 降级规则。
