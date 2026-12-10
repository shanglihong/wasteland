# 飞书扫码登录与回调 API 规范

本文档定义 Wasteland 飞书扫码登录回调、会话查询与退出登录的前后端通信协议契约及后端持久化边界。当前阶段已定稿接口规范并落地前端对接；后续后端实现应严格遵循本契约。

---

## 1. 整体交互时序

```text
浏览器（前端 SPA）                         飞书服务                          Wasteland 后端
     │                                       │                                    │
     │ 1. 加载 QRLogin SDK 并渲染二维码       │                                    │
     │    goto = authorize?client_id&        │                                    │
     │           redirect_uri&state          │                                    │
     │ ─────────────────────────────────────>│                                    │
     │                                       │                                    │
     │ 2. 用户扫码确认，postMessage(tmp_code) │                                    │
     │ <─────────────────────────────────────│                                    │
     │                                       │                                    │
     │ 3. 暂存 state 至 sessionStorage        │                                    │
     │    重定向至 goto + &tmp_code=xxx       │                                    │
     │ ─────────────────────────────────────>│                                    │
     │                                       │                                    │
     │ 4. 302 回调至 /auth/lark/callback      │                                    │
     │    ?code=xxx&state=yyy                │                                    │
     │ <─────────────────────────────────────│                                    │
     │                                       │                                    │
     │ 5. 校验 state 并请求 POST /api/auth/lark/callback                          │
     │ ──────────────────────────────────────────────────────────────────────────>│
     │                                       │ 6. code 换取 access_token           │
     │                                       │ <──────────────────────────────────│
     │                                       │ 7. 拉取飞书用户基础信息             │
     │                                       │ <──────────────────────────────────│
     │                                       │        8. MySQL 匹配/创建用户       │
     │                                       │        9. Redis 写入会话            │
     │ 10. 200 OK + Set-Cookie(HttpOnly) + { code: "OK", data: { user } }         │
     │ <──────────────────────────────────────────────────────────────────────────│
     │ 11. 成功写入 Redux 内存态并 replace 跳转 `/`；失败则携带异常消息 replace   │
     │     返回 `/` 并在左上角头像旁以异常气泡展示原因                             │
```

---

## 2. 通用协议约定

- **同源路径**：所有认证接口统一挂载在 `/api/auth/*` 下。
  - **本地开发**：Vite 开发服务器（`http://localhost:5173`）通过 `server.proxy` 将 `/api` 代理至后端（默认 `http://127.0.0.1:8080`），确保与前端同源携带 Cookie。
  - **线上部署**：宝塔 Nginx 通过 `location ^~ /api/` 同域反代至后端 `127.0.0.1:8080`（见 [backend_ci_cd_guide.md](../11_integration_and_deployment/backend_ci_cd_guide.md)）。
- **凭证传递**：前端调用 `/api/auth/*` 必须携带 `credentials: 'include'`；前端不读写任何会话 Token，会话凭证仅由后端 `HttpOnly` Cookie 承载。
- **前端回调路由**：统一且仅使用 `/auth/lark/callback`。`VITE_FEISHU_REDIRECT_URI` 需配置为 `<站点 origin>/auth/lark/callback`（留空时前端自动回退为 `${window.location.origin}/auth/lark/callback`），且必须与飞书开放平台后台「安全设置 -> 重定向 URL」逐字符一致。
- **响应格式**：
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
      "code": "AUTH_INVALID_CODE",
      "message": "授权码无效或已过期，请重新扫码登录"
    }
    ```

---

## 3. 接口明细

### 3.1 飞书授权回调登录

- **Endpoint**：`POST /api/auth/lark/callback`
- **Content-Type**：`application/json`
- **用途**：前端回调页 `/auth/lark/callback` 提取并校验 URL 中的 `code`、`state` 后调用，完成飞书换票、用户匹配/注册与服务端会话签发。

#### 请求体

```json
{
  "code": "feishu_oauth_code",
  "state": "csrf_random_state",
  "redirectUri": "http://localhost:5173/auth/lark/callback"
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `code` | `string` | 是 | 飞书重定向回传的一次性授权码 |
| `state` | `string` | 是 | 前端发起扫码时生成的防 CSRF 随机串（长度与格式由后端做基础非空校验） |
| `redirectUri` | `string` | 是 | 前端发起授权时使用的完整回调地址；后端需与白名单配置校验一致后再提交给飞书换票接口 |

#### 成功响应（`200 OK`）

响应头设置会话 Cookie：

```http
Set-Cookie: wasteland_session=<opaque_session_id>; Path=/; HttpOnly; SameSite=Lax; Max-Age=604800
```

> 生产 HTTPS 环境下必须附带 `Secure` 属性。

响应体（仅返回前端最小展示视图模型，严禁下发 `open_id`、`union_id`、`tenant_key` 或飞书 `access_token`）：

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

#### 错误响应

| HTTP 状态码 | 错误码 (`code`) | 含义 |
| :--- | :--- | :--- |
| `400` | `AUTH_INVALID_PARAMS` | 缺少 `code` / `state` / `redirectUri` 或参数格式非法 |
| `400` | `AUTH_REDIRECT_URI_MISMATCH` | `redirectUri` 不在后端允许的回调地址白名单内 |
| `401` | `AUTH_INVALID_CODE` | 飞书授权码无效、已使用或已过期 |
| `502` | `AUTH_PROVIDER_ERROR` | 调用飞书上游换票或用户信息接口失败 |
| `500` | `INTERNAL_ERROR` | 服务端持久化或会话写入失败 |

---

### 3.2 获取当前登录用户

- **Endpoint**：`GET /api/auth/me`
- **用途**：前端应用启动时静默探测当前浏览器 Cookie 对应的有效会话，恢复内存用户展示资料。

#### 成功响应（`200 OK`）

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

### 3.3 退出登录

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
   - 前端扫码 SDK 默认通过 `https://passport.feishu.cn/suite/passport/oauth/authorize` 发起授权。
   - 后端对应使用 `POST https://passport.feishu.cn/suite/passport/oauth/token`（换取 `access_token`）与 `GET https://passport.feishu.cn/suite/passport/oauth/userinfo`（拉取用户信息），并将上述上游 URL 与 `app_id`、`app_secret`、允许的 `redirect_uri` 收敛在后端 YAML 配置中（密钥仅存放在被 `.gitignore` 忽略的 `backend/config.local.yaml` 及私有配置仓库 `backend/config.yaml`）。
2. **MySQL 持久化**：
   - 使用 `users` 表存储系统内部用户主档，`user_identities` 表按 `(provider, provider_open_id)` 唯一键绑定第三方身份（详细表结构见 [auth_entities.md](../07_data_model/auth_entities.md)）。
3. **Redis 会话管理**：
   - 使用高熵随机串生成不透明 `session_id`，键名建议为 `wasteland:auth:session:<session_id>`，存储内部 `user_id`、`provider` 与签发时间，按配置 TTL 自动过期；登出时立即 `DEL`。
