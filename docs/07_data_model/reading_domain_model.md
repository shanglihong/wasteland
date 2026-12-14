# Reading 领域模型与存储规范

本文档定义 Wasteland 阅读域（`reading`）的领域边界、实体模型、外部信源映射及存储规范。对外 HTTP 通信契约见 [reading_api.md](../08_api_specification/reading_api.md)。

> `reading` 域面向阅读全生命周期设计，当前第一期落地**阅读榜单（Rank）**子能力；后续规划的个人阅读进度、书摘等功能将在同一领域包下按子能力文件扩展（如 `progress_*.go`、`quote_*.go`）。

---

## 一、 领域边界与分层职责

遵循项目 DDD 六边形架构规范（单向依赖）：

- **驱动层**：
  - `backend/src/api/reading`：面向前端暴露 HTTP 业务接口（本期为公开只读 `GET /api/reading/ranks`），仅调用 `application/reading` 应用服务。
  - `backend/src/schedulers/reading`：面向外部定时任务系统暴露独立的 HTTP 触发入口 `POST /schedulers/reading/ranks/refresh`（与 `/api/*` 路由空间隔离，共用 `X-Scheduler-Token` 鉴权中间件），仅调用 `application/reading` 应用服务。
- **应用层（`backend/src/application/reading`）**：
  - 编排微信读书三榜并发抓取、单榜故障回退、领域聚合与变更感知快照切换，不承载具体业务规则或 Redis 序列化细节。
- **领域层（`backend/src/domain/reading`）**：
  - `rank_entity.go`：定义阅读榜单实体与值对象（`RankCategoryID`、`RankCategory`、`RankSignalType`、`RankSignal`、`RawRankBook`、`RankBatch`、`RankItem`、`RankSnapshot`）；
  - `port.go`：统一收拢本领域全部仓储、外部抓取与领域服务接口（本期包含 `RankSourceFetcher`、`RankSnapshotStore`、`RankDomainService`）；
  - `rank_service.go`：实现分类规整、跨榜命中统计、历史排名索引对比与变化信号计算纯逻辑；
  - `errors.go`：定义领域哨兵错误（`ErrRankSnapshotNotFound`、`ErrInvalidRankSnapshot`）。
- **基础设施层**：
  - `backend/src/infrastructure/weread`：微信读书公开接口的纯标准库 HTTP 抓取适配器；
  - `backend/src/infrastructure/redis/reading_rank_store.go`：基于 Redis 的阅读榜单快照与单榜兜底缓存适配器。

---

## 二、 阅读榜单领域实体与值对象

### 2.1 榜单分类枚举 `RankCategoryID`

| 枚举值 | 展示名称 | 对应微信读书榜单标识 | 定位 |
| :--- | :--- | :--- | :--- |
| `rising` | 飙升 | `rising` | 近期阅读热度快速攀升的书籍 |
| `hot-search` | 热搜 | `hot_search` | 近期搜索与讨论热度最高的书籍 |
| `new-books` | 新书 | `newbook` | 近期新上架的热门书籍 |

### 2.2 变化信号枚举 `RankSignalType`

| 枚举值 | 展示文案 | 触发条件 |
| :--- | :--- | :--- |
| `rising` | 具体上升位数（如 `"5"`、`"12"`） | 存在上一版基准快照 `prev`，该书在上一版同分类全量抓取排名（Top 20）中存在，且 `prevRank - currentRank >= 2` |
| `new` | 新书榜为 `"新上榜"`，其余榜为 `"新"` | 存在上一版基准快照 `prev`，且该书不在上一版同分类全量抓取排名（Top 20）中 |
| `hot` | `"热"` | 同一 `BookID` 同时出现在 >= 2 个子榜的展示条目（Top 8）中；或存在 `prev`、上一版也在榜且本轮稳居本榜 Top 2 |

- **优先级**：`rising` > `new` > `hot`（优先突出名次跃升与新上榜变化，避免被跨榜或常驻热榜标签覆盖）。
- **冷启动策略**：首次生成快照（无 `prev`）时不生成 `rising` 与 `new`，仅在跨多榜命中时可标记 `hot`。

### 2.3 原始抓取书籍 `RawRankBook`

由微信读书抓取适配器输出的单本标准化条目：

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `CategoryID` | `RankCategoryID` | 是 | 归属榜单分类（`rising` / `hot-search` / `new-books`） |
| `BookID` | `string` | 是 | 微信读书原始书籍唯一标识（如 `3300243951`） |
| `Title` | `string` | 是 | 书名（去首尾空白） |
| `Author` | `string` | 是 | 作者（去首尾空白） |
| `Cover` | `string` | 否 | 书籍封面图片链接（`http`/`https`） |
| `Genre` | `string` | 否 | 规整后的题材短标签（由原始分类如 `文学-外国文学` 提取末级 `外国文学`） |
| `RatingLabel` | `string` | 否 | 格式化后的推荐值文案（如 `推荐值 94%`，原站无评分时为空） |
| `Summary` | `string` | 否 | 完整书籍简介（仅规整换行与多余空白，不做截断省略） |
| `URL` | `string` | 是 | 微信读书跳转链接（优先取 `readerLink`，缺失时回退为搜索页 URL） |

### 2.4 榜单条目 `RankItem`

对外展示的阅读榜单条目领域实体：

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `string` | 是 | 榜单条目稳定唯一标识，格式 `<categoryId>:<bookId>` |
| `BookID` | `string` | 是 | 原始书籍唯一标识，供跨榜识别及后续阅读进度关联 |
| `CategoryID` | `RankCategoryID` | 是 | 所属榜单分类（`rising` / `hot-search` / `new-books`） |
| `Rank` | `int` | 是 | 分类内展示排名，从 `1` 开始连续递增 |
| `Title` | `string` | 是 | 书名 |
| `Author` | `string` | 是 | 作者 |
| `Cover` | `string` | 否 | 书籍封面图片链接（`https://cdn.weread.qq.com/...`） |
| `Genre` | `string` | 否 | 题材分类短标签 |
| `RatingLabel` | `string` | 否 | 推荐值文案（如 `推荐值 94%`） |
| `Summary` | `string` | 否 | 书籍简介摘要 |
| `Signal` | `*RankSignal` | 否 | 变化信号（`Type` + `Label`） |
| `URL` | `string` | 是 | 微信读书跳转链接 |

### 2.5 阅读榜单快照 `RankSnapshot`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `UpdatedAt` | `time.Time` | 是 | 快照生成时间（UTC） |
| `Categories` | `[]RankCategory` | 是 | 有序分类列表（`rising`、`hot-search`、`new-books`） |
| `Items` | `[]RankItem` | 是 | 按分类顺序与排名升序排列的展示条目集合（每类默认 Top 8） |
| `RankIndex` | `map[RankCategoryID]map[string]int` | 否 | 内部持久化字段：各分类完整抓取列表（Top 20）的 `bookId -> rank` 映射，仅用于与下一轮对比计算准确跃升位数，**不对外暴露** |

---

## 三、 外部信源映射（微信读书公开 Web 接口）

全部三个榜单接口均已直连实测验证，免登录、免 Cookie，仅需携带 `?rank=1` 参数与常规浏览器 `User-Agent`：

| `CategoryID` | 展示名称 | 数据端点 | 单次返回条数 |
| :--- | :--- | :--- | :--- |
| `rising` | 飙升 | `https://weread.qq.com/web/bookListInCategory/rising?rank=1` | 20 |
| `hot-search` | 热搜 | `https://weread.qq.com/web/bookListInCategory/hot_search?rank=1` | 20 |
| `new-books` | 新书 | `https://weread.qq.com/web/bookListInCategory/newbook?rank=1` | 20 |

### 字段清洗与映射规则

原始 JSON 结构为 `books[].bookInfo`：

| 原始字段 | 目标字段 | 转换规则 |
| :--- | :--- | :--- |
| `bookInfo.bookId` | `BookID` | 去首尾空白，为空则丢弃该条 |
| `bookInfo.title` | `Title` | 去首尾空白，为空则丢弃该条 |
| `bookInfo.author` | `Author` | 去首尾空白；若为空则置为 `"佚名"` |
| `bookInfo.cover` | `Cover` | 校验为 `http://` 或 `https://` URL，非法时置空 |
| `bookInfo.category` | `Genre` | 按 `-` 分割取末段非空子分类（如 `精品小说-悬疑推理` -> `悬疑推理`）；无 `-` 则原样保留 |
| `bookInfo.newRating` | `RatingLabel` | 千分制整数（如 `942`），`> 0` 时按四舍五入格式化为 `推荐值 <int>%`（如 `推荐值 94%`）；`<= 0` 时置空 |
| `bookInfo.intro` | `Summary` | 保留完整简介，统一 `\r\n`/`\r` 为 `\n`，折叠段内连续水平空白并去除多余空行，不做截断省略 |
| `bookInfo.readerLink` | `URL` | 校验为 `http://` 或 `https://` 直达链接；若缺失或非法，回退拼接 `https://weread.qq.com/web/search/books?keyword=<url编码书名>` |

---

## 四、 容错、变更感知与快照切换规则

1. **单榜隔离与兜底缓存**：三个子榜并发抓取（默认单榜超时 `8s`）。抓取成功且非空时覆写该子榜兜底缓存；抓取失败或返回空列表时记录告警日志，并尝试回退读取 Redis 中该子榜的兜底缓存，避免单榜异常影响整份榜单。
2. **展示截断与全量索引保留**：同分类内按原站返回顺序去重（按 `BookID`），将全量有效条目（最多 20 条）写入 `RankIndex`，展示列表 `Items` 截取前 `MaxItemsPerCategory` 条（默认 `8` 条）。
3. **变更感知的基准快照（`prev`）滚动策略**：
   - 书榜变化频率显著低于新闻热点，为避免高频定时刷新将有效变化信号冲空：
   - 刷新前同时读取 `current` 与 `prev`。
   - **若本轮各分类展示条目的 `BookID` 序列与旧 `current` 完全一致**：保留原有 `prev` 内容不被覆盖，继续以原 `prev` 作为 diff 基准计算变化信号，并将 `current` 与 `prev` 一并写回同步续期 `SnapshotTTL`（避免榜单长时间无变化导致 `prev` 提前过期）。
   - **若本轮榜单发生实际变化**：将旧 `current` 写入 `prev`，并以旧 `current` 作为 diff 基准计算新变化信号，再写入新 `current`。
4. **全失败保护**：若全部三个子榜均无有效条目（含兜底缓存为空），保留既有快照不变并返回服务不可用错误，绝不写入空榜单。

---

## 五、 纯 Redis 存储模型（阅读榜单子能力）

本期阅读榜单不引入 MySQL 表结构，统一使用可配置前缀（默认 `wasteland:reading:ranks:`）：

| Key | Value 格式 | 默认 TTL | 用途 |
| :--- | :--- | :--- | :--- |
| `<prefix>current` | `RankSnapshot` JSON（含 `RankIndex`） | `72h` | 对外 API 只读展示的最新阅读榜单快照 |
| `<prefix>prev` | `RankSnapshot` JSON（含 `RankIndex`） | `72h` | 上一版有差异的基准快照，供领域服务对比计算 `rising` / `new` / `hot` |
| `<prefix>source:<categoryId>` | `[]RawRankBook` JSON | `24h` | 单榜最近一次成功抓取数据，用于上游故障兜底 |

### 运行时配置项（`config.yaml`）

在根配置 `Config` 下新增 `reading` 节点（环境变量前缀 `READING_RANK_*`）：

| YAML 路径 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `reading.rank.http_timeout` | `8s` | 单个微信读书榜单 HTTP 抓取超时 |
| `reading.rank.max_items_per_category` | `8` | 每个子榜对外展示的最大条目数 |
| `reading.rank.snapshot_ttl` | `72h` | Redis `current` / `prev` 快照过期时间 |
| `reading.rank.source_cache_ttl` | `24h` | Redis 单榜兜底缓存过期时间 |
| `reading.rank.key_prefix` | `wasteland:reading:ranks:` | Redis Key 前缀 |
