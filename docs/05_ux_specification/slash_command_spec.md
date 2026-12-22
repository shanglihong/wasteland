# 搜索框斜杠指令（`/`）扩展规范

本规范定义 Wasteland 首页搜索框通过 `/` 呼出非搜索工具的统一交互模式、文案红线与前端扩展契约，确保后续接入各类小工具（打开弹窗、输入提交等）时保持一致体验与零耦合。

---

## 一、 核心原则

1. **默认态纯粹**：首页搜索框默认始终为单行网页搜索，不常驻额外模式按钮。
2. **首字符触发**：仅当输入框内容以 `/`（兼容中文输入法下的 `、`）开头且不含空格/换行时呼出指令菜单，避免在网址或普通搜索词中误触发。
3. **两种原语覆盖全部场景**：所有扩展工具统一收敛为「动作直达型」与「输入提交型」，不引入第三套交互范式。
4. **对修改关闭、对扩展开放**：`SearchBar` 只负责指令解析、菜单渲染与键盘调度，严禁在搜索框内部硬编码任何具体工具的业务逻辑。

---

## 二、 两种交互原语

### 1. 动作直达型（`kind: 'action'`）

适用于**无需先输入内容**的工具或操作，例如：打开工具弹窗/抽屉、切换壁纸、打开设置。

- **触发**：开头输入 `/` → 方向键/鼠标选中 → `Enter` 或点击立即执行 `onExecute()`。
- **状态收尾**：执行后自动清空输入框，保持默认搜索态。

### 2. 输入提交型（`kind: 'input'`）

适用于**先输入文本或参数再执行**的工具，例如：`/n` 记闪念、`/t` 设今日一件事、`/f` 开专注计时。

- **触发**：
  - 在 `/` 菜单中选中并回车/点击；
  - 熟手直接输入 `/触发词 + 空格`（如 `/n `）秒切，自动消耗前缀并保留后续内容。
- **模式态表现**：
  - 左侧搜索引擎按钮替换为当前模式的纯图标圆形按钮（点击可返回搜索态）；
  - 外框附加克制的 `--accent-border-hover` 微光；
  - 右侧提交图标从放大镜切换为执行/回车图标；
  - 根据指令配置决定单行或自适应多行输入（`multiline: true` 时支持 `Shift + Enter` 换行）。
- **提交与收尾**：
  - `Enter`（非输入法组合态）触发 `onSubmit(value)`，默认提交后自动退回搜索态（除非声明 `stayInMode: true`）；
  - 空内容直接回车时，若配置了 `onEmptySubmit()` 则执行它（如打开对应管理抽屉）并退回搜索态。
- **退出**：支持 `Esc`、内容为空时按 `Backspace`、或点击左侧模式胶囊，立即退回默认搜索态。

---

## 三、 前端注册契约（TypeScript）

指令由 `features/search` 暴露统一类型定义，具体工具在 `pages/home` 装配并通过 `commands` prop 注入 `SearchBar`：

```ts
export interface SearchCommandBase {
  id: string;
  trigger: string;             // 主触发词，如 '/n'
  aliases?: readonly string[]; // 可选全拼别名，如 ['/note']
  label: string;               // 2~4 字短名称，如 '闪念'
  description: string;         // 不超过 10 字的简短说明
  icon: React.ReactNode;       // 统一 24x24 线性 SVG 图标
  ariaLabel?: string;          // 无障碍表单标签
}

export interface SearchActionCommand extends SearchCommandBase {
  kind: 'action';
  onExecute: () => void;
}

export interface SearchInputCommand extends SearchCommandBase {
  kind: 'input';
  placeholder: string;         // 不超过 12 字，不写按键教学
  submitLabel?: string;        // 提交按钮无障碍文案，如 '存入闪念盒'
  multiline?: boolean;         // 是否允许 Shift+Enter 多行输入
  stayInMode?: boolean;        // 提交后是否停留在当前模式，默认 false
  onSubmit: (value: string) => void;
  onEmptySubmit?: () => void;
}

export type SearchCommand = SearchActionCommand | SearchInputCommand;
```

---

## 四、 命名与文案红线

1. **触发词**：统一为 `/` + 1~2 位小写英文字母（如 `/n`、`/t`、`/f`），严禁与已有指令冲突；可选配全拼别名（如 `/note`）。
2. **文案极简**：
   - `label`：2~4 字；
   - `description`：不超过 10 字，不写括号补充说明；
   - `placeholder`：不超过 12 字，不写 `Enter / Esc` 等按键教学；
   - 指令菜单不展示教学顶栏，直接呈现选项列表。
3. **无障碍与动效**：严格复用 `tokens.css` 的流体字号、图标与语义色令牌，并保留 `@media (prefers-reduced-motion: reduce)` 降级。

---

## 五、 FSD 层级边界

- `features/search`：定义 `SearchCommand` 契约、指令匹配算法与通用 `SearchBar` UI；**禁止**反向 import 具体业务实体或 `widgets/`（如 `entities/scratch-note`、`widgets/scratch-notes`）。
- `pages/home`：作为页面编排层，组合各 `entities` / `widgets` 能力，生成 `SearchCommand[]` 注入 `SearchBar`。
- 新增一个 `/` 工具的标准流程：实现工具自身切片 → 在 `pages/home` 追加一条 `SearchCommand` 注册项 → 无需修改 `SearchBar`。
