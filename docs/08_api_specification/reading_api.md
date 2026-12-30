# Reading 领域 API 接口规范

本文档定义 Wasteland 阅读域（`reading`）面向前端的 HTTP API 通信契约及外部定时任务调度契约。底层领域模型与存储规范见 [reading_domain_model.md](../07_data_model/reading_domain_model.md)。

---

## 一、 全局协议约定

- **路由命名空间**：`/api/reading/*`，包含：
  - 阅读榜单：`GET /api/reading/ranks`
  - 个人阅读进度：`GET /api/reading/progress`
  - 微信读书选书搜索：`GET /api/reading/weread/books`
  - 书架书籍与标签管理：`/api/reading/shelf/books*`、`/api/reading/shelf/tags*`
- **两层鉴权与绑定中间件**：
  - `GET /api/reading/ranks` 加入 API 域公开路由白名单（`apiPublicRoutes`），首页未登录访客与已登录用户均可直接读取，**不挂载微信读书绑定校验中间件**。
  - 其余全部个人阅读与书架接口（`GET /api/reading/progress`、`GET /api/reading/weread/books`、`/api/reading/shelf/*`）依次受全局 `middleware.Session`（需有效登录态，`credentials: 'include'`）与 `middleware.RequireWeReadBinding`（校验用户为活跃态且已绑定微信读书密钥）保护；未绑定微信读书时统一拦截返回 `400 READING_WEREAD_UNBOUND`。
- **JSON 响应格式**：
  - 成功响应统一返回 `200 OK` 与 `{ "code": "OK", "data": ... }`；
  - 失败响应返回标准 HTTP 状态码与 `{ "code": "<ERROR_CODE>", "message": "<可读文案>" }`。
- **缓存与上游穿透约定**：
  - `GET /api/reading/ranks` 仅读取服务端 Redis 最新快照，不穿透上游；
  - `GET /api/reading/progress` 仅读取 MySQL `reading_books` 中在读书籍，不查 Redis、不穿透上游；
  - `GET /api/reading/weread/books` 优先读取按用户隔离的 Redis 短缓存（默认 5 分钟），仅在缓存未命中或显式传 `refresh=true` 时穿透微信读书 `/shelf/sync`（同用户防并发穿透）；
  - `POST /api/reading/shelf/books` 入架时按需针对该单本书调一次 `/book/getprogress` 获取初始精确进度（失败静默降级，不阻塞入架）。
- **时间格式**：所有时间字段统一返回 RFC3339 UTC 字符串（如 `2026-12-14T06:00:00Z`）；`lastReadAt` 若为数据库默认 Unix 零点（`1970-01-01T00:00:00Z`，代表尚未翻开阅读），在 JSON 响应中省略。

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

## 三、 个人阅读进度 API 接口定义

### 3.1 获取当前用户阅读进度（基于个人书架）

- **Endpoint**：`GET /api/reading/progress`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **查询约定**：不穿透微信读书上游；读取当前用户在 `reading_books` 表中 `shelf_status = 'reading'` 的书籍，按 `last_read_at DESC, created_at DESC` 排序，最多返回 **5 本**。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-16T10:00:00Z",
    "items": [
      {
        "bookId": "190234819203481600",
        "sourceBookId": "3300243951",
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

> 当书架中尚无 `shelf_status = 'reading'` 的书籍时，`items` 返回空数组 `[]`。

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 否 | 返回在读书籍中最新的更新时间（RFC3339 UTC）；书架无在读书籍时省略 |
| `items` | `ProgressItem[]` | 是 | 书架中处于在读状态的书籍，按 `lastReadAt` 降序、`createdAt` 降序，最多 5 本 |
| `items[].bookId` | `string` | 是 | Wasteland 书架书籍业务唯一标识 |
| `items[].sourceBookId` | `string` | 是 | 微信读书书籍唯一标识 |
| `items[].title` | `string` | 是 | 书名 |
| `items[].author` | `string` | 否 | 作者名，缺失时省略或兜底 |
| `items[].progress` | `number` | 是 | 阅读进度百分比整数（`0..100`） |
| `items[].lastReadAt` | `string` | 否 | 最近一次阅读时间（RFC3339 UTC）；若尚未翻开阅读（Unix 零点）则省略 |
| `items[].url` | `string` | 是 | 微信读书直达链接（或搜索页兜底链接） |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效、用户主档不存在或账号已禁用 |
| `400` | `READING_WEREAD_UNBOUND` | 当前用户尚未绑定微信读书密钥（由 `/api/reading` 前缀级 `RequireWeReadBinding` 中间件统一拦截） |
| `500` | `INTERNAL_ERROR` | MySQL 读写异常 |

---

## 四、 微信读书选书搜索 API 接口定义

### 4.1 搜索个人微信读书书架书籍

- **Endpoint**：`GET /api/reading/weread/books`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **Query 参数**：
  - `keyword`（可选，`string`）：关键词过滤，在服务端内存中按 `title` / `author` / `genre` 做大小写不敏感子串匹配；缺省返回全量列表。
  - `refresh`（可选，`boolean`，默认 `false`）：为 `true` 时跳过 Redis 短缓存，强制向微信读书 `/shelf/sync` 拉取最新书架列表并刷新缓存（同用户防并发穿透）。
- **数据规则**：仅返回个人书架中的电子书，过滤 `secret == 1` 私密书籍与 `albums` 有声书；不穿透 `/book/getprogress`，`finishReading == true` 时 `progress` 返回 `100`，其余返回 `0`；按 `lastReadAt` 降序（同时间按 `sourceBookId` 升序）排列。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "items": [
      {
        "sourceBookId": "3300243951",
        "title": "置身事内：中国政府与经济发展",
        "author": "兰小欢",
        "cover": "https://cdn.weread.qq.com/weread/cover/...",
        "genre": "经济学",
        "progress": 0,
        "finishReading": false,
        "lastReadAt": "2026-12-16T08:30:00Z",
        "url": "https://weread.qq.com/web/reader/66b32a40813aba3e7g018a3f",
        "inShelf": true
      }
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `items` | `WeReadBookItem[]` | 是 | 匹配的微信读书个人书架电子书列表 |
| `items[].sourceBookId` | `string` | 是 | 微信读书书籍唯一标识 |
| `items[].title` | `string` | 是 | 书名 |
| `items[].author` | `string` | 是 | 作者名（缺失时兜底 `"佚名"`） |
| `items[].cover` | `string` | 否 | 封面图片链接，无则省略 |
| `items[].genre` | `string` | 否 | 规整后的末级题材短标签，无则省略 |
| `items[].progress` | `number` | 是 | 粗粒度进度：已读完为 `100`，其余为 `0` |
| `items[].finishReading` | `boolean` | 是 | 微信读书是否标记为已读完 |
| `items[].lastReadAt` | `string` | 否 | 微信读书书架记录的最近阅读时间（RFC3339 UTC），无则省略 |
| `items[].url` | `string` | 是 | 微信读书直达链接（或搜索页兜底链接） |
| `items[].inShelf` | `boolean` | 是 | 该书是否已加入当前用户的 Wasteland 书架（前端置灰防重复添加） |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 未登录、会话失效或账号已禁用 |
| `400` | `INVALID_PARAMS` | `refresh` 参数格式非法或 `keyword` 超长 |
| `400` | `READING_WEREAD_UNBOUND` | 未绑定微信读书密钥 |
| `400` | `READING_WEREAD_KEY_INVALID` | 微信读书官方网关拒绝用户密钥，引导前往设置页重新绑定 |
| `503` | `READING_WEREAD_UNAVAILABLE` | 微信读书网关超时或临时不可用，前端展示重试提示 |
| `500` | `INTERNAL_ERROR` | 内部存储或服务异常 |

---

## 五、 书架书籍管理 API 接口定义

### 5.1 查询书架书籍列表

- **Endpoint**：`GET /api/reading/shelf/books`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **Query 参数**：
  - `status`（可选，`string`，默认 `all`）：书架状态筛选，枚举 `all` / `reading` / `finished`（对应 `shelf_status`）。
  - `tagIds`（可选，`string`）：逗号分隔的标签 ID 列表（如 `t1,t2`），多选时按**交集**过滤（仅返回同时关联了全部指定标签的书籍）。
  - `keyword`（可选，`string`）：按书名或作者做大小写不敏感子串匹配。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "counts": {
      "all": 5,
      "reading": 3,
      "finished": 2
    },
    "items": [
      {
        "bookId": "190234819203481600",
        "source": "weread",
        "sourceBookId": "3300243951",
        "title": "置身事内：中国政府与经济发展",
        "author": "兰小欢",
        "cover": "https://cdn.weread.qq.com/weread/cover/...",
        "genre": "经济学",
        "url": "https://weread.qq.com/web/reader/66b32a40813aba3e7g018a3f",
        "readingGoal": "理解地方政府投融资与财政激励机制",
        "sourceStatus": "reading",
        "shelfStatus": "reading",
        "progress": 68,
        "lastReadAt": "2026-12-16T08:30:00Z",
        "tags": [
          { "tagId": "190234819203481601", "name": "经济学" }
        ],
        "fragmentCount": 0,
        "createdAt": "2026-12-10T09:00:00Z",
        "updatedAt": "2026-12-16T10:00:00Z"
      }
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `counts` | `object` | 是 | 当前用户书架全局状态计数（不受 `status`/`tagIds`/`keyword` 过滤影响）：`all`、`reading`、`finished` |
| `items` | `ShelfBook[]` | 是 | 满足筛选条件的书架书籍列表（按 `lastReadAt` 降序、`createdAt` 降序） |
| `items[].bookId` | `string` | 是 | 书架书籍业务唯一 ID |
| `items[].source` | `string` | 是 | 书籍来源（`weread`） |
| `items[].sourceBookId` | `string` | 是 | 微信读书书籍唯一 ID |
| `items[].title` | `string` | 是 | 书名 |
| `items[].author` | `string` | 是 | 作者 |
| `items[].cover` | `string` | 否 | 封面链接，无则省略 |
| `items[].genre` | `string` | 否 | 题材短标签，无则省略 |
| `items[].url` | `string` | 是 | 微信读书直达链接 |
| `items[].readingGoal` | `string` | 是 | 阅读目标/动机 |
| `items[].sourceStatus` | `string` | 是 | 外部来源侧状态（`reading` / `finished`） |
| `items[].shelfStatus` | `string` | 是 | 书架伴读状态（`reading` / `finished`） |
| `items[].progress` | `number` | 是 | 阅读进度百分比（`0..100`） |
| `items[].lastReadAt` | `string` | 否 | 最近阅读时间（RFC3339 UTC）；未翻开（Unix 零点）时省略 |
| `items[].tags` | `ShelfTagRef[]` | 是 | 关联的自定义标签列表（`tagId`、`name`） |
| `items[].fragmentCount` | `number` | 是 | 关联碎片笔记总数（本期单书碎片未落地前固定为 `0`） |
| `items[].createdAt` | `string` | 是 | 入架时间（RFC3339 UTC） |
| `items[].updatedAt` | `string` | 是 | 最近更新时间（RFC3339 UTC） |

---

### 5.2 添加书籍到书架（从微信读书导入）

- **Endpoint**：`POST /api/reading/shelf/books`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "sourceBookId": "3300243951",
  "readingGoal": "理解地方政府投融资与财政激励机制"
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `sourceBookId` | `string` | 是 | 微信读书原始书籍 ID（后端从微信读书书架缓存/网关校验并获取元信息快照） |
| `readingGoal` | `string` | 是 | 阅读目标/动机，去首尾空白后长度 `1..500` 字符 |

- **成功响应（`200 OK`）**：返回 `{ "code": "OK", "data": <ShelfBook> }`（`shelfStatus` 固定初始化为 `"reading"`，初始 `progress` / `lastReadAt` / `sourceStatus` 通过单次 `/book/getprogress` 探测并支持静默降级）。
- **失败响应**：
  - `400 INVALID_PARAMS`：`sourceBookId` 为空或 `readingGoal` 为空/超长
  - `400 READING_WEREAD_UNBOUND` / `400 READING_WEREAD_KEY_INVALID` / `400 READING_BOOKS_LIMIT_EXCEEDED`（同时在读书籍数量已达上限，默认 `3`）
  - `404 READING_WEREAD_BOOK_NOT_FOUND`：用户微信读书书架中未找到该 `sourceBookId`（或为私密书）
  - `409 READING_BOOK_ALREADY_IN_SHELF`：该书籍已在当前用户书架中
  - `503 READING_WEREAD_UNAVAILABLE`：缓存未命中且拉取 `/shelf/sync` 失败

---

### 5.3 切换书籍书架状态

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/status`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "status": "finished"
}
```

- **业务规则**：
  - `status` 枚举：`reading` / `finished`；
  - 支持用户在 Wasteland 独立将书架状态切换为 `finished` 或恢复 `reading`，不受微信读书侧状态硬拦截；标记 `finished` 后定时任务不再同步该书进度。
- **成功响应（`200 OK`）**：返回 `{ "code": "OK", "data": <ShelfBook> }`。
- **失败响应**：`400 INVALID_PARAMS`、`400 READING_BOOKS_LIMIT_EXCEEDED`（从 `finished` 切回 `reading` 时已达同时在读上限）、`404 READING_BOOK_NOT_FOUND`。

---

### 5.4 更新书籍关联标签（全量覆盖）

- **Endpoint**：`PUT /api/reading/shelf/books/:bookId/tags`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "tagIds": ["190234819203481601", "190234819203481602"]
}
```

- **业务规则**：自动去重；校验所有 `tagIds` 均存在且归属当前用户，随后在事务内全量替换该书的标签关联（传空数组 `[]` 表示清空标签）。
- **成功响应（`200 OK`）**：返回 `{ "code": "OK", "data": <ShelfBook> }`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_TAG_NOT_FOUND`。

---

### 5.5 从书架移除书籍（硬删除）

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：在事务内硬删除 `reading_book_tags`、`reading_book_concepts` 关联记录与 `reading_books` 记录，不影响外部笔记文档。
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "bookId": "190234819203481600" } }`。
- **失败响应**：`404 READING_BOOK_NOT_FOUND`。

---

### 5.6 获取单本书籍主页详情

- **Endpoint**：`GET /api/reading/shelf/books/:bookId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：按 `bookId` 查询当前用户书架中的单本书籍完整信息，同时返回该书的全部核心概念列表（按 `createdAt` 升序排列）。
- **成功响应（`200 OK`）**：返回 `ShelfBook` 全部字段，并附带 `concepts` 数组：

```json
{
  "code": "OK",
  "data": {
    "bookId": "190234819203481600",
    "source": "weread",
    "sourceBookId": "3300243951",
    "title": "置身事内：中国政府与经济发展",
    "author": "兰小欢",
    "cover": "https://cdn.weread.qq.com/weread/cover/...",
    "genre": "经济学",
    "url": "https://weread.qq.com/web/reader/66b32a40813aba3e7g018a3f",
    "readingGoal": "理解地方政府投融资与财政激励机制",
    "sourceStatus": "reading",
    "shelfStatus": "reading",
    "progress": 68,
    "lastReadAt": "2026-12-16T08:30:00Z",
    "tags": [
      { "tagId": "190234819203481601", "name": "经济学" }
    ],
    "fragmentCount": 0,
    "concepts": [
      {
        "conceptId": "190234819203481701",
        "name": "分税制",
        "description": "1994年财税体制改革，重塑中央与地方财权分配格局。",
        "createdAt": "2026-12-11T09:00:00Z",
        "updatedAt": "2026-12-11T09:00:00Z"
      }
    ],
    "createdAt": "2026-12-10T09:00:00Z",
    "updatedAt": "2026-12-16T10:00:00Z"
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`。

---

### 5.7 更新书籍阅读目标

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/goal`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "readingGoal": "理解地方政府投融资与财政激励机制"
}
```

- **业务规则**：`readingGoal` 去首尾空白后长度 `1..500` 字符（不允许清空）。
- **成功响应（`200 OK`）**：返回更新后的 `<ShelfBook>`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`。

---

### 5.8 新增书籍核心概念

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/concepts`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "name": "分税制",
  "description": "1994年财税体制改革，重塑中央与地方财权分配格局。"
}
```

- **业务规则**：
  - `name`：必填，去首尾空白后 `1..30` 字符，同本书下名称忽略大小写唯一；
  - `description`：选填，去首尾空白后 `0..300` 字符；
  - 单本书核心概念上限 `50` 个。
- **成功响应（`200 OK`）**：返回新建的核心概念对象（`conceptId`、`name`、`description`、`createdAt`、`updatedAt`）。
- **失败响应**：
  - `400 INVALID_PARAMS`：名称为空/超长或说明超长
  - `400 READING_CONCEPTS_LIMIT_EXCEEDED`：该书核心概念数量已达上限（50）
  - `404 READING_BOOK_NOT_FOUND`：书籍不存在或不属于当前用户
  - `409 READING_CONCEPT_ALREADY_EXISTS`：本书已存在同名核心概念

---

### 5.9 编辑书籍核心概念

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/concepts/:conceptId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "name": "土地财政", "description": "..." }`（规则同新增）
- **成功响应（`200 OK`）**：返回更新后的核心概念对象。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_CONCEPT_NOT_FOUND`、`409 READING_CONCEPT_ALREADY_EXISTS`。

---

### 5.10 删除书籍核心概念

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/concepts/:conceptId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "conceptId": "190234819203481701" } }`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_CONCEPT_NOT_FOUND`。

---

### 5.11 获取阅读连接器配置

- **Endpoint**：`GET /api/reading/connectors`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **存储映射**：读取 `user_configs` 表中 `config_key = 'reading.connector.weread_import'` 的用户配置；尚无记录时返回默认关闭状态（`enabled: false`）。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "wereadImport": {
      "enabled": true,
      "updatedAt": "2026-12-29T14:20:00Z"
    }
  }
}
```

- **失败响应**：`401 AUTH_UNAUTHORIZED`、`400 READING_WEREAD_UNBOUND`。

---

### 5.12 更新微信读书笔记导入开关

- **Endpoint**：`PUT /api/reading/connectors/weread-import`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "enabled": true
}
```

- **存储映射**：幂等写入 `user_configs` 表（`config_key = 'reading.connector.weread_import'`），供后续定时任务按 `(config_key, enabled)` 索引扫描。
- **成功响应（`200 OK`）**：返回最新连接器配置对象（格式同 `GET /api/reading/connectors`）。
- **失败响应**：`400 INVALID_PARAMS`、`400 READING_WEREAD_UNBOUND`、`401 AUTH_UNAUTHORIZED`。

---

### 5.13 获取书籍全局思维导图

- **Endpoint**：`GET /api/reading/shelf/books/:bookId/mindmap`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：查询指定书籍的全局思维导图；若该书尚未保存过导图，返回 `version: 0`、`nodeCount: 0`、`data: null`（前端按书名初始化默认画布）。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "bookId": "190234819203481600",
    "version": 3,
    "nodeCount": 12,
    "data": {
      "nodeData": { "id": "root", "topic": "置身事内", "children": [] },
      "direction": 1
    },
    "updatedAt": "2026-12-29T14:50:00Z"
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`。

---

### 5.14 保存书籍全局思维导图

- **Endpoint**：`PUT /api/reading/shelf/books/:bookId/mindmap`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "version": 3,
  "force": false,
  "data": {
    "nodeData": { "id": "root", "topic": "置身事内", "children": [] },
    "direction": 1
  }
}
```

- **业务规则**：
  - `data` 必须包含合法 `nodeData` 根节点（非空 `id` 与 `topic`），后端按白名单（`nodeData`、`direction`、`arrows`、`summaries`）清洗并校验体积 `<= 512KB`、节点数 `1..1000`；
  - `force == false` 时按 `version` 执行乐观锁校验（首次创建 `version == 0`），版本号不一致返回 `409 READING_MINDMAP_VERSION_CONFLICT`；
  - `force == true` 时跳过版本比对直接覆盖并递增版本号。
- **成功响应（`200 OK`）**：返回最新导图对象（含递增后的 `version`、`nodeCount`、`data`、`updatedAt`）。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`409 READING_MINDMAP_VERSION_CONFLICT`。

---

### 5.15 手动同步单书外部笔记（已定稿待开发，一期支持微信读书）

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/notes/sync`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体（可选）**：`{ "source": "weread" }`（缺省按书籍自身 `source` 路由到对应导入适配器，一期为 `weread`）。
- **业务规则**：
  - 不受连接器定时导入开关与书籍完成状态（`shelf_status`）限制，只要书籍归属当前用户且已绑定对应外部源凭据即可随时触发；
  - 按 `bookId + source` 加单书防重入锁（与定时同步任务共用同一把锁），并发重入返回 `409 READING_NOTES_SYNC_IN_PROGRESS`；
  - 通过通用导入适配器拉取外部划线与个人想法并执行增量同步（同段合并、按原书章节自动落位目录、增量去重防已删复活、绝不覆盖本地编辑）。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "bookId": "190234819203481600",
    "source": "weread",
    "createdCount": 4,
    "skippedCount": 18,
    "folderCreatedCount": 1,
    "syncedAt": "2026-12-29T15:30:00Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `bookId` | `string` | 是 | 书架书籍业务 ID |
| `source` | `string` | 是 | 本次同步执行的外部导入源标识（如 `weread`） |
| `createdCount` | `number` | 是 | 本次新入库的碎片笔记条数 |
| `skippedCount` | `number` | 是 | 因已存在或已软删而跳过的条数 |
| `folderCreatedCount` | `number` | 是 | 本次自动新建的碎片目录数量 |
| `syncedAt` | `string` | 是 | 本次同步完成时间（RFC3339 UTC） |

- **失败响应**：`400 INVALID_PARAMS`、`400 READING_WEREAD_UNBOUND`、`400 READING_WEREAD_KEY_INVALID`（对应外部源凭据失效）、`404 READING_BOOK_NOT_FOUND`、`409 READING_NOTES_SYNC_IN_PROGRESS`、`503 READING_WEREAD_UNAVAILABLE`（上游拉取失败）。

---

### 5.15a 查询单书碎片目录列表

- **Endpoint**：`GET /api/reading/shelf/books/:bookId/folders`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：按 `sort_order ASC, id ASC` 返回指定书籍的全部碎片目录，同时聚合每个目录下未软删（`deleted_at IS NULL`）的碎片笔记条数 `noteCount`。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "items": [
      {
        "folderId": "190234819203481801",
        "name": "第一章 地方政府的权力与事务",
        "sortOrder": 1,
        "noteCount": 6,
        "createdAt": "2026-12-29T15:30:00Z",
        "updatedAt": "2026-12-29T15:30:00Z"
      }
    ]
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`。

---

### 5.15b 新建碎片目录

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/folders`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "name": "读后复盘" }`（去首尾空白 `1..40` 字符，不含控制字符，同书忽略大小写唯一，`source_chapter_ref = NULL`）。
- **成功响应（`200 OK`）**：返回新建目录对象（`noteCount: 0`）。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`409 READING_NOTE_FOLDER_ALREADY_EXISTS`。

---

### 5.15c 重命名碎片目录

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/folders/:folderId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "name": "第一章 财政与事权" }`（仅修改 `name`，保留 `source_chapter_ref` 不变以确保后续外部同步仍精准落位）。
- **成功响应（`200 OK`）**：返回更新后的目录对象（含当前 `noteCount`）。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`409 READING_NOTE_FOLDER_ALREADY_EXISTS`。

---

### 5.15d 删除碎片目录

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/folders/:folderId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 若目录下存在可见笔记（`deleted_at IS NULL`），拒绝删除并返回 `409 READING_NOTE_FOLDER_NOT_EMPTY`；
  - 若目录下无可见笔记，事务内硬删该目录及其下全部 `reading_note_headings`，保留已软删墓碑笔记不动以防同步复活。
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "folderId": "190234819203481801" } }`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`409 READING_NOTE_FOLDER_NOT_EMPTY`。

---

### 5.15e 查询碎片目录主体内容

- **Endpoint**：`GET /api/reading/shelf/books/:bookId/folders/:folderId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 校验书籍与目录归属后，一次返回该目录的基本信息（含最新 `noteCount`）、目录内一二级小节标题（按 `level ASC, sort_order ASC, id ASC`）以及未软删的碎片笔记列表（按 `sort_order ASC, id ASC`，并批量聚合每条笔记关联的 `mindmapNodeIds`）。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "folder": {
      "folderId": "190234819203481801",
      "name": "第一章 地方政府的权力与事务",
      "sortOrder": 1,
      "noteCount": 6,
      "createdAt": "2026-12-29T15:30:00Z",
      "updatedAt": "2026-12-29T15:30:00Z"
    },
    "headings": [
      {
        "headingId": "190234819203481901",
        "level": 1,
        "parentId": "",
        "title": "事权划分的三条原则",
        "sortOrder": 1
      }
    ],
    "notes": [
      {
        "noteId": "190234819203482001",
        "folderId": "190234819203481801",
        "headingId": "",
        "conceptId": "",
        "type": "insight",
        "content": "这里是想法正文",
        "sourceQuote": "这里是关联原文摘录",
        "location": "第一章 地方政府的权力与事务",
        "source": "weread_sync",
        "sourceUrl": "",
        "mindmapNodeIds": [],
        "starred": false,
        "answer": "",
        "resolved": false,
        "done": false,
        "emotionMood": "",
        "sortOrder": 1,
        "createdAt": "2026-12-29T15:30:00Z",
        "updatedAt": "2026-12-29T15:30:00Z"
      }
    ]
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`。

---

### 5.15f 新增目录小节标题（一级 / 二级）

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/folders/:folderId/headings`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "level": 1, "parentId": "", "title": "事权划分的三条原则" }`
  - `level` 仅允许 `1` 或 `2`；
  - `title` 去首尾空白后 `1..60` 字符，不含控制字符；
  - `level == 1` 时 `parentId` 必须为空；`level == 2` 时 `parentId` 必须指向同目录下已存在的一级标题；
  - `sortOrder` 自动取同级 `MAX(sort_order) + 1`。
- **成功响应（`200 OK`）**：返回新建 `NoteHeadingDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15g 重命名目录小节标题

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/folders/:folderId/headings/:headingId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "title": "新小节名称" }`（去首尾空白后 `1..60` 字符，不含控制字符）。
- **成功响应（`200 OK`）**：返回更新后的 `NoteHeadingDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15h 删除目录小节标题

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/folders/:folderId/headings/:headingId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 删除一级标题时，事务内级联删除其下全部二级标题，并将这些标题下的笔记 `heading_id` 退回章顶默认区（`""`）；
  - 删除二级标题时，事务内将该二级标题下的笔记 `heading_id` 退回其父一级标题；
  - 绝不删除任何碎片笔记。
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "headingId": "190234819203481901" } }`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15i 新增碎片笔记

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/notes`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "folderId": "190234819203481801",
  "headingId": "",
  "type": "insight",
  "content": "事权划分的核心在信息复杂度与外部性",
  "sourceQuote": "",
  "location": "",
  "conceptId": "",
  "answer": "",
  "emotionMood": ""
}
```

- **业务规则**：
  - 校验 `folderId` 属于该书；若传入 `headingId`，校验其属于该目录；
  - `type` 仅允许 `quote/story/association/question/insight/emotion/action`；
  - `content` 去空白后 `1..2000` 字符；`sourceQuote` 选填 `0..2000` 字符（`type == quote` 时忽略置空）；`answer` 选填 `0..1000` 字符（`type == question` 且非空时自动置 `resolved = true`）；`emotionMood` 仅 `type == emotion` 时允许 `joy/anger/sadness/delight`；
  - `source` 固定为 `manual`，`sortOrder` 取目标分组 `MAX(sort_order) + 1`。
- **成功响应（`200 OK`）**：返回新建 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15j 编辑碎片笔记（含标星 / 解答 / 践行状态）

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/notes/:noteId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：支持部分更新，可选字段包括 `folderId`、`headingId`、`type`、`content`、`sourceQuote`、`location`、`conceptId`、`starred`、`answer`、`resolved`、`done`、`emotionMood`。
- **业务规则**：
  - 仅更新请求中出现的字段，并校验目标字段约束（若更换 `folderId` 但未显式传 `headingId`，自动将 `headingId` 重置为 `""`；若传入 `answer` 非空且未显式传 `resolved`，`question` 类型自动置 `resolved = true`）；
  - 绝不修改 `source` 与 `source_ref_id`。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15m 通用碎片笔记查询与搜索

- **Endpoint**：`GET /api/reading/notes`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **Query 参数（全部可选，可自由组合）**：
  - `bookId`：按单本书籍筛选（思维导图页传入当前 `bookId`；全局搜索页可省略以跨书检索）
  - `folderId`：按碎片目录筛选
  - `types`：按碎片类型多选筛选，逗号分隔（如 `quote,insight`）
  - `keyword`：按正文（`content`）或原文摘录（`source_quote`）模糊匹配（大小写不敏感）
  - `mindmapNodeId`：按已挂载的思维导图节点 ID 筛选
  - `starred` / `resolved` / `done`：布尔筛选（`true` / `false`）
  - `limit` / `offset`：分页参数（默认 `limit=200`，最大 `500`，`offset >= 0`）
- **业务规则**：
  - 仅查询当前登录用户下 `deleted_at IS NULL` 的可见笔记，默认按 `created_at DESC, id DESC` 排序；
  - 批量查询 `reading_note_mindmap_links` 回填每条笔记的 `mindmapNodeIds`（无 N+1）。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "total": 18,
    "items": [
      {
        "noteId": "190234819203482001",
        "bookId": "190234819203481600",
        "folderId": "190234819203481801",
        "headingId": "",
        "conceptId": "",
        "type": "insight",
        "content": "这里是想法正文",
        "sourceQuote": "这里是关联原文摘录",
        "location": "第一章",
        "source": "weread_sync",
        "sourceUrl": "",
        "mindmapNodeIds": ["mm-node-1"],
        "starred": false,
        "answer": "",
        "resolved": false,
        "done": false,
        "emotionMood": "",
        "sortOrder": 1,
        "createdAt": "2026-12-29T15:30:00Z",
        "updatedAt": "2026-12-29T15:30:00Z"
      }
    ]
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`。

---

### 5.15n 挂载碎片笔记至思维导图节点

- **Endpoint**：`PUT /api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 校验书籍归属、笔记存在且未软删、`nodeId` 合法；
  - 在 `reading_note_mindmap_links` 中幂等创建关联（已存在不报错）；
  - 返回更新后的 `NoteItemDTO`（含最新 `mindmapNodeIds`）。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`。

---

### 5.15o 取消碎片笔记与思维导图节点的挂载

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 校验书籍归属、笔记存在且未软删、`nodeId` 合法；
  - 从 `reading_note_mindmap_links` 中幂等移除该关联；
  - 返回更新后的 `NoteItemDTO`（含最新 `mindmapNodeIds`）。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`。

---

### 5.15k 删除碎片笔记（软删除）

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/notes/:noteId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：事务内对目标笔记写入 `deleted_at = NOW()`（保留软删墓碑防止外部同步复活），并清理该笔记在 `reading_note_mindmap_links` 中的关联记录。
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "noteId": "190234819203482001" } }`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`。

---

### 5.15l 挪动碎片笔记位置与分组重排

- **Endpoint**：`PATCH /api/reading/shelf/books/:bookId/notes/:noteId/position`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：

```json
{
  "folderId": "190234819203481801",
  "headingId": "190234819203481901",
  "targetNoteId": "190234819203482002",
  "position": "before"
}
```

- **业务规则**：
  - `folderId` 缺省沿用该笔记当前所属目录；`headingId` 传 `""` 表示移入章顶默认区，非空则校验属于目标目录；
  - `targetNoteId` 选填；若传入，校验其属于目标目录且位于目标 `headingId` 分组，`position` 支持 `before` / `after`（缺省 `after`）；未传 `targetNoteId` 时追加到目标分组末尾；
  - 事务内更新目标笔记的 `folder_id` / `heading_id`，并将目标分组内全部可见笔记按新顺序重排 `sort_order` 为连续 `1..N`。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`、`404 READING_NOTE_FOLDER_NOT_FOUND`、`404 READING_NOTE_HEADING_NOT_FOUND`。

---

### 5.15m 通用碎片笔记查询与搜索

- **Endpoint**：`GET /api/reading/notes`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **Query 参数（全部可选，可自由组合）**：
  - `bookId`：按单本书籍筛选（思维导图页传入当前 `bookId`；全局搜索页可省略以跨书检索）
  - `folderId`：按碎片目录筛选
  - `types`：按碎片类型多选筛选，逗号分隔（如 `quote,insight`）
  - `keyword`：按正文（`content`）或原文摘录（`source_quote`）模糊匹配（大小写不敏感）
  - `mindmapNodeId`：按已挂载的思维导图节点 ID 筛选
  - `starred` / `resolved` / `done`：布尔筛选（`true` / `false`）
  - `limit` / `offset`：分页参数（默认 `limit=200`，最大 `500`，`offset >= 0`）
- **业务规则**：
  - 仅查询当前登录用户下 `deleted_at IS NULL` 的可见笔记，默认按 `created_at DESC, id DESC` 排序；
  - 批量查询 `reading_note_mindmap_links` 回填每条笔记的 `mindmapNodeIds`（无 N+1）。
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "total": 18,
    "items": [
      {
        "noteId": "190234819203482001",
        "bookId": "190234819203481600",
        "folderId": "190234819203481801",
        "headingId": "",
        "conceptId": "",
        "type": "insight",
        "content": "这里是想法正文",
        "sourceQuote": "这里是关联原文摘录",
        "location": "第一章",
        "source": "weread_sync",
        "sourceUrl": "",
        "mindmapNodeIds": ["mm-node-1"],
        "starred": false,
        "answer": "",
        "resolved": false,
        "done": false,
        "emotionMood": "",
        "sortOrder": 1,
        "createdAt": "2026-12-29T15:30:00Z",
        "updatedAt": "2026-12-29T15:30:00Z"
      }
    ]
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`。

---

### 5.15n 挂载碎片笔记至思维导图节点

- **Endpoint**：`PUT /api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 校验书籍归属、笔记存在且未软删、`nodeId` 合法；
  - 在 `reading_note_mindmap_links` 中幂等创建关联（已存在不报错）；
  - 返回更新后的 `NoteItemDTO`（含最新 `mindmapNodeIds`）。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`。

---

### 5.15o 取消碎片笔记与思维导图节点的挂载

- **Endpoint**：`DELETE /api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：
  - 校验书籍归属、笔记存在且未软删、`nodeId` 合法；
  - 从 `reading_note_mindmap_links` 中幂等移除该关联；
  - 返回更新后的 `NoteItemDTO`（含最新 `mindmapNodeIds`）。
- **成功响应（`200 OK`）**：返回更新后的 `NoteItemDTO`。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_BOOK_NOT_FOUND`、`404 READING_NOTE_NOT_FOUND`。

---

### 5.16 手动导出单书至外部平台（已定稿待开发，一期支持飞书个人知识库）

- **Endpoint**：`POST /api/reading/shelf/books/:bookId/exports/:provider`（一期支持 `provider = feishu_wiki`，后续可扩展其他导出源）
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **前置条件**：当前用户已完成对应外部平台 OAuth 授权（`user_credentials`），且在连接器配置（`user_configs`）中已选定目标保存位置。
- **请求体**：空。
- **业务规则**：
  - 按 `bookId + provider` 加单书导出防重入锁，并发重入返回 `409 READING_EXPORT_IN_PROGRESS`；
  - 以飞书个人知识库为例：在用户选定的知识库节点下创建或原地更新 `<书名>` 父文档节点（书籍档案 + 阅读目标 + 核心概念），并在其下创建或原地更新 `全局思维导图` 与各碎片目录子文档节点；
  - 写入/更新通用映射表 `reading_book_exports`，控制上游写频并批量写入内容块。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "bookId": "190234819203481600",
    "provider": "feishu_wiki",
    "externalUrl": "https://example.feishu.cn/wiki/wikcnXXXXXX",
    "updatedDocs": 5,
    "exportedAt": "2026-12-29T16:10:00Z"
  }
}
```

- **失败响应**：`400 INVALID_PARAMS`、`400 READING_EXPORT_TARGET_UNBOUND`（未授权目标平台或未选择保存位置）、`401 READING_EXPORT_TOKEN_EXPIRED`（目标平台授权已失效需重新连接）、`404 READING_BOOK_NOT_FOUND`、`409 READING_EXPORT_IN_PROGRESS`、`502 READING_EXPORT_UPSTREAM_ERROR`。

---

## 六、 书架自定义标签管理 API 接口定义

### 6.1 获取全部自定义标签

- **Endpoint**：`GET /api/reading/shelf/tags`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **成功响应（`200 OK`）**：

```json
{
  "code": "OK",
  "data": {
    "items": [
      {
        "tagId": "190234819203481601",
        "name": "经济学",
        "bookCount": 3,
        "createdAt": "2026-12-10T09:00:00Z",
        "updatedAt": "2026-12-10T09:00:00Z"
      }
    ]
  }
}
```

### 6.2 创建自定义标签

- **Endpoint**：`POST /api/reading/shelf/tags`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "name": "经济学" }`（去首尾空白后 `1..24` 字符，同用户唯一，单用户最多 `7` 个标签）
- **成功响应（`200 OK`）**：返回新建标签对象（`bookCount: 0`）。
- **失败响应**：`400 INVALID_PARAMS`、`400 READING_TAGS_LIMIT_EXCEEDED`（用户自定义标签数已达上限，默认 `7`）、`409 READING_TAG_ALREADY_EXISTS`。

### 6.3 重命名自定义标签

- **Endpoint**：`PATCH /api/reading/shelf/tags/:tagId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **请求体**：`{ "name": "宏观经济" }`（去首尾空白后 `1..24` 字符，同用户唯一）
- **成功响应（`200 OK`）**：返回更新后的标签对象。
- **失败响应**：`400 INVALID_PARAMS`、`404 READING_TAG_NOT_FOUND`、`409 READING_TAG_ALREADY_EXISTS`。

### 6.4 删除自定义标签

- **Endpoint**：`DELETE /api/reading/shelf/tags/:tagId`
- **鉴权**：`middleware.Session` + `middleware.RequireWeReadBinding`
- **业务规则**：事务内删除 `reading_book_tags` 中该标签关联与 `reading_tags` 记录，绝不影响任何书籍。
- **成功响应（`200 OK`）**：`{ "code": "OK", "data": { "tagId": "190234819203481601" } }`。
- **失败响应**：`404 READING_TAG_NOT_FOUND`。

---

## 七、 定时任务触发入口（`schedulers` 驱动层）

本接口位于 `backend/src/schedulers/reading`，专供外部定时任务系统（Cron / K8s CronJob / 调度平台）按周期触发阅读榜单与个人书架进度刷新。

### 7.1 触发阅读榜单快照刷新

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

### 7.2 触发个人书架阅读进度刷新

- **Endpoint**：`POST /schedulers/reading/progress/refresh`
- **鉴权**：不走用户 Cookie Session；复用全局 `schedulers.TokenAuth` 中间件（`X-Scheduler-Token`）。
- **Query 参数**：
  - `user_id`（可选，`string`）：缺省时全量刷新所有 `status = 'active'` 且已绑定微信读书密钥的用户；传入时仅定向刷新该指定活跃用户（便于运维与排查）。
- **执行行为**：读取目标用户在 `reading_books` 中 `shelf_status = 'reading'` 的书籍（已完成书籍不同步），逐本小并发调用微信读书 `/book/getprogress` 回写 `progress`、`last_read_at`、`source_status`（空进度记录不覆写以防清零，绝不自动修改 `shelf_status`）。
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
| `succeededUsers` | `number` | 是 | 成功拉取并写回进度与同步元信息的用户数 |
| `keyInvalidUsers` | `number` | 是 | 密钥被微信读书网关拒绝并标记为 `key_invalid` 的用户数 |
| `failedUsers` | `number` | 是 | 因上游超时/网络抖动或存储异常导致本轮失败（保留原值）的用户数 |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 服务端配置了 `scheduler.http_token`，但请求头缺失或不匹配 |
| `400` | `INVALID_PARAMS` | 传入的 `user_id` 参数格式非法（含空白、控制字符或超长） |
| `400` | `READING_WEREAD_UNBOUND` | 仅定向刷新模式：指定用户未绑定微信读书密钥或服务端无法解密该密钥 |
| `404` | `USER_NOT_FOUND` | 仅定向刷新模式：指定用户不存在或账号已禁用 |
| `409` | `READING_PROGRESS_REFRESH_IN_PROGRESS` | 当前已有全量或同用户的阅读进度刷新任务正在执行，拒绝并发重入 |
| `500` | `INTERNAL_ERROR` | 查询用户列表异常或服务端内部错误 |

---

### 7.3 触发外部笔记定时同步（一期支持微信读书）

- **Endpoint**：`POST /schedulers/reading/notes/sync`
- **鉴权**：不走用户 Cookie Session；复用全局 `schedulers.TokenAuth` 中间件（`X-Scheduler-Token`）。
- **建议调度频率**：外部 Cron 每 **30 分钟或 1 小时** 触发一次（推荐 `30 * * * *` 与进度刷新错峰）。
- **Query 参数**：
  - `source`（可选，`string`）：指定同步的导入源（如 `weread`），缺省时同步所有已注册的外部导入源；
  - `user_id`（可选，`string`）：缺省时全量扫描 `user_configs` 中开启对应导入连接器（一期为 `reading.connector.weread_import`，`enabled = 1`）且账号活跃、已绑定凭据的用户；传入时仅定向同步该指定用户（同样校验其是否开启对应连接器开关，未开启则计入 `skippedUsers` 跳过）。
- **执行行为**：
  - 仅扫描目标用户书架中 `shelf_status = 'reading'` 的在读书籍，复用与 `5.15` 完全相同的通用单书同步内核；
  - 若某本书恰好正被用户手动同步中（命中单书防重入锁），静默跳过该本不报错；
  - 单本遇外部源凭据失效时立即熔断该用户剩余书籍并计入 `keyInvalidUsers`。
- **请求体**：空。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-29T16:00:00Z",
    "totalUsers": 10,
    "syncedUsers": 8,
    "skippedUsers": 0,
    "keyInvalidUsers": 1,
    "failedUsers": 1,
    "totalCreatedNotes": 15
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 是 | 本次定时同步完成时间（RFC3339 UTC） |
| `totalUsers` | `number` | 是 | 本轮纳入扫描的目标用户总数 |
| `syncedUsers` | `number` | 是 | 本轮同步成功的用户数 |
| `skippedUsers` | `number` | 是 | 因无在读书籍或全部书籍正被手动同步而跳过的用户数 |
| `keyInvalidUsers` | `number` | 是 | 密钥被微信读书网关拒绝的用户数 |
| `failedUsers` | `number` | 是 | 因上游超时或存储异常导致本轮失败的用户数 |
| `totalCreatedNotes` | `number` | 是 | 本轮全量新增入库的碎片笔记总数 |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 服务端配置了 `scheduler.http_token`，但请求头缺失或不匹配 |
| `400` | `INVALID_PARAMS` | 传入的 `user_id` 参数格式非法 |
| `400` | `READING_WEREAD_UNBOUND` | 仅定向同步模式：指定用户未绑定微信读书密钥或无法解密 |
| `404` | `USER_NOT_FOUND` | 仅定向同步模式：指定用户不存在或账号已禁用 |
| `409` | `READING_NOTES_SYNC_IN_PROGRESS` | 当前已有全量或同用户的笔记同步任务正在执行，拒绝并发重入 |
| `500` | `INTERNAL_ERROR` | 查询用户列表异常或服务端内部错误 |
