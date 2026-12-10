# 认证相关数据模型规范（User 与 QR 实体）

本文档定义 Wasteland 前端认证体系的标准化数据模型，包括共享登录渠道枚举、用户与会话实体（`entities/user`）及扫码登录二维码实体（`entities/qr`）。

## 1. 分层与依赖边界

遵循 FSD 单向依赖原则与「禁止实体间相互依赖」约束：

```text
shared/config/authProvider.ts  （登录渠道枚举、类型守卫、展示名映射）
  ├── entities/user            （当前用户内存视图模型、状态切片与头像组件）
  └── entities/qr              （二维码实体、渠道配置、飞书官方 SDK 挂载与渠道图标）
        └── features/auth      （扫码登录浮窗编排、认证动作）
```

## 2. 共享登录渠道契约

源文件：[authProvider.ts](../../frontend/src/shared/config/authProvider.ts)

| 类型 / 常量 | 定义 | 说明 |
| :--- | :--- | :--- |
| `AuthProvider` | `'feishu' \| 'wechat'` | 系统支持的登录渠道枚举 |
| `AUTH_PROVIDERS` | `['feishu', 'wechat']` | 有序渠道列表 |
| `AUTH_PROVIDER_LABELS` | `{ feishu: '飞书', wechat: '微信' }` | 渠道中文显示名称映射 |
| `isAuthProvider(value)` | 类型守卫 | 运行时校验渠道值是否合法 |
| `getAuthProviderLabel(provider)` | `string` | 获取渠道中文名称 |

## 3. 当前用户视图模型（User）

源文件：[types.ts](../../frontend/src/entities/user/model/types.ts)、[userSlice.ts](../../frontend/src/entities/user/model/userSlice.ts)

### 3.1 安全边界与核心设计原则

- **认证凭证由服务端隔离管理**：真实会话凭证仅由后端通过 `HttpOnly` + `Secure` + `SameSite=Lax` Cookie 维护，前端 JavaScript 不可读写，也不在 `localStorage` 等客户端持久化存储中保存任何认证或用户信息。
- **纯内存态与最小暴露**：前端 Redux 状态切片（`User | null`）仅在内存中保存当前登录用户用于界面展示的最小资料，不持有第三方底层身份标识（如 `openId`、`unionId`、`tenantKey`）；初始态为 `null`（未登录），不引入「游客」概念，页面加载后应通过后端接口（如 `GET /api/auth/me`）确认登录态，退出登录时同步销毁服务端会话并清空内存态。
- **剥离展示衍生字段**：不存储 `initials`、`subtitle` 等视图字段，头像首字与渠道展示文案由纯函数 [userDisplay.ts](../../frontend/src/entities/user/lib/userDisplay.ts) 动态计算。
- **零 Mock 残留**：不内置任何本地 mock 用户数据。

### 3.2 字段定义

#### `User`（当前登录用户展示模型）

Redux `user` 切片状态类型为 `User | null`：已登录时为 `User` 对象，未登录时为 `null`。

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `string` | 是 | 系统内部用户唯一标识（非空字符串） |
| `name` | `string` | 是 | 用户展示名称 / 昵称（非空字符串） |
| `provider` | `AuthProvider` | 是 | 当前登录渠道，仅用于界面展示渠道标签 |
| `avatarUrl` | `string` | 否 | 头像地址 |
| `email` | `string` | 否 | 联系邮箱（按需由服务端返回，可脱敏） |

## 4. QR 实体

源文件：[types.ts](../../frontend/src/entities/qr/model/types.ts)、[channels.ts](../../frontend/src/entities/qr/config/channels.ts)、[feishuQrSdk.ts](../../frontend/src/entities/qr/api/feishuQrSdk.ts)

### 4.1 渠道配置实体 `QrChannel`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `provider` | `AuthProvider` | 是 | 渠道标识 |
| `label` | `string` | 是 | 渠道名称 |
| `available` | `boolean` | 是 | 当前是否可用（飞书 `true`，微信 `false`） |
| `badge` | `string` | 否 | 状态标签（如 `'敬请期待'`） |
| `hint` | `string` | 是 | 引导提示文案 |

### 4.2 二维码生命周期状态 `QrCodeStatus`

`'idle' | 'loading' | 'ready' | 'scanned' | 'expired' | 'unconfigured' | 'error'`

### 4.3 二维码负载 `QrCodePayload`（按渠道判别联合）

| 渠道 | `provider` | `mode` | 字段说明 |
| :--- | :--- | :--- | :--- |
| 飞书（`FeishuQrPayload`） | `'feishu'` | `'sdk'` | `gotoUrl: string`, `width: number`, `height: number`（官方 `LarkSSOSDKWebQRCode-1.0.3.js` 挂载） |
| 微信（`WechatQrPayload`） | `'wechat'` | `'sdk' \| 'image'` | `qrImageUrl?: string`, `width: number`, `height: number`（预留契约，当前不对接） |

### 4.4 二维码实体状态快照 `QrCodeEntity`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `provider` | `AuthProvider` | 是 | 所属渠道 |
| `status` | `QrCodeStatus` | 是 | 当前二维码生命周期状态 |
| `payload` | `QrCodePayload \| null` | 是 | 当前二维码负载，未就绪或异常时为 `null` |
| `errorMessage` | `string` | 否 | 异常状态下的可读错误信息 |
