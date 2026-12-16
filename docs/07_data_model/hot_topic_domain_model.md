# HotTopic 领域模型与存储规范

本文档定义 Wasteland 热点榜单域（`hottopic`）的领域实体、精选信源映射、纯 Redis 快照存储结构及聚合规则。对外 HTTP 通信契约见 [hot_topic_api.md](../08_api_specification/hot_topic_api.md)。

---

## 一、 领域边界与分层职责

遵循项目 DDD 六边形架构规范（单向依赖）：

- **驱动层**：
  - `backend/src/api/hottopic`：面向前端暴露只读 HTTP 接口 `GET /api/hot-topics`，仅调用 `application/hottopic.Service`。
  - `backend/src/schedulers/hottopic`：面向外部定时任务系统暴露独立的 HTTP 触发入口 `POST /schedulers/hot-topics/refresh`（与 `/api/*` 路由空间隔离，支持可选 `X-Scheduler-Token` 密钥鉴权），仅调用 `application/hottopic.Service`。
- **应用层（`backend/src/application/hottopic`）**：仅依赖 `domain/hottopic.DomainService` 与 `SourceFetcher` 端口（不直接持有 `SnapshotStore`），编排多源并发抓取、并发防重入与协议视图转换。
- **领域层（`backend/src/domain/hottopic`）**：
  - 定义 `Category`、`Signal`、`RawTopic`、`TopicItem`、`Snapshot` 实体与值对象；
  - 在 `port.go` 中收拢 `SourceFetcher`、`SnapshotStore`、`DomainService` 接口；
  - 在领域服务中实现多源轮询混排、标题去重、变化信号计算及 `SnapshotStore` 快照发布与兜底缓存访问。
- **基础设施层**：
  - `backend/src/infrastructure/hottopic`：各精选信源的纯标准库 HTTP 抓取适配器（无第三方爬虫依赖）；
  - `backend/src/infrastructure/redis/hot_topic_store.go`：基于 Redis 的快照与单源兜底缓存适配器。

---

## 二、 领域实体与值对象

### 2.1 分类枚举 `CategoryID`

| 枚举值 | 展示名称 | 定位 |
| :--- | :--- | :--- |
| `news` | 新闻 | 国内时政、社会与综合热点 |
| `tech` | 科技 | 数字产品、消费硬件与科技前沿 |
| `dev` | 开发 | 软件工程、架构实践与开源项目趋势 |

### 2.2 变化信号枚举 `SignalType`

| 枚举值 | 默认文案 | 触发条件 |
| :--- | :--- | :--- |
| `hot` | `沸` | 同一话题跨 >= 2 个信源同时上榜；或本批稳居分类 Top 2 且上一批也在榜 |
| `rising` | `飙升` | 上一批快照中已在榜，且本批排名上升 >= 2 位 |
| `new` | `新` | 存在上一批快照，且该条目上一批不在当前分类榜内 |

优先级：`hot` > `rising` > `new`。冷启动首次（无 `prev` 快照）不生成 `new` 信号，仅在跨源命中时可标记 `hot`。

### 2.3 原始抓取条目 `RawTopic`

由各 `SourceFetcher` 输出的标准化单源条目：

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `SourceKey` | `string` | 是 | 信源唯一标识（如 `thepaper`、`sspai`） |
| `SourceName` | `string` | 是 | 信源展示名称（如 `澎湃新闻`、`少数派`） |
| `CategoryID` | `CategoryID` | 是 | 归属分类（`news` / `tech` / `dev`） |
| `ExternalID` | `string` | 是 | 源站条目唯一标识（用于生成稳定 ID） |
| `Title` | `string` | 是 | 标题原文（去除首尾空白） |
| `URL` | `string` | 是 | 原文跳转链接（`http`/`https`） |
| `Summary` | `string` | 否 | 纯抓取原始摘要（去除 HTML 标签并截断至 140 字符内，无则为空） |
| `HeatLabel` | `string` | 否 | 格式化后的热度标签（如 `2668.9 万热度`、`315 讨论`，无则为空） |
| `PublishedAt` | `*time.Time` | 否 | 原文发布时间（UTC），源站未提供时为 `nil` |

### 2.4 榜单条目 `TopicItem`

聚合排序与信号计算后的对外领域实体：

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `string` | 是 | 稳定唯一标识，格式 `<sourceKey>:<externalId>` |
| `CategoryID` | `CategoryID` | 是 | 所属分类（`news` / `tech` / `dev`） |
| `Rank` | `int` | 是 | 分类内排名，从 `1` 开始连续递增 |
| `Title` | `string` | 是 | 标题 |
| `Source` | `string` | 是 | 来源展示名称 |
| `HeatLabel` | `string` | 否 | 热度展示文案 |
| `PublishedAt` | `*time.Time` | 否 | 发布时间（UTC） |
| `Summary` | `string` | 否 | 原始摘要文本 |
| `Signal` | `*Signal` | 否 | 变化信号（`Type` + `Label`） |
| `URL` | `string` | 是 | 原文链接 |

### 2.5 榜单快照 `Snapshot`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `UpdatedAt` | `time.Time` | 是 | 快照生成时间（UTC） |
| `Categories` | `[]Category` | 是 | 有序分类列表（`news`、`tech`、`dev`） |
| `Items` | `[]TopicItem` | 是 | 按分类有序排列的榜单条目集合 |

---

## 三、 精选信源清单（组合 A：国内直连高稳源）

全部信源均经过直连实测验证，免登录、免 API Key、无复杂签名：

| 分类 | `SourceKey` | `SourceName` | 协议 | 数据端点 | 关键字段映射 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `news` | `thepaper` | 澎湃新闻 | JSON | `https://cache.thepaper.cn/contentapi/wwwIndex/rightSidebar` | `data.hotNews[]`: `contId`、`name`、`interactionNum`/`praiseTimes`、`pubTimeLong` |
| `news` | `qqnews` | 腾讯新闻 | JSON | `https://r.inews.qq.com/gw/event/hot_ranking_list?page_size=15` | `idlist[0].newslist[]`（过滤 `articletype == "560"`）: `id`、`title`、`url`、`abstract`、`comments`、`timestamp` |
| `news` | `toutiao` | 今日头条 | JSON | `https://www.toutiao.com/hot-event/hot-board/?origin=toutiao_pc` | `data[]`: `ClusterIdStr`、`Title`、`Url`、`HotValue` |
| `tech` | `sspai` | 少数派 | RSS 2.0 | `https://sspai.com/feed` | `channel.item[]`: `title`、`link`、`description`（去 HTML）、`pubDate` |
| `tech` | `ithome` | IT之家 | RSS 2.0 | `https://www.ithome.com/rss/` | `channel.item[]`: `title`、`link`、`description`（去 HTML）、`pubDate` |
| `tech` | `ifanr` | 爱范儿 | RSS 2.0 | `https://www.ifanr.com/feed` | `channel.item[]`: `title`、`link`、`description`（去 HTML 与尾注）、`pubDate` |
| `dev` | `juejin` | 稀土掘金 | JSON | `https://api.juejin.cn/content_api/v1/content/article_rank?category_id=1&type=hot` | `data[]`: `content.content_id`、`content.title`、`content.brief`、`content_counter.hot_rank` |
| `dev` | `infoq` | InfoQ | RSS 2.0 | `https://www.infoq.cn/feed` | `channel.item[]`: `title`、`link`、`pubDate` |
| `dev` | `hellogithub` | HelloGitHub | JSON | `https://api.hellogithub.com/v1/?sort_by=featured&page=1` | `data[]`: `item_id`、`full_name`、`title`、`summary`、`clicks_total`、`updated_at` |

---

## 四、 聚合、去重与容错规则

1. **单源隔离与降级**：所有信源并发抓取（默认单源超时 `8s`）。抓取成功时覆盖写入该源兜底缓存；抓取失败或返回空列表时记录告警日志，并尝试回退读取该源在 Redis 中的最近一次有效缓存，绝不拖垮其他信源。
2. **标题去重**：同分类下对标题做归一化（转小写、移除空白、中英文标点与常见前缀如 `视频丨`）后比对，完全相同或较长标题包含较短标题（且短标题有效长度 >= 10 字符）视为同一话题，保留先出现的条目并累计命中信源数，优先补充非空 `Summary` 与 `PublishedAt`。
3. **轮询穿插（Round-Robin）**：同分类下按固定信源顺序轮流取一条有效条目，直至凑满单类上限（默认 `8` 条），确保信源均衡、避免单一平台霸榜。
4. **快照切换**：当至少有一个分类成功产出有效条目时，将旧的 `current` 写入 `prev`，再将新快照写入 `current`；若全部信源均无数据（包括兜底缓存为空），保留原有快照不变，避免覆盖成空榜单。

---

## 五、 纯 Redis 存储模型

不引入 MySQL 表结构，统一使用可配置前缀（默认 `wasteland:hot_topics:`）：

| Key | Value 格式 | 默认 TTL | 用途 |
| :--- | :--- | :--- | :--- |
| `<prefix>current` | `Snapshot` JSON | `24h` | 对外 API 只读展示的最新榜单快照 |
| `<prefix>prev` | `Snapshot` JSON | `24h` | 上一轮快照，供领域服务对比计算 `new` / `rising` / `hot` |
| `<prefix>source:<sourceKey>` | `[]RawTopic` JSON | `6h` | 单源最近一次成功抓取数据，用于故障兜底 |
