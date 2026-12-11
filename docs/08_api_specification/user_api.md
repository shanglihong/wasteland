# User 领域 API 接口规范

本文档定义 Wasteland 用户域（`user`）面向前端的 HTTP API 通信契约。底层数据模型见 [user_domain_model.md](../07_data_model/user_domain_model.md)，认证与会话机制见 [auth_feishu_api.md](./auth_feishu_api.md)。

---

## 一、 全局协议约定

- **路由前缀**：用户域接口统一挂载在 `/api/users/*` 下。
- **鉴权方式**：所有 `/api/users/*` 接口默认受全局 `middleware.Session` 保护（不加入公开路由白名单），前端请求必须携带 `credentials: 'include'`。
- **JSON 响应格式**：
  - 成功响应统一返回 `200 OK` 与 `{ "code": "OK", "data": ... }`；
  - 失败响应返回标准 HTTP 状态码与 `{ "code": "<ERROR_CODE>", "message": "<可读文案>" }`。
- **隐私与安全边界**：严禁向前端透传内部物理自增主键 `users.id`、内部状态码或任何第三方身份标识（`open_id`、`union_id`、`tenant_key`）。

---

## 二、 核心 API 接口定义

### 2.1 获取当前登录用户资料

- **Endpoint**：`GET /api/users/me`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：前端应用启动（含飞书扫码回调 `302` 回到首页 `/`）时静默探测当前登录态并拉取 MySQL `users` 主档中的最新展示资料（`provider` 取自当前会话上下文）。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "user": {
      "id": "1234567890123456789",
      "name": "张三",
      "provider": "feishu",
      "avatarUrl": "https://s1-imfile.feishucdn.com/...",
      "email": "zhangsan@example.com"
    }
  }
}
```

| 字段 | 类型 | 必填 | 来源与说明 |
| :--- | :--- | :--- | :--- |
| `user.id` | `string` | 是 | 系统业务用户唯一标识（`users.user_id` 雪花字符串） |
| `user.name` | `string` | 是 | 用户展示昵称（`users.display_name`） |
| `user.provider` | `string` | 是 | 当前会话的登录渠道枚举（`feishu` / `wechat`，来自当前会话上下文） |
| `user.avatarUrl` | `string` | 否 | 头像地址（`users.avatar_url`，为空时省略） |
| `user.email` | `string` | 否 | 联系邮箱（`users.email`，为空时省略） |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未携带有效会话、会话已失效、对应 `users` 主档不存在或账号状态为 `disabled`；前端收到 `401` 时静默维持未登录态（`User \| null` 为 `null`），不弹出错误提示 |
| `500` | `INTERNAL_ERROR` | 服务端数据库异常或持久化记录损坏 |
