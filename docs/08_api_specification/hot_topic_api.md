# HotTopic 领域 API 接口规范

本文档定义 Wasteland 热点榜单域（`hottopic`）面向前端的 HTTP API 通信契约。底层领域模型与 Redis 存储规范见 [hot_topic_domain_model.md](../07_data_model/hot_topic_domain_model.md)。

---

## 一、 全局协议约定

- **路由路径**：`GET /api/hot-topics`
- **鉴权方式**：加入 API 域公开路由白名单（`apiPublicRoutes`），首页未登录访客与已登录用户均可直接读取。
- **JSON 响应格式**：
  - 成功响应统一返回 `200 OK` 与 `{ "code": "OK", "data": ... }`；
  - 失败响应返回标准 HTTP 状态码与 `{ "code": "<ERROR_CODE>", "message": "<可读文案>" }`。
- **只读与防穿透**：`GET /api/hot-topics` 仅读取服务端 Redis 中的最新快照，**不直接触发外部站点实时抓取**；快照刷新由外部定时任务通过独立调度入口 `POST /schedulers/hot-topics/refresh` 触发。
- **时间格式**：所有时间字段统一返回 RFC3339 UTC 字符串（如 `2026-12-14T12:30:00Z`），由前端转换为相对时间文案。

---

## 二、 核心 API 接口定义

### 2.1 获取热点榜单快照

- **Endpoint**：`GET /api/hot-topics`
- **鉴权**：公开（无需登录态）
- **Query 参数**：无（一次返回全部分类快照，前端切换 `新闻` / `科技` / `开发` 标签零延迟）

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-14T04:30:00Z",
    "categories": [
      { "id": "news", "label": "新闻" },
      { "id": "tech", "label": "科技" },
      { "id": "dev", "label": "开发" }
    ],
    "items": [
      {
        "id": "thepaper:34692341",
        "categoryId": "news",
        "rank": 1,
        "title": "示例新闻标题",
        "source": "澎湃新闻",
        "heatLabel": "75 互动",
        "publishedAt": "2026-12-14T00:47:48Z",
        "summary": "原始摘要文本，无则省略该字段",
        "signal": {
          "type": "hot",
          "label": "沸"
        },
        "url": "https://www.thepaper.cn/newsDetail_forward_34692341"
      }
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `updatedAt` | `string` | 是 | 快照最后更新时间（RFC3339 UTC） |
| `categories` | `Category[]` | 是 | 有序分类定义列表 |
| `categories[].id` | `string` | 是 | 分类标识（`news` / `tech` / `dev`） |
| `categories[].label` | `string` | 是 | 分类中文名称（`新闻` / `科技` / `开发`） |
| `items` | `TopicItem[]` | 是 | 榜单条目数组，按 `categories` 顺序与 `rank` 升序排列 |
| `items[].id` | `string` | 是 | 稳定唯一标识（`<sourceKey>:<externalId>`） |
| `items[].categoryId` | `string` | 是 | 所属分类标识（`news` / `tech` / `dev`） |
| `items[].rank` | `number` | 是 | 分类内排名，从 `1` 开始 |
| `items[].title` | `string` | 是 | 热点标题 |
| `items[].source` | `string` | 是 | 来源平台中文名 |
| `items[].heatLabel` | `string` | 否 | 格式化热度文案，源站未提供时省略 |
| `items[].publishedAt` | `string` | 否 | 发布时间（RFC3339 UTC），源站未提供时省略 |
| `items[].summary` | `string` | 否 | 纯抓取摘要文本，源站未提供时省略 |
| `items[].signal` | `object` | 否 | 变化信号对象，无变化信号时省略 |
| `items[].signal.type` | `string` | 是（`signal` 存在时） | 枚举：`hot` / `rising` / `new` |
| `items[].signal.label` | `string` | 是（`signal` 存在时） | 信号标签文案：`沸` / `飙升` / `新` |
| `items[].url` | `string` | 是 | 原平台跳转链接 |

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 触发场景与前端联动约定 |
| :--- | :--- | :--- |
| `503` | `HOT_TOPIC_UNAVAILABLE` | 服务刚启动尚未完成首次快照预热，或所有信源均不可用导致暂无快照；前端应展示温和的空态/稍后重试提示 |
| `500` | `INTERNAL_ERROR` | Redis 读写异常或快照数据损坏 |

---

## 三、 定时任务触发入口（`schedulers` 驱动层）

区别于面向前端的 `/api/*` 接口，本接口位于 `backend/src/schedulers/hottopic`，专供外部定时任务系统（如 Cron / K8s CronJob / 调度平台）按固定周期触发快照刷新。

### 3.1 触发热点榜单快照刷新

- **Endpoint**：`POST /schedulers/hot-topics/refresh`
- **鉴权**：不走用户 Cookie Session；若服务端配置了 `SCHEDULER_HTTP_TOKEN`（或 YAML 中 `scheduler.http_token`），调用方必须在请求头携带 `X-Scheduler-Token: <token>`，未配置时默认放行（应结合网关限制仅内网可访问）。
- **请求体**：空。

#### 成功响应（`200 OK`）

```json
{
  "code": "OK",
  "data": {
    "updatedAt": "2026-12-14T04:30:00Z",
    "itemCount": 24
  }
}
```

#### 失败响应

| HTTP 状态码 | 错误码 (`code`) | 说明 |
| :--- | :--- | :--- |
| `401` | `AUTH_UNAUTHORIZED` | 服务端配置了 `scheduler.http_token`，但请求头缺失或不匹配 |
| `409` | `HOT_TOPIC_REFRESH_IN_PROGRESS` | 当前已有刷新任务正在执行，拒绝并发重入 |
| `503` | `HOT_TOPIC_UNAVAILABLE` | 全部信源抓取失败且无可用兜底缓存（服务端保留旧快照不被覆盖） |
| `500` | `INTERNAL_ERROR` | Redis 写入异常或内部错误 |
