# Reading 领域 API 接口规范

本文档定义 Wasteland 阅读域（`reading`）面向前端的 HTTP API 通信契约及外部定时任务调度契约。底层领域模型与存储规范见 [reading_domain_model.md](../07_data_model/reading_domain_model.md)。

---

## 一、 全局协议约定

- **路由命名空间**：`/api/reading/*`（包含阅读榜单 `GET /api/reading/ranks` 与个人阅读进度 `GET /api/reading/progress`；后续书摘等能力将在同一前缀下扩展）。
- **鉴权方式**：
  - `GET /api/reading/ranks` 加入 API 域公开路由白名单（`apiPublicRoutes`），首页未登录访客与已登录用户均可直接读取。
  - `GET /api/reading/progress` 涉及个人阅读数据，默认受全局 `middleware.Session` 保护，需携带有效登录态（`credentials: 'include'`）访问。
- **JSON 响应格式**：
  - 成功响应统一返回 `200 OK` 与 `{ "code": "OK", "data": ... }`；
  - 失败响应返回标准 HTTP 状态码与 `{ "code": "<ERROR_CODE>", "message": "<可读文案>" }`。
- **只读与防穿透**：`GET /api/reading/ranks` 与 `GET /api/reading/progress` 均仅读取服务端 Redis 中的最新快照，**不直接触发微信读书实时抓取**；快照刷新统一由外部定时任务通过独立调度入口 `POST /schedulers/reading/*` 触发。
- **时间格式**：所有时间字段统一返回 RFC3339 UTC 字符串（如 `2026-12-14T06:00:00Z`），由前端转换为相对时间文案。

---

## 二、 阅读榜单 API 接口定义

### 2.1 获取阅读榜单快照

- **Endpoint**：`GET /api/reading/ranks`
- **鉴权**：公开（无需登录态）
- **Query 参数**：无（一次返回全部 3 个子榜快照，前端切换 `飙升` / `热搜` / `新书` 标签零延迟）

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-14T06:00:00Z",
    "categories": [
      { "id": "rising", "label": "飙升" },
      { "id": "hot-search", "label": "热搜" },
      { "id": "new-books", "label": "新书" }
    ],
    "items": [
      {
        "id": "rising:3300157198",
        "bookId": "3300157198",
        "categoryId": "rising",
        "rank": 1,
        "title": "悲惨世界（插图珍藏版）（全5册）",
        "author": "[法]维克多·雨果",
        "cover": "https://cdn.weread.qq.com/weread/cover/89/cpplatform_pfhslkr91myaa1wfku2zrl/t6_cpplatform_pfhslkr91myaa1wfku2zrl1754894575.jpg",
        "genre": "外国文学",
        "ratingLabel": "推荐值 94%",
        "summary": "《悲惨世界》初次发表于1862年，是一部长篇小说...",
        "signal": {
          "type": "rising",
          "label": "5"
        },
        "url": "https://weread.qq.com/web/reader/66b32a40813aba3e7g018a3f"
      }
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 是 | 快照最后更新时间（RFC3339 UTC） |
| `categories` | `Category[]` | 是 | 有序榜单分类定义列表 |
| `categories[].id` | `string` | 是 | 分类标识（`rising` / `hot-search` / `new-books`） |
| `categories[].label` | `string` | 是 | 分类中文名称（`飙升` / `热搜` / `新书`） |
| `items` | `RankItem[]` | 是 | 榜单条目数组，按 `categories` 顺序与 `rank` 升序排列 |
| `items[].id` | `string` | 是 | 榜单条目稳定唯一标识（`<categoryId>:<bookId>`） |
| `items[].bookId` | `string` | 是 | 微信读书书籍唯一标识 |
| `items[].categoryId` | `string` | 是 | 所属分类标识（`rising` / `hot-search` / `new-books`） |
| `items[].rank` | `number` | 是 | 分类内排名，从 `1` 开始 |
| `items[].title` | `string` | 是 | 书名 |
| `items[].author` | `string` | 是 | 作者名 |
| `items[].cover` | `string` | 否 | 书籍封面图片 HTTPS 链接，无则省略 |
| `items[].genre` | `string` | 否 | 规整后的题材分类标签，无则省略 |
| `items[].ratingLabel` | `string` | 否 | 推荐值展示文案（如 `推荐值 94%`），无则省略 |
| `items[].summary` | `string` | 否 | 书籍简介文本，无则省略 |
| `items[].signal` | `object` | 否 | 变化信号对象，无变化信号时省略 |
| `items[].signal.type` | `string` | 是（`signal` 存在时） | 枚举：`rising` / `new` / `hot` |
| `items[].signal.label` | `string` | 是（`signal` 存在时） | 信号标签文案：`rising` 为上升位数字符串（如 `"5"`）；`new` 为 `"新"` / `"新上榜"`；`hot` 为 `"热"` |
| `items[].url` | `string` | 是 | 微信读书直达链接（或搜索页兜底链接） |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `503` | `READING_RANK_UNAVAILABLE` | 服务刚启动尚未完成首次快照预热，或上游均不可用导致暂无快照；前端应展示温和的空态与重试按钮 |
| `500` | `INTERNAL_ERROR` | Redis 读写异常或快照数据损坏 |

---

### 2.2 获取当前用户阅读进度快照

- **Endpoint**：`GET /api/reading/progress`
- **鉴权**：受全局 `middleware.Session` 保护（需登录态）。
- **只读约定**：仅读取当前登录用户的 Redis 个人进度快照（不穿透微信读书上游）；筛选规则为近 **30 天**内有阅读记录、非私密（`secret != 1`）、未读完且已开读（`1 <= progress <= 99`）的电子书，按最近阅读时间倒序最多返回 **5 本**。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-16T10:00:00Z",
    "items": [
      {
        "bookId": "3300243951",
        "title": "置身事内：中国政府与经济发展",
        "author": "兰小欢",
        "progress": 68,
        "lastReadAt": "2026-12-16T08:30:00Z",
        "url": "https://weread.qq.com/web/reader/66b32a40813aba3e7g018a3f"
      }
    ]
  }
}
```

> 当最近 30 天内没有符合条件的在读书籍时，`items` 返回空数组 `[]`（同时保留 `updatedAt` 以区分“已同步但无在读书”与“尚未完成首次同步”）。

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 是 | 该用户进度快照最后同步时间（RFC3339 UTC） |
| `items` | `ProgressItem[]` | 是 | 当前在读书籍列表，按 `lastReadAt` 降序排列，最多 5 本 |
| `items[].bookId` | `string` | 是 | 微信读书书籍唯一标识 |
| `items[].title` | `string` | 是 | 书名 |
| `items[].author` | `string` | 否 | 作者名，缺失时省略或兜底 |
| `items[].progress` | `number` | 是 | 阅读进度百分比整数（`1..99`） |
| `items[].lastReadAt` | `string` | 是 | 最近一次阅读时间（RFC3339 UTC），由前端按用户本地自然日换算相对停滞天数 |
| `items[].url` | `string` | 是 | 微信读书直达链接（或搜索页兜底链接） |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户主档不存在或账号已禁用 |
| `400` | `READING_WEREAD_UNBOUND` | 当前用户尚未绑定微信读书密钥 |
| `400` | `READING_WEREAD_KEY_INVALID` | 当前用户的微信读书密钥在最近定时同步中被官方网关拒绝（已失效），前端应在浮窗内温和提示前往设置页重新绑定（不返回 `401` 以免误清登录态） |
| `503` | `READING_PROGRESS_UNAVAILABLE` | 用户尚未完成首次定时同步或快照已过期，前端应展示温和的同步等待提示 |
| `500` | `INTERNAL_ERROR` | Redis 或用户存储读写异常、快照数据损坏 |

---

## 三、 定时任务触发入口（`schedulers` 驱动层）

本接口位于 `backend/src/schedulers/reading`，专供外部定时任务系统（Cron / K8s CronJob / 调度平台）按周期触发阅读榜单刷新（建议每 4-6 小时或每日 2 次）。

### 3.1 触发阅读榜单快照刷新

- **Endpoint**：`POST /schedulers/reading/ranks/refresh`
- **鉴权**：不走用户 Cookie Session；复用全局 `schedulers.TokenAuth` 中间件。当服务端配置了 `SCHEDULER_HTTP_TOKEN`（或 YAML 中 `scheduler.http_token`）时，调用方必须在请求头携带 `X-Scheduler-Token: <token>`。
- **请求体**：空。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-14T06:00:00Z",
    "itemCount": 24
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 服务端配置了 `scheduler.http_token`，但请求头缺失或不匹配 |
| `409` | `READING_RANK_REFRESH_IN_PROGRESS` | 当前已有阅读榜单刷新任务正在执行，拒绝并发重入 |
| `503` | `READING_RANK_UNAVAILABLE` | 三个子榜全部抓取失败且无可用兜底缓存（服务端保留旧快照不被覆盖） |
| `500` | `INTERNAL_ERROR` | Redis 写入异常或内部错误 |

---

### 3.2 触发个人阅读进度快照刷新

- **Endpoint**：`POST /schedulers/reading/progress/refresh`
- **鉴权**：不走用户 Cookie Session；复用全局 `schedulers.TokenAuth` 中间件（`X-Scheduler-Token`）。
- **Query 参数**：
  - `user_id`（可选，`string`）：缺省时全量刷新所有 `status = 'active'` 且已绑定微信读书密钥的用户；传入时仅定向刷新该指定活跃用户（便于运维与排查）。
- **请求体**：空。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-16T10:00:00Z",
    "totalUsers": 12,
    "succeededUsers": 10,
    "keyInvalidUsers": 1,
    "failedUsers": 1
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 是 | 本次刷新完成时间（RFC3339 UTC） |
| `totalUsers` | `number` | 是 | 本轮纳入同步的目标用户总数 |
| `succeededUsers` | `number` | 是 | 成功拉取并写入最新进度快照的用户数 |
| `keyInvalidUsers` | `number` | 是 | 密钥被微信读书网关拒绝并标记为 `key_invalid` 的用户数 |
| `failedUsers` | `number` | 是 | 因上游超时/网络抖动或存储异常导致本轮失败（已保留旧快照）的用户数 |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 服务端配置了 `scheduler.http_token`，但请求头缺失或不匹配 |
| `400` | `INVALID_PARAMS` | 传入的 `user_id` 参数格式非法（含空白、控制字符或超长） |
| `400` | `READING_WEREAD_UNBOUND` | 仅定向刷新模式：指定用户未绑定微信读书密钥或服务端无法解密该密钥 |
| `404` | `USER_NOT_FOUND` | 仅定向刷新模式：指定用户不存在或账号已禁用 |
| `409` | `READING_PROGRESS_REFRESH_IN_PROGRESS` | 当前已有全量或同用户的阅读进度刷新任务正在执行，拒绝并发重入 |
| `500` | `INTERNAL_ERROR` | 查询用户列表异常或服务端内部错误 |
