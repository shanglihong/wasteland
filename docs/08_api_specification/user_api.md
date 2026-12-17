# User 领域 API 接口规范

本文档定义 Wasteland 用户域（`user`）面向前端的 HTTP API 通信契约。底层数据模型见 [user_domain_model.md](../07_data_model/user_domain_model.md)，认证与会话机制见 [auth_feishu_api.md](./auth_feishu_api.md)。

---

## 一、 全局协议约定

- **路由前缀**：用户域接口统一挂载在 `/api/users/*` 下。
- **鉴权方式**：所有 `/api/users/*` 接口默认受全局 `middleware.Session` 保护（不加入公开路由白名单），前端请求必须携带 `credentials: 'include'`。
- **JSON 响应格式**：
  - 成功响应统一返回 `200 OK` 与 `{ "code": "OK", "data": ... }`；
  - 失败响应返回标准 HTTP 状态码与 `{ "code": "<ERROR_CODE>", "message": "<可读文案>" }`。
- **隐私与安全边界**：严禁向前端透传内部物理自增主键 `users.id`、内部状态码、任何第三方身份标识（`open_id`、`union_id`、`tenant_key`）或微信读书密钥的明文与密文。

---

## 二、 核心 API 接口定义

### 2.1 获取当前登录用户资料

- **Endpoint**：`GET /api/users/me`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：前端应用启动（含飞书扫码回调 `302` 回到首页 `/`）时静默探测当前登录态，拉取 MySQL `users` 主档中的最新展示资料（`provider` 取自当前会话上下文）、微信读书密钥绑定摘要及用户个人偏好配置（快捷入口与搜索引擎）。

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
      "email": "zhangsan@example.com",
      "weread": {
        "bound": true,
        "keyMask": "wrk-••••••••a1b2",
        "updatedAt": "2026-12-15T06:30:00Z"
      },
      "preferences": {
        "quickLinks": [
          {
            "id": "bilibili",
            "name": "Bilibili",
            "url": "https://www.bilibili.com"
          }
        ],
        "searchEngines": [
          {
            "id": "google",
            "name": "Google",
            "searchUrlTemplate": "https://www.google.com/search?q={query}",
            "placeholder": "在 Google 上搜索..."
          }
        ]
      }
    }
  }
}
```

> 未绑定微信读书时，`user.weread` 返回 `{ "bound": false }`（省略 `keyMask` 与 `updatedAt`）。
> 未自定义快捷入口或搜索引擎时，`user.preferences` 中对应字段省略（前端回退至系统默认预设）；若用户主动清空所有快捷入口，则 `user.preferences.quickLinks` 返回 `[]`；两者均未自定义时 `user.preferences` 可返回 `{}` 或省略。

| 字段 | 类型 | 必填 | 来源与说明 |
| :--- | :--- | :--- | :--- |
| `user.id` | `string` | 是 | 系统业务用户唯一标识（`users.user_id` 雪花字符串） |
| `user.name` | `string` | 是 | 用户展示昵称（`users.display_name`） |
| `user.provider` | `string` | 是 | 当前会话的登录渠道枚举（`feishu` / `wechat`，来自当前会话上下文） |
| `user.avatarUrl` | `string` | 否 | 头像地址（`users.avatar_url`，为空时省略） |
| `user.email` | `string` | 否 | 联系邮箱（`users.email`，为空时省略） |
| `user.weread` | `object` | 是 | 当前用户的微信读书绑定状态摘要 |
| `user.weread.bound` | `boolean` | 是 | 是否已绑定微信读书密钥 |
| `user.weread.keyMask` | `string` | 否 | 脱敏展示摘要（如 `wrk-••••••••a1b2`），未绑定时省略 |
| `user.weread.updatedAt` | `string` | 否 | 密钥最近更新时间（RFC3339 UTC），未绑定时省略 |
| `user.preferences` | `object` | 否 | 当前用户的个人偏好配置对象 |
| `user.preferences.quickLinks` | `QuickLink[]` | 否 | 自定义快捷入口有序数组；省略表示未自定义（使用系统默认），`[]` 表示主动清空 |
| `user.preferences.searchEngines` | `SearchEngine[]` | 否 | 自定义搜索引擎有序数组；省略表示未自定义（使用系统默认），第 1 项为默认首选引擎 |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未携带有效会话、会话已失效、对应 `users` 主档不存在或账号状态为 `disabled`；前端收到 `401` 时静默维持未登录态（`User \| null` 为 `null`），不弹出错误提示 |
| `500` | `INTERNAL_ERROR` | 服务端数据库异常或持久化记录损坏 |

---

### 2.2 绑定或更换微信读书密钥

- **Endpoint**：`PUT /api/users/me/weread`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：校验当前登录用户提交的微信读书 Skill 密钥（`wrk-` 开头）格式，调用微信读书官方 Agent Gateway（`POST https://i.weread.qq.com/api/agent/gateway`，探针 `/user/notebooks`）实时验证密钥连通性与有效性，通过后使用服务端 AES-256-GCM 加密并幂等写入/更新 `user_credentials` 表（`provider = 'weread'`），仅返回脱敏状态摘要。

#### 请求体（`application/json`）

```json
{
  "apiKey": "wrk-xxxxxxxxxxxx"
}
```

| 字段 | 类型 | 必填 | 校验规则 |
| :--- | :--- | :--- | :--- |
| `apiKey` | `string` | 是 | 去首尾空白后非空、不含空白或控制字符、必须以 `wrk-` 开头、长度 `8..256`；本地格式通过后需通过微信读书官方网关鉴权探测 |

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "weread": {
      "bound": true,
      "keyMask": "wrk-••••••••a1b2",
      "updatedAt": "2026-12-15T06:30:00Z"
    }
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `400` | `USER_INVALID_PARAMS` | 请求体 JSON 无效，或 `apiKey` 为空、含非法字符、不以 `wrk-` 开头或长度超限（不发起上游探测） |
| `400` | `USER_WEREAD_KEY_INVALID` | 微信读书官方网关拒绝该密钥（HTTP `401`/`403` 或鉴权类 `errcode` `-2010`/`-2012`/`-2013`），拒绝落库（不返回 `401`，避免误触发前端登录态失效清理） |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `502` | `USER_WEREAD_UNAVAILABLE` | 微信读书官方网关超时、网络不可达、非预期重定向、HTTP `429`/`5xx` 或返回异常响应，暂无法完成密钥连通性验证 |
| `503` | `USER_CREDENTIAL_UNCONFIGURED` | 服务端未配置密钥加密主密钥（`user.secret_key` / `USER_SECRET_KEY`） |
| `500` | `INTERNAL_ERROR` | 加密或数据库写入异常 |

---

### 2.3 解除微信读书密钥绑定

- **Endpoint**：`DELETE /api/users/me/weread`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：幂等删除当前登录用户在 `user_credentials` 中 `provider = 'weread'` 的绑定记录（未绑定状态下调用同样返回成功）。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "weread": {
      "bound": false
    }
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `500` | `INTERNAL_ERROR` | 数据库删除异常 |

---

### 2.4 保存当前用户快捷入口配置

- **Endpoint**：`PUT /api/users/me/quick-links`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：全量校验并保存当前登录用户的快捷入口有序列表（覆盖排序与增删改结果）；支持传入空数组 `[]` 以隐藏首页快捷入口。

#### 请求体（`application/json`）

```json
{
  "items": [
    {
      "id": "bilibili",
      "name": "Bilibili",
      "url": "https://www.bilibili.com"
    },
    {
      "id": "ql-a1b2c3",
      "name": "GitHub",
      "url": "https://github.com"
    }
  ]
}
```

| 字段 | 类型 | 必填 | 校验规则 |
| :--- | :--- | :--- | :--- |
| `items` | `QuickLink[]` | 是 | 必须为数组，元素个数 `0..24` |
| `items[].id` | `string` | 是 | 去空白后 `1..64` 位，仅允许 ASCII 字母、数字、`-`、`_`，数组内唯一 |
| `items[].name` | `string` | 是 | 去空白后 `1..32` 字符，不含控制字符 |
| `items[].url` | `string` | 是 | 去空白后长度 `<= 512`，必须为合法 `http://` 或 `https://` URL 且包含有效 Host |

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "quickLinks": [
      {
        "id": "bilibili",
        "name": "Bilibili",
        "url": "https://www.bilibili.com"
      },
      {
        "id": "ql-a1b2c3",
        "name": "GitHub",
        "url": "https://github.com"
      }
    ]
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `400` | `USER_INVALID_PARAMS` | 请求体格式无效、数量超限、ID 重复或名称/链接不满足校验规则 |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `500` | `INTERNAL_ERROR` | 数据库写入异常 |

---

### 2.5 恢复快捷入口为系统默认

- **Endpoint**：`DELETE /api/users/me/quick-links`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：幂等清除当前登录用户的自定义快捷入口配置（将 `quick_links_json` 置 `NULL`），前端恢复展示系统默认预设。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "quickLinks": null
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `500` | `INTERNAL_ERROR` | 数据库写入或删除异常 |

---

### 2.6 保存当前用户搜索引擎配置

- **Endpoint**：`PUT /api/users/me/search-engines`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：全量校验并保存当前登录用户的搜索引擎有序列表（覆盖排序与增删改结果），列表第 1 项作为默认首选搜索引擎。

#### 请求体（`application/json`）

```json
{
  "items": [
    {
      "id": "google",
      "name": "Google",
      "searchUrlTemplate": "https://www.google.com/search?q={query}",
      "placeholder": "在 Google 上搜索..."
    },
    {
      "id": "se-x9y8z7",
      "name": "MDN",
      "searchUrlTemplate": "https://developer.mozilla.org/zh-CN/search?q={query}",
      "placeholder": "搜索 MDN Web 文档..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 校验规则 |
| :--- | :--- | :--- | :--- |
| `items` | `SearchEngine[]` | 是 | 必须为数组，元素个数 `1..20`（至少保留 1 项） |
| `items[].id` | `string` | 是 | 去空白后 `1..64` 位，仅允许 ASCII 字母、数字、`-`、`_`，数组内唯一 |
| `items[].name` | `string` | 是 | 去空白后 `1..32` 字符，不含控制字符 |
| `items[].searchUrlTemplate` | `string` | 是 | 去空白后长度 `<= 512`，必须包含 `{query}` 占位符，替换 `{query}` 后必须为合法 `http://` 或 `https://` URL 且包含有效 Host |
| `items[].placeholder` | `string` | 否 | 去空白后 `0..80` 字符，不含控制字符；省略或为空时客户端回退为 `使用 {name} 搜索...` |

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "searchEngines": [
      {
        "id": "google",
        "name": "Google",
        "searchUrlTemplate": "https://www.google.com/search?q={query}",
        "placeholder": "在 Google 上搜索..."
      },
      {
        "id": "se-x9y8z7",
        "name": "MDN",
        "searchUrlTemplate": "https://developer.mozilla.org/zh-CN/search?q={query}",
        "placeholder": "搜索 MDN Web 文档..."
      }
    ]
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `400` | `USER_INVALID_PARAMS` | 请求体格式无效、列表为空或超限、ID 重复或搜索模板不含 `{query}` / 非法协议 |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `500` | `INTERNAL_ERROR` | 数据库写入异常 |

---

### 2.7 恢复搜索引擎为系统默认

- **Endpoint**：`DELETE /api/users/me/search-engines`
- **鉴权**：受全局 `middleware.Session` 保护。
- **用途**：幂等清除当前登录用户的自定义搜索引擎配置（将 `search_engines_json` 置 `NULL`），前端恢复展示系统默认预设。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "searchEngines": null
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户不存在或账号已禁用 |
| `500` | `INTERNAL_ERROR` | 数据库写入或删除异常 |
