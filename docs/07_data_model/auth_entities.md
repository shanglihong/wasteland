# 认证相关数据模型规范（User 与 QR 实体）

本文档定义 Wasteland 前端认证体系的标准化数据模型，包括共享登录渠道枚举、用户与会话实体（`entities/user`）及扫码登录二维码实体（`entities/qr`）。

## 1. 分层与依赖边界

遵循 FSD 单向依赖原则与「禁止实体间相互依赖」约束：

```text
shared/config/authProvider.ts  （登录渠道枚举、类型守卫、展示名映射）
  ├── entities/user            （用户主体、渠道身份、会话状态、持久化校验与头像组件）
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

## 3. User 与 Session 实体

源文件：[types.ts](../../frontend/src/entities/user/model/types.ts)、[storage.ts](../../frontend/src/entities/user/model/storage.ts)

### 3.1 核心设计原则

- **剥离展示衍生字段**：不存储 `initials`、`subtitle` 等视图字段，头像首字与渠道展示文案由纯函数 [userDisplay.ts](../../frontend/src/entities/user/lib/userDisplay.ts) 动态计算。
- **区分用户主体与登录渠道身份**：`User` 表示本系统内的自然人主体，`AuthIdentity` 表示本次会话使用的第三方渠道及其外部标识；二者在 `UserSession` 中组合，`provider` 仅在 `identity.provider` 保留单一事实来源。
- **零 Mock 残留**：不内置任何本地 mock 用户数据，本地缓存校验不通过时一律回退为 `guest` 游客态并清理失效缓存。

### 3.2 字段定义

#### `User`（用户主体）

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `string` | 是 | 系统内部用户唯一标识（非空字符串） |
| `name` | `string` | 是 | 用户展示名称 / 昵称（非空字符串） |
| `avatarUrl` | `string` | 否 | 头像地址 |
| `email` | `string` | 否 | 联系邮箱 |

#### `AuthIdentity`（按渠道判别联合）

| 渠道 | `provider` | 必填标识 | 可选标识 |
| :--- | :--- | :--- | :--- |
| 飞书（`FeishuAuthIdentity`） | `'feishu'` | `openId: string` | `unionId?: string`, `tenantKey?: string` |
| 微信（`WechatAuthIdentity`） | `'wechat'` | `openId: string` | `unionId?: string` |

#### `UserSession`（会话状态）

| 状态 | `status` | `user` | `identity` |
| :--- | :--- | :--- | :--- |
| 游客态 | `'guest'` | `null` | `null` |
| 已登录态 | `'authenticated'` | `User` | `AuthIdentity` |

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
