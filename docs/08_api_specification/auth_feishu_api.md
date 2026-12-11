# 飞书扫码登录与回调 API 规范

本文档定义 Wasteland 飞书扫码授权、后端直收回调重定向、会话查询与退出登录的前后端通信协议契约及后端持久化边界。

---

## 1. 整体交互时序

```text
浏览器（首页 SPA）                         Wasteland 后端 (/api/auth/*)              飞书服务
     │                                               │                                 │
     │ 1. 打开扫码面板，POST /api/auth/lark/authorize  │                                 │
     │ ─────────────────────────────────────────────>│                                 │
     │    200 OK + Set-Cookie(wasteland_oauth_state) │                                 │
     │           + { code: "OK", data: { gotoUrl } } │                                 │
     │ <─────────────────────────────────────────────│                                 │
     │                                               │                                 │
     │ 2. 使用 gotoUrl 加载 QRLogin SDK 渲染二维码      │                                 │
     │ ───────────────────────────────────────────────────────────────────────────────>│
     │                                               │                                 │
     │ 3. 用户扫码确认，postMessage(tmp_code)          │                                 │
     │ <───────────────────────────────────────────────────────────────────────────────│
     │                                               │                                 │
     │ 4. 浏览器跳转至 gotoUrl + &tmp_code=xxx         │                                 │
     │ ───────────────────────────────────────────────────────────────────────────────>│
     │                                               │                                 │
     │ 5. 飞书 302 回调至同源后端路径：                 │                                 │
     │    GET /api/auth/lark/callback?code=xxx&state=yyy                               │
     │    （同源 SameSite=Lax 自动携带 state Cookie）   │                                 │
     │ ─────────────────────────────────────────────>│                                 │
     │                                               │ 6. 校验并清除 state Cookie       │
     │                                               │ 7. code 换取 access_token        │
     │                                               │ <──────────────────────────────>│
     │                                               │ 8. 拉取飞书用户基础信息           │
     │                                               │ <──────────────────────────────>│
     │                                               │ 9. Redis 写入会话与展示资料快照   │
     │ 10. 302 Found -> Location: /                  │                                 │
     │     + Set-Cookie(wasteland_session, HttpOnly) │                                 │
     │     （失败则 302 -> /?auth_error=<错误码>）     │                                 │
     │ <─────────────────────────────────────────────│                                 │
     │                                               │                                 │
     │ 11. 浏览器直达首页 /（无前端中间页）              │                                 │
     │     - 成功：启动时 GET /api/auth/me 恢复用户态   │                                 │
     │     - 失败：读取 ?auth_error 映射中文气泡提示并  │                                 │
     │             立即清理地址栏 query 参数            │                                 │
```

---

## 2. 通用协议约定

- **同源路径**：所有认证接口统一挂载在 `/api/auth/*` 下。
  - **本地开发**：Vite 开发服务器（`http://localhost:5173`）通过 `server.proxy` 将 `/api` 代理至后端（默认 `http://127.0.0.1:8080`），确保与前端同源携带 Cookie 且后端返回 `Location: /` 时浏览器自动回到 `http://localhost:5173/`。
  - **线上部署**：宝塔 Nginx 通过 `location ^~ /api/` 同域反代至后端 `127.0.0.1:8080`（见 [backend_ci_cd_guide.md](../11_integration_and_deployment/backend_ci_cd_guide.md)）。
- **凭证传递**：前端调用 `/api/auth/*` 必须携带 `credentials: 'include'`；前端不读写任何会话 Token 或 OAuth `state`，均由后端 `HttpOnly` Cookie 承载。
- **飞书回调地址**：统一且仅使用 `/api/auth/lark/callback`。后端配置的 `allowed_redirect_uris` 需为 `<站点 origin>/api/auth/lark/callback`，且必须与飞书开放平台后台「安全设置 -> 重定向 URL」逐字符一致。
- **JSON 响应格式**（适用于非重定向接口）：
  - 成功响应统一返回 `200 OK` 与通用外层包装结构 `{ "code": "OK", "data": ... }`（无业务返回数据时省略 `data` 字段，仅返回 `{ "code": "OK" }`）：
    ```json
    {
      "code": "OK",
      "data": {}
    }
    ```
  - 失败响应使用标准 HTTP 状态码与统一错误体（与成功响应共用字符串类型的 `code` 字段）：
    ```json
    {
      "code": "AUTH_UNAUTHORIZED",
      "message": "未登录或会话已失效"
    }
    ```

---

## 3. 接口明细

### 3.1 获取飞书扫码授权地址

- **Endpoint**：`POST /api/auth/lark/authorize`
- **用途**：前端打开飞书扫码面板时调用；后端生成防 CSRF 随机 `state`，下发短时 `HttpOnly` state Cookie，并返回完整组装好的飞书授权地址 `gotoUrl`。

#### 成功响应（`200 OK`）

响应头设置 OAuth 防重放状态 Cookie（10 分钟过期，仅对回调路径发送）：

```http
Set-Cookie: wasteland_oauth_state=<opaque_state>; Path=/api/auth/lark/callback; HttpOnly; SameSite=Lax; Max-Age=600
```

> 生产 HTTPS 环境下必须附带 `Secure` 属性。

响应体：

```json
{
  "code": "OK",
  "data": {
    "gotoUrl": "https://passport.feishu.cn/suite/passport/oauth/authorize?client_id=cli_xxx&redirect_uri=http%3A%2F%2Flocalhost%3A5173%2Fapi%2Fauth%2Flark%2Fcallback&response_type=code&state=xxx"
  }
}
```

#### 错误响应

| HTTP 状态码 | 错误码 (`code`) | 含义 |
| :--- | :--- | :--- |
| `503` | `AUTH_PROVIDER_UNCONFIGURED` | 后端尚未配置飞书 `app_id`、`app_secret` 或回调地址 |
| `500` | `INTERNAL_ERROR` | 服务端生成随机 `state` 失败 |

---

### 3.2 飞书授权回调（后端直收并 302 跳转首页）

- **Endpoint**：`GET /api/auth/lark/callback`
- **用途**：由飞书开放平台在用户扫码确认后通过浏览器 `302` 直接跳转触发；后端校验并清除 `wasteland_oauth_state` Cookie，使用配置中的 `redirect_uri` 与 `code` 完成换票和资料拉取，签发会话 Cookie 并重定向回首页 `/`。

#### 查询参数

| 参数 | 必填 | 说明 |
| :--- | :--- | :--- |
| `code` | 成功回调必填 | 飞书回传的一次性授权码 |
| `state` | 成功回调必填 | 与 `wasteland_oauth_state` Cookie 一致的防 CSRF 随机串 |
| `error` | 拒绝授权时携带 | 飞书回传的取消/拒绝授权标识（如 `access_denied`） |

#### 成功响应（`302 Found`）

清除 `wasteland_oauth_state` Cookie，下发会话 Cookie，并重定向回站点首页 `/`：

```http
HTTP/1.1 302 Found
Set-Cookie: wasteland_oauth_state=; Path=/api/auth/lark/callback; HttpOnly; SameSite=Lax; Max-Age=0
Set-Cookie: wasteland_session=<opaque_session_id>; Path=/; HttpOnly; SameSite=Lax; Max-Age=604800
Location: /
Cache-Control: no-store
```

> 生产 HTTPS 环境下所有认证 Cookie 必须附带 `Secure` 属性。

#### 失败响应（`302 Found`）

清除 `wasteland_oauth_state` Cookie，并重定向回首页携带固定错误码参数（严禁通过 URL 传递任意明文错误文案，防止 URL 钓鱼注入）：

```http
HTTP/1.1 302 Found
Set-Cookie: wasteland_oauth_state=; Path=/api/auth/lark/callback; HttpOnly; SameSite=Lax; Max-Age=0
Location: /?auth_error=<ERROR_CODE>
Cache-Control: no-store
```

#### 回调错误码枚举（`auth_error`）

| 错误码 | 含义 |
| :--- | :--- |
| `AUTH_CANCELLED` | 用户取消或未完成飞书授权 |
| `AUTH_STATE_INVALID` | `state` 缺失、过期或与 Cookie 不匹配 |
| `AUTH_INVALID_PARAMS` | 缺少 `code` 或参数格式非法 |
| `AUTH_INVALID_CODE` | 飞书授权码无效、已使用或已过期 |
| `AUTH_PROVIDER_ERROR` | 调用飞书上游换票或用户信息接口失败 |
| `AUTH_USER_DISABLED` | 对应的系统账号已被禁用，拒绝登录 |
| `INTERNAL_ERROR` | 服务端持久化或会话写入失败 |

---

### 3.3 获取当前登录用户

- **Endpoint**：`GET /api/auth/me`
- **鉴权**：受 `middleware.Session` 保护。
- **用途**：前端应用启动（含后端回调 `302` 回到首页 `/`）时静默探测当前浏览器 Cookie 对应的有效会话，恢复内存用户展示资料。

#### 成功响应（`200 OK`）

仅返回前端最小展示视图模型，严禁下发 `open_id`、`union_id`、`tenant_key` 或飞书 `access_token`：

```json
{
  "code": "OK",
  "data": {
    "user": {
      "id": "usr_01j9x7k8...",
      "name": "张三",
      "provider": "feishu",
      "avatarUrl": "https://s1-imfile.feishucdn.com/...",
      "email": "zhangsan@example.com"
    }
  }
}
```

#### 未登录或会话失效（`401 Unauthorized`）

```json
{
  "code": "AUTH_UNAUTHORIZED",
  "message": "未登录或会话已失效"
}
```

> 前端收到 `401` 时应静默将 Redux `user` 保持为 `null`，不弹出错误提示。

---

### 3.4 退出登录

- **Endpoint**：`POST /api/auth/logout`
- **用途**：销毁 Redis 中对应会话并清除浏览器 `wasteland_session` Cookie。该接口应保持幂等，即使当前未携带有效 Cookie 也返回成功并下发清 Cookie 头。

#### 成功响应（`200 OK`）

响应头清除 Cookie：

```http
Set-Cookie: wasteland_session=; Path=/; HttpOnly; SameSite=Lax; Max-Age=0
```

响应体：

```json
{
  "code": "OK"
}
```

---

## 4. 后端对接与持久化约定

1. **飞书上游接口配套**：
   - 授权入口：`https://passport.feishu.cn/suite/passport/oauth/authorize`（由后端 `POST /api/auth/lark/authorize` 统一拼接下发）。
   - 换票与资料接口：`POST https://passport.feishu.cn/suite/passport/oauth/token` 与 `GET https://passport.feishu.cn/suite/passport/oauth/userinfo`。
   - 上述上游 URL、`app_id`、`app_secret`、`allowed_redirect_uris` 均收敛在后端 YAML 配置中（密钥仅存放在被 `.gitignore` 忽略的 `backend/config.local.yaml` 及私有配置仓库 `backend/config.yaml`）。
2. **Redis 会话管理**：
   - 使用高熵随机串生成不透明 `session_id`，键名建议为 `wasteland:auth:session:<session_id>`，存储内部 `user_id`、`provider`、最小展示资料快照（`name`、`avatarUrl`、`email`）与签发时间，按配置 TTL 自动过期；登出时立即 `DEL`。
3. **MySQL 持久化（`user` 领域接入）**：
   - 登录回调通过 `user` 领域按 `(provider, provider_open_id)` 查询 `user_identities` 与 `users` 主档（模型定义见 [user_domain_model.md](../07_data_model/user_domain_model.md)）：
     - 命中已有正常状态账号时，直接复用已有 `users.user_id` 及已存主档资料签发 Redis 会话（本期 `user` 域仅提供查询与创建，不覆盖更新资料）；
     - 命中禁用状态账号（`status = 'disabled'`）时，拒绝签发会话并重定向至 `/?auth_error=AUTH_USER_DISABLED`；
     - 未命中时在事务内原子创建 `users` 与 `user_identities` 记录；若并发首次登录触发唯一键冲突，则自动回查一次以保证幂等。
   - `GET /api/auth/me` 本期保持直接读取 Redis 会话快照不变，协议与前端完全兼容。
