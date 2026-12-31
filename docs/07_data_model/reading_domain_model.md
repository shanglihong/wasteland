# Reading 领域模型与存储规范

本文档定义 Wasteland 阅读域（`reading`）的领域边界、实体模型、外部信源映射及存储规范。对外 HTTP 通信契约见 [reading_api.md](../08_api_specification/reading_api.md)。

> `reading` 域面向阅读全生命周期设计，按职责拆分为根包与两个子领域目录：
> - `backend/src/domain/reading`（根包）：保留**阅读榜单（Rank）**子能力不变；
> - `backend/src/domain/reading/book`（书籍子领域）：承载**书架管理、微信读书选书搜索（Shelf）**以及迁移后的**个人阅读进度（Progress）**；
> - `backend/src/domain/reading/note`（笔记子领域）：预留给后续单书伴读（核心概念、子目录、局部碎片笔记、全局思维导图与外部笔记同步）与书摘等能力演进。

---

## 一、 领域边界与分层职责

遵循项目 DDD 六边形架构规范（单向依赖）：

- **驱动层**：
  - `backend/src/api/middleware/weread.go`：提供 `RequireWeReadBinding` 中间件，仅调用 `application/user` 应用服务校验当前会话用户为活跃态且已绑定微信读书凭据（未绑定统一拦截返回 `400 READING_WEREAD_UNBOUND`，绝不向 Context 注入明文 API Key）；挂载于所有个人阅读与书架接口（不挂载于公开阅读榜单 `GET /api/reading/ranks`）。
  - `backend/src/api/reading`：面向前端暴露 HTTP 业务接口（公开只读 `GET /api/reading/ranks`，以及受 `Session` + `RequireWeReadBinding` 保护的 `GET /api/reading/progress`、`GET /api/reading/weread/books` 与 `/api/reading/shelf/*`），仅调用 `application/reading` 应用服务。
  - `backend/src/schedulers/reading`：面向外部定时任务系统暴露独立的 HTTP 触发入口 `POST /schedulers/reading/ranks/refresh` 与 `POST /schedulers/reading/progress/refresh`（与 `/api/*` 路由空间隔离，共用 `X-Scheduler-Token` 鉴权中间件），仅调用 `application/reading` 应用服务。
- **应用层（`backend/src/application/reading`）**：
  - 严格仅依赖领域服务接口与外部抓取端口，不直接持有任何 `Store` 或 `Repository` 仓储端口；
  - `rank_service.go`：编排微信读书三榜并发抓取与单榜超时控制，通过 `domain/reading.RankDomainService` 完成兜底缓存读取、聚合发布与只读查询；
  - `shelf_service.go`：编排 `domain/user.DomainService`、`domain/reading/book.ShelfDomainService` 与 `domain/reading/book.WeReadBookProgressFetcher`，提供微信读书个人书架选书搜索、书籍入架、双状态切换、标签关联、硬删除移除及自定义标签管理（微信读书书架读取与防穿透合并统一收口在 `ShelfDomainService` 内部）；
  - `progress_service.go`：编排 `domain/user.DomainService`、`domain/reading/book.ShelfDomainService` 与 `domain/reading/book.WeReadBookProgressFetcher`，提供纯 MySQL `reading_books` 驱动的首页在读进度只读查询，以及定时拉取微信读书单书进度回写 `reading_books` 的能力（已完成书籍不同步）。
- **领域层（`backend/src/domain/reading` 及其子领域）**：
  - **`backend/src/domain/reading`（阅读榜单根包，保持不动）**：
    - `rank_entity.go` / `rank_service.go`：阅读榜单实体、值对象、变化信号计算、变更感知基准滚动及 `RankSnapshotStore` 仓储封装；
    - `port.go`：仅保留阅读榜单端口（`RankSourceFetcher`、`RankSnapshotStore`、`RankDomainService`）；
    - `errors.go`：仅保留阅读榜单哨兵错误（`ErrRankSnapshotNotFound`、`ErrInvalidRankSnapshot`、`ErrEmptyRankSnapshot`）。
  - **`backend/src/domain/reading/book`（书籍子领域）**：
    - `shelf_entity.go` / `shelf_service.go`：书架实体（`BookSource`、`BookStatus`、`ShelfBook`、`ShelfTag`、`WeReadBookCandidate`、`RawShelfBook`、`RawShelfBooks`）内聚不变式、独立状态切换、空进度防回退、选书过滤排序行为，领域服务统一收口 `ShelfRepository` 与 `WeReadShelfReader`（对外仅暴露纯业务语义方法，不暴露缓存与 TTL 技术细节）；
    - `progress_entity.go`：个人阅读进度实体（`RawBookProgress`、`ProgressItem` 及从 `ShelfBook` 投影方法）；
    - `port.go`：统一收拢书籍子领域全部仓储、外部抓取与领域服务接口；
    - `errors.go`：统一收拢书籍子领域全部哨兵错误。
  - **`backend/src/domain/reading/note`（笔记子领域，预留）**：
    - 承载后续单书伴读的核心概念、子目录、一二级标题、局部碎片笔记、全局思维导图及外部笔记同步等领域模型与端口。
- **基础设施层**：
  - `backend/src/infrastructure/weread`：封装微信读书公开榜单抓取（实现 `domain/reading.RankSourceFetcher`）与共享官方 Agent Gateway 客户端（统一维护 `/shelf/sync` 与 `/book/getprogress` 适配器，实现 `domain/reading/book` 抓取端口）；
  - `backend/src/infrastructure/mysql/reading_shelf_repository.go`：基于 MySQL 实现 `domain/reading/book.ShelfRepository`（显式事务边界保证关联清理与硬删除原子性）；
  - `backend/src/infrastructure/redis/`：提供阅读榜单快照（`reading_rank_store.go`，实现 `domain/reading.RankSnapshotStore`）与微信读书个人书架缓存装饰器（`reading_weread_shelf_cache.go`，实现 `domain/reading/book.WeReadShelfReader`，透明封装 5 分钟短缓存与单用户 singleflight 防穿透）。
  - `backend/src/infrastructure/eventbus/`：提供并发安全的进程内同步事件总线，支撑 `user` 域凭据变更事件与 `consumers/reading` 解耦订阅。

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

---

## 六、 个人阅读进度子能力（Progress）

> 个人阅读进度完全以 MySQL `reading_books` 表为唯一事实源，不引入 Redis 进度快照或同步元信息层。

### 6.1 领域实体与状态模型

归属位置：`backend/src/domain/reading/book/progress_entity.go`。

1. **原始单书进度 `RawBookProgress`**（来自 `/book/getprogress`）：
   - `BookID`（微信读书原始 `bookId`）、`Progress`（`0..100` 整数）、`UpdateTime`（UTC）、`ReadingSeconds`（累计阅读秒数，不落库）；内聚 `LatestReadAt(fallback)` 与 `IsFinished()`（`Progress >= 100`）行为。
2. **首页在读进度条目 `ProgressItem`**（由 `ShelfBook` 投影构建）：
   - `BookID`（Wasteland 书架业务 ID）、`SourceBookID`（微信读书原始 `bookId`）、`Title`、`Author`、`Progress`（`0..100`）、`LastReadAt`（UTC，Unix 零点代表尚未翻开）、`URL`。

### 6.2 查询与定时同步规则

1. **首页只读查询（`GET /api/reading/progress`）**：
   - 经 `middleware.Session` 与 `/api/reading` 前缀级 `middleware.RequireWeReadBinding` 校验通过后，直接单次查询 MySQL `reading_books` 中当前用户 `shelf_status = 'reading'` 的书籍，按 `last_read_at DESC, created_at DESC` 排序，最多返回 `MaxItems` 本（默认 `5` 本）；
   - `updatedAt` 取返回书籍中最新的 `updated_at`（书架为空时省略），不查 Redis，不穿透上游。
2. **定时进度刷新（`POST /schedulers/reading/progress/refresh`）**：
   - 查出目标活跃且已绑定微信读书密钥的用户；
   - 从 `reading_books` 读取该用户全部 `shelf_status = 'reading'` 的书籍（已在 Wasteland 标记为 `finished` 的书籍不再同步）；若暂无在读书籍，直接计为成功且不穿透微信读书网关；
   - 对每本在读书籍按小并发（默认 `BookConcurrency = 3`）调用 `/book/getprogress`：
     - 拉取到有效进度：计算较新的 `last_read_at` 与 `source_status`（`progress >= 100` 时置为 `finished`），批量回写 `reading_books`（**严禁自动修改 `shelf_status`**）；
     - **空进度防回退**：若微信读书返回 `progress == 0 && updateTime` 为零（例如用户从微信读书移出书架并清空阅读记录），**保留 `reading_books` 原值不覆写**，绝不自动删除 Wasteland 书架书籍或清零已有进度；
     - 任一本收到明确鉴权拒绝错误（`ErrProgressWeReadKeyRejected`）：中止该用户剩余抓取并在响应统计中计入 `keyInvalidUsers`；
     - 单书遇到非鉴权上游错误：记录告警日志并跳过该本，不影响同用户其他在读书籍回写。

### 6.3 外部信源映射与运行时配置

- 微信读书官方 Agent Gateway 配置为顶层共享节点 `weread`（环境变量前缀 `WEREAD_*`），向下兼容读取 `USER_WEREAD_*`：

| YAML 路径 | 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `weread.gateway_url` | `WEREAD_GATEWAY_URL` | `https://i.weread.qq.com/api/agent/gateway` | 微信读书官方 Agent Gateway 地址 |
| `weread.skill_version` | `WEREAD_SKILL_VERSION` | `1.0.7` | 网关请求必需的 `skill_version` 字段 |
| `weread.http_timeout` | `WEREAD_HTTP_TIMEOUT` | `5s` | 单次网关 HTTP 请求超时 |
| `reading.progress.max_items` | `READING_PROGRESS_MAX_ITEMS` | `5` | 首页对外展示的最大在读书籍数 |
| `reading.progress.book_concurrency` | `READING_PROGRESS_BOOK_CONCURRENCY` | `3` | 单用户查询 `/book/getprogress` 的最大并发数 |
| `reading.progress.user_concurrency` | `READING_PROGRESS_USER_CONCURRENCY` | `2` | 全量定时刷新时并发处理用户的最大并发数 |

---

## 七、 书架管理与微信读书选书搜索子能力（Shelf）

### 7.1 领域实体与双状态规则

归属位置：`backend/src/domain/reading/book/shelf_entity.go`。

1. **书籍来源枚举 `BookSource`**：
   - `weread`：微信读书（本期唯一支持来源，字段预留扩展）。
2. **阅读状态枚举 `BookStatus`**：
   - `reading`：在读；
   - `finished`：已完成。
3. **双状态模型与独立完成规则**：
   - 每本入架书籍同时维护两个状态字段：
     - `SourceStatus`（`BookStatus`）：外部来源侧阅读状态（本期对应微信读书侧状态）。入架时若 `/shelf/sync` 中 `finishReading == 1` 或单书 `/book/getprogress` 返回 `progress >= 100` 则为 `finished`，否则为 `reading`；后续由定时同步自动更新。
     - `ShelfStatus`（`BookStatus`）：用户在 Wasteland 书架上的伴读状态。入架时默认固定为 `reading`；定时同步**绝不自动修改** `ShelfStatus`。
   - **独立完成规则**：
     - 用户在 Wasteland 书架随时可手动自由切换 `ShelfStatus`（`reading` <-> `finished`），不受外部来源侧 `SourceStatus` 硬拦截；
     - 一旦书籍在 Wasteland 标记为 `finished`，定时进度同步任务将不再拉取和更新该书进度。
4. **原始微信读书书架条目与一等集合 `RawShelfBook` / `RawShelfBooks`**（来自 `/shelf/sync` 的 `books[]`，排除 `albums[]` 有声书）：
   - 字段：`BookID`、`Title`、`Author`、`Cover`、`Genre`、`ReadUpdateTime`（UTC）、`FinishReading`（`bool`）、`Secret`（`bool`）、`URL`。
   - 清洗规则：
     - `bookId` 或 `title` 为空的条目丢弃；
     - `secret == 1` 的私密书籍统一过滤，不对外暴露；
     - `cover` 经 `http`/`https` URL 校验，非法置空；
     - `category` 经 `extractLeafCategory` 提取末级题材存入 `Genre`；
     - `readerLink` 校验通过则取之，否则回退 `https://weread.qq.com/web/search/books?keyword=<url编码书名>`。
   - `RawShelfBooks` 内聚去重、过滤私密书、关键词匹配（`title` / `author` / `genre` 大小写不敏感子串匹配）与排序（`ReadUpdateTime` 降序，同时间按 `BookID` 升序）行为。
5. **微信读书选书候选条目 `WeReadBookCandidate`**：
   - 由 `RawShelfBook` 结合用户已入架 `source_book_id` 集合合成：`SourceBookID`、`Title`、`Author`（缺失兜底 `"佚名"`）、`Cover`、`Genre`、`Progress`（不穿透 `/book/getprogress`，`FinishReading == true` 为 `100`，否则为 `0`）、`FinishReading`、`LastReadAt`（`ReadUpdateTime`，零值时对外省略）、`URL`、`InShelf`（`bool`）。
6. **书架书籍实体 `ShelfBook`**：
   - 核心字段：`ID`（自增代理主键）、`BookID`（Snowflake 业务唯一 ID）、`UserID`、`Source`（`weread`）、`SourceBookID`、`Title`、`Author`、`Cover`、`Genre`、`URL`、`ReadingGoal`（必填，去首尾空白后长度 `1..500` 字符，入架后支持在书籍主页更新，不允许清空）、`Progress`（`0..100`）、`LastReadAt`（UTC，默认 Unix 零点 `1970-01-01T00:00:00Z`）、`SourceStatus`、`ShelfStatus`、`Tags`（`[]ShelfTag`）、`CreatedAt`、`UpdatedAt`。
7. **自定义标签实体 `ShelfTag`**：
   - 核心字段：`ID`、`TagID`（Snowflake 业务唯一 ID）、`UserID`、`Name`（去首尾空白后长度 `1..24` 字符，同用户下唯一）、`BookCount`（查询视图聚合字段）、`CreatedAt`、`UpdatedAt`。
8. **书籍核心概念实体 `BookConcept`**：
   - 核心字段：`ID`（自增代理主键）、`ConceptID`（Snowflake 业务唯一 ID）、`BookID`（所属书架书籍业务 ID）、`UserID`（所属用户业务 ID）、`Name`（概念名称，去首尾空白后 `1..30` 字符，同本书下忽略大小写唯一）、`Description`（概念说明，选填，去首尾空白后 `0..300` 字符）、`CreatedAt`、`UpdatedAt`。
   - 业务约束：单本书最多创建 `50` 个核心概念；查询单书详情时按 `created_at ASC, id ASC` 排序返回。
9. **书籍全局思维导图实体 `BookMindmap`**（归属位置：`backend/src/domain/reading/note/mindmap_entity.go`）：
   - 核心字段：`ID`（自增代理主键）、`BookID`（所属书架书籍业务 ID，一书一图唯一）、`UserID`（所属用户业务 ID）、`Version`（乐观锁版本号，首次落库为 `1`，每次更新递增）、`NodeCount`（节点总数，`1..1000`）、`DataJSON`（清洗后的 `mind-elixir` 树形 JSON，仅保留 `nodeData`/`direction`/`arrows`/`summaries` 白名单顶层键，单图体积上限 `512KB`）、`CreatedAt`、`UpdatedAt`。

### 7.2 选书搜索、入架与删除规则

1. **微信读书书架选书搜索（短缓存 + 可选过滤）**：
   - 仅搜索用户个人微信读书书架（`/shelf/sync`），不穿透全站搜索；
   - 优先读取 Redis 短缓存 `wasteland:reading:weread_shelf:<user_id>`（默认 TTL `5m`）；缓存未命中或请求携带 `refresh=true` 时调用 `/shelf/sync` 刷新缓存（同用户使用进程内非阻塞/合并门控防并发穿透）；
   - 若传入非空 `keyword`，在内存中按 `title` / `author` / `genre` 做大小写不敏感子串匹配；
   - 结合 `reading_books` 标记每本书的 `inShelf` 状态，防重复入架。
2. **选书入架流程**：
   - 前端仅提交 `sourceBookId` 与 `readingGoal`（必填），严禁信任前端透传的书名、作者、封面等元信息；
   - 后端从微信读书书架短缓存查找目标 `sourceBookId`（缓存未命中则调用 `/shelf/sync` 回填后查找；仍不存在返回 `ErrWeReadBookNotFound`）；
   - 查重：若 `(user_id, source, source_book_id)` 已存在，返回 `ErrBookAlreadyInShelf`；
   - 初始进度探测：针对该单本书按需调用一次 `/book/getprogress` 获取精确初始 `progress` 与 `updateTime`；**若单次调用失败（超时或网关波动），静默降级**为 `progress = finishReading ? 100 : 0`、`lastReadAt = readUpdateTime`（无则为 Unix 零点），绝不阻塞入架；
   - 初始状态：`source_status` 在 `finishReading || progress >= 100` 时为 `finished`（否则 `reading`），`shelf_status` 固定初始化为 `reading`。
3. **硬删除与事务边界**：
   - **移除书籍**：在数据库事务内先删除 `reading_book_tags`、`reading_book_concepts` 与 `reading_book_mindmaps` 中该书的关联记录，再硬删除 `reading_books` 记录（将来重加同一本微信读书书籍无唯一索引冲突）；
   - **删除标签**：在数据库事务内先删除 `reading_book_tags` 中该标签的关联记录，再硬删除 `reading_tags` 记录，绝不影响任何书籍；
   - **覆盖书籍标签**：校验所有传入 `tagIds` 均属于当前用户后，在数据库事务内全量替换该书在 `reading_book_tags` 中的关联记录。

### 7.3 MySQL 存储模型

沿用项目既有 MySQL 建模规范（自增 `id` 代理主键 + Snowflake `varchar(64)` 业务唯一标识 + `datetime(3)` UTC 时间，不存 `NULL`）：

#### 1. `reading_books`（个人书架书籍表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `book_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_book_id` | Wasteland 书架业务唯一 ID（Snowflake） |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `source` | `VARCHAR(32)` | `NOT NULL DEFAULT 'weread'` | 书籍来源标识 |
| `source_book_id` | `VARCHAR(64)` | `NOT NULL` | 外部来源书籍唯一 ID（微信读书 `bookId`） |
| `title` | `VARCHAR(255)` | `NOT NULL` | 书名 |
| `author` | `VARCHAR(255)` | `NOT NULL DEFAULT ''` | 作者 |
| `cover` | `VARCHAR(512)` | `NOT NULL DEFAULT ''` | 封面图片 URL |
| `genre` | `VARCHAR(64)` | `NOT NULL DEFAULT ''` | 题材短标签 |
| `url` | `VARCHAR(512)` | `NOT NULL` | 外部直达链接 |
| `reading_goal` | `VARCHAR(500)` | `NOT NULL` | 阅读目标/动机（必填） |
| `progress` | `TINYINT UNSIGNED` | `NOT NULL DEFAULT 0` | 阅读进度百分比（`0..100`） |
| `last_read_at` | `DATETIME(3)` | `NOT NULL DEFAULT '1970-01-01 00:00:00.000'` | 最近阅读时间（UTC；Unix 零点代表尚未翻开） |
| `source_status` | `VARCHAR(16)` | `NOT NULL DEFAULT 'reading'` | 外部来源侧状态（`reading` / `finished`） |
| `shelf_status` | `VARCHAR(16)` | `NOT NULL DEFAULT 'reading'` | 书架伴读状态（`reading` / `finished`） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 入架时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_book_id (book_id)`
  - `UNIQUE KEY uk_user_source_book (user_id, source, source_book_id)`
  - `KEY idx_user_shelf_status (user_id, shelf_status, last_read_at, created_at)`（同时服务书架状态筛选与首页 `GET /api/reading/progress` 有序扫描）

#### 2. `reading_tags`（用户自定义书架标签表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `tag_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_tag_id` | 标签业务唯一 ID（Snowflake） |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `name` | `VARCHAR(64)` | `NOT NULL` | 标签名称（业务限制 1~24 字符） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_tag_id (tag_id)`
  - `UNIQUE KEY uk_user_name (user_id, name)`

#### 3. `reading_book_tags`（书籍-标签多对多关联表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `tag_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_tags.tag_id` |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 关联创建时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_book_tag (book_id, tag_id)`
  - `KEY idx_tag_id (tag_id)`

#### 4. `reading_book_concepts`（书籍核心概念表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `concept_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_concept_id` | 核心概念业务唯一 ID（Snowflake） |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `name` | `VARCHAR(64)` | `NOT NULL` | 概念名称（业务限制 1~30 字符，同书忽略大小写唯一） |
| `description` | `VARCHAR(512)` | `NOT NULL DEFAULT ''` | 概念说明（选填，业务限制 0~300 字符） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_concept_id (concept_id)`
  - `UNIQUE KEY uk_book_name (book_id, name)`（基于 `utf8mb4_unicode_ci` 排序规则天然保证同书内名称忽略大小写唯一）
  - `KEY idx_user_book_created (user_id, book_id, created_at)`

#### 5. `reading_book_mindmaps`（书籍全局思维导图表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `book_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_book_id` | 关联 `reading_books.book_id`（一书一图） |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `version` | `INT UNSIGNED` | `NOT NULL DEFAULT 1` | 乐观锁版本号（每次保存递增） |
| `node_count` | `INT UNSIGNED` | `NOT NULL DEFAULT 1` | 导图节点总数（`1..1000`） |
| `data_json` | `JSON` | `NOT NULL` | 清洗后的 `mind-elixir` 树形 JSON（上限 `512KB`） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 首次创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_book_id (book_id)`
  - `KEY idx_user_updated (user_id, updated_at)`

### 7.4 Redis 短缓存与运行时配置

| Key | Value 格式 | 默认 TTL | 用途 |
| :--- | :--- | :--- | :--- |
| `<prefix><user_id>` | `RawShelfBooks` JSON（已过滤私密书与有声书） | `5m` | 微信读书个人书架选书短缓存，避免频繁穿透 `/shelf/sync` |

| YAML 路径 | 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `reading.shelf.max_reading_books` | `READING_SHELF_MAX_READING_BOOKS` | `3` | 单用户同时处于在读（`shelf_status = 'reading'`）状态的书架书籍数量上限 |
| `reading.shelf.max_tags` | `READING_SHELF_MAX_TAGS` | `7` | 单用户可创建的自定义书架标签数量上限 |
| `reading.shelf.max_concepts_per_book` | `READING_SHELF_MAX_CONCEPTS_PER_BOOK` | `50` | 单本书籍可创建的核心概念数量上限 |
| `reading.shelf.weread_cache_ttl` | `READING_SHELF_WEREAD_CACHE_TTL` | `5m` | 微信读书个人书架选书短缓存过期时间 |
| `reading.shelf.weread_cache_key_prefix` | `READING_SHELF_WEREAD_CACHE_KEY_PREFIX` | `wasteland:reading:weread_shelf:` | 微信读书个人书架短缓存 Redis Key 前缀 |

### 7.5 领域端口汇总

- **`backend/src/domain/reading/port.go`（阅读榜单根包，保持不动）**：
  - 仅保留 `RankSourceFetcher`、`RankSnapshotStore`、`RankDomainService`。
- **`backend/src/domain/reading/book/port.go`（书籍子领域）**：

| 端口接口 | 归属职责 | 实现位置 |
| :--- | :--- | :--- |
| `WeReadShelfFetcher` | 调用微信读书 `/shelf/sync` 拉取清洗后的个人电子书原始列表 | `infrastructure/weread` |
| `WeReadShelfReader` | 面向应用层的个人微信读书书架读取端口（基础设施层装饰器透明封装短缓存与防穿透合并） | `infrastructure/redis` |
| `WeReadBookProgressFetcher` | 调用微信读书 `/book/getprogress` 拉取单书精确进度与阅读时间 | `infrastructure/weread` |
| `ShelfRepository` | 书架书籍、标签及多对多关联的持久化与事务操作 | `infrastructure/mysql` |
| `ShelfDomainService` | 收口书架实体不变式、微信读书选书检索与书架仓储访问 | `domain/reading/book` |

- **`backend/src/domain/reading/note/`（笔记子领域）**：
  - 承载单书伴读全局思维导图（`BookMindmap`）与碎片笔记体系（碎片目录、一二级标题、碎片笔记、导图节点挂载与外部笔记同步）领域实体与端口。

---

## 八、 单书碎片笔记子能力（Note，已定稿待开发）

> 归属位置：`backend/src/domain/reading/note/`。以下表结构与删除规则已评审定稿，作为后续建表 SQL、API 规范与前后端开发的唯一事实源。

### 8.1 MySQL 表结构设计（4 张表）

#### 1. `reading_note_folders`（书籍碎片目录表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `folder_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_folder_id` | 碎片目录业务唯一 ID（Snowflake） |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `name` | `VARCHAR(64)` | `NOT NULL` | 目录名称（业务限制 1~40 字符，同书唯一） |
| `source_chapter_ref` | `VARCHAR(128)` | `NULL DEFAULT NULL` | 外部导入源章节唯一标识（如 `weread:<chapterUid>`，手动目录为 `NULL`；目录重命名后新笔记仍据此精准落位） |
| `sort_order` | `INT UNSIGNED` | `NOT NULL DEFAULT 0` | 同书目录排序值（升序） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_folder_id (folder_id)`
  - `UNIQUE KEY uk_book_name (book_id, name)`
  - `UNIQUE KEY uk_book_source_chapter (book_id, source_chapter_ref)`（MySQL 允许多个 `NULL` 并存，手动目录互不冲突，且支持多外部导入源隔离）
  - `KEY idx_user_book_sort (user_id, book_id, sort_order, id)`

#### 2. `reading_note_headings`（碎片目录内一二级标题表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `heading_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_heading_id` | 小节标题业务唯一 ID（Snowflake） |
| `folder_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_note_folders.folder_id` |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `level` | `TINYINT UNSIGNED` | `NOT NULL` | 标题层级：`1` 一级标题，`2` 二级标题 |
| `parent_id` | `VARCHAR(64)` | `NOT NULL DEFAULT ''` | 父级一级标题 `heading_id`（一级标题为空串） |
| `title` | `VARCHAR(128)` | `NOT NULL` | 标题名称（业务限制 1~60 字符） |
| `source_chapter_ref` | `VARCHAR(128)` | `NULL DEFAULT NULL` | 外部导入源二级章节唯一标识（如 `weread:<chapterUid>`，手动小节为 `NULL`；小节重命名后新笔记仍据此精准落位） |
| `sort_order` | `INT UNSIGNED` | `NOT NULL DEFAULT 0` | 同级标题排序值（升序） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_heading_id (heading_id)`
  - `UNIQUE KEY uk_folder_source_chapter (folder_id, source_chapter_ref)`（MySQL 允许多个 `NULL` 并存，手动小节互不冲突）
  - `KEY idx_folder_sort (folder_id, level, sort_order, id)`
  - `KEY idx_book_id (book_id)`

#### 3. `reading_notes`（书籍碎片笔记主表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `note_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_note_id` | 碎片笔记业务唯一 ID（Snowflake） |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `folder_id` | `VARCHAR(64)` | `NOT NULL` | 所属碎片目录 `folder_id`（必填） |
| `heading_id` | `VARCHAR(64)` | `NOT NULL DEFAULT ''` | 所属小节 `heading_id`（空串表示章顶默认区） |
| `concept_id` | `VARCHAR(64)` | `NOT NULL DEFAULT ''` | 关联核心概念 `concept_id`（选填） |
| `type` | `VARCHAR(24)` | `NOT NULL` | 碎片类型：`quote`/`story`/`association`/`question`/`insight`/`emotion`/`action` |
| `content` | `TEXT` | `NOT NULL` | 碎片正文内容（业务限制 1~2000 字符） |
| `source_quote` | `TEXT` | `NULL` | 关联原文摘录（选填，业务限制 0~2000 字符） |
| `location` | `VARCHAR(128)` | `NOT NULL DEFAULT ''` | 页码或章节位置描述 |
| `source` | `VARCHAR(24)` | `NOT NULL DEFAULT 'manual'` | 来源枚举：`manual` 手动、`weread_sync` 微信读书同步（后续可扩展 `kindle_sync` 等外部源） |
| `source_ref_id` | `VARCHAR(128)` | `NULL DEFAULT NULL` | 外部来源唯一标识（如微信读书 `bookmark:<id>` / `review:<id>`；手动笔记为 `NULL`） |
| `source_url` | `VARCHAR(512)` | `NOT NULL DEFAULT ''` | 外部原文跳转链接 |
| `starred` | `TINYINT(1)` | `NOT NULL DEFAULT 0` | 是否星标精选（`0` 否，`1` 是） |
| `answer` | `TEXT` | `NULL` | 疑问解答内容（仅 `question` 类型使用，0~1000 字符） |
| `resolved` | `TINYINT(1)` | `NOT NULL DEFAULT 0` | 疑问是否已解（`0` 未解，`1` 已解） |
| `done` | `TINYINT(1)` | `NOT NULL DEFAULT 0` | 行动灵感是否已践行（`0` 未完成，`1` 已完成） |
| `emotion_mood` | `VARCHAR(16)` | `NOT NULL DEFAULT ''` | 情绪标签（仅 `emotion` 类型：`joy`/`anger`/`sadness`/`delight`） |
| `sort_order` | `INT UNSIGNED` | `NOT NULL DEFAULT 0` | 同分组内排序值（升序） |
| `deleted_at` | `DATETIME(3)` | `NULL DEFAULT NULL` | 软删除时间（UTC；`NULL` 为正常，用于同步去重防复活） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 创建时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_note_id (note_id)`
  - `UNIQUE KEY uk_book_source_ref (book_id, source, source_ref_id)`（手动笔记 `source_ref_id` 为 `NULL` 互不冲突；同步笔记配合 `deleted_at` 天然增量去重防复活）
  - `KEY idx_book_folder_deleted (book_id, folder_id, deleted_at, sort_order, id)`
  - `KEY idx_user_book_type_deleted (user_id, book_id, deleted_at, type)`

#### 4. `reading_note_mindmap_links`（碎片笔记与思维导图节点关联表）

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `note_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_notes.note_id` |
| `node_id` | `VARCHAR(64)` | `NOT NULL` | 思维导图节点 ID（`mind-elixir node.id`） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 关联创建时间（UTC） |

- **索引**：
  - `UNIQUE KEY uk_note_node (note_id, node_id)`
  - `KEY idx_book_node (book_id, node_id)`

### 8.2 删除与级联清理规则（已定稿）

1. **移除书籍（`DELETE /api/reading/shelf/books/:bookId`）**：
   - 单事务内**全量硬删除**该 `book_id` 下的全部数据：`reading_books`、`reading_book_tags`、`reading_book_concepts`、`reading_book_mindmaps`、`reading_note_folders`、`reading_note_headings`、`reading_notes`、`reading_note_mindmap_links`；
   - 未来重新入架同一本书时将分配新的 `book_id`，可重新完整同步微信读书笔记，不留孤儿数据。
2. **删除碎片目录（`DELETE /api/reading/shelf/books/:bookId/folders/:folderId`）**：
   - **非空拦截**：若该目录下仍存在未删除的可见碎片笔记（`deleted_at IS NULL`），拒绝删除并返回业务冲突错误（`409 READING_NOTE_FOLDER_NOT_EMPTY`），提示用户先清空或迁移笔记；
   - 若目录下无可见笔记，事务内**硬删**该目录及其下所有 `reading_note_headings`；
   - **软删墓碑保留**：若目录下仅存在已软删的笔记记录（`deleted_at IS NOT NULL`），允许删除目录且**保留这些软删记录不动**，继续维持 `(book_id, source, source_ref_id)` 唯一占位，防止下次微信读书同步复活已删笔记。
3. **删除单条笔记（`DELETE /api/reading/shelf/books/:bookId/notes/:noteId`）**：
   - **统一软删**：无论手动还是微信读书同步来源，均置 `reading_notes.deleted_at = NOW()`；日常查询与统计均过滤 `deleted_at IS NULL`；
   - 同事务内**硬删** `reading_note_mindmap_links` 中该 `note_id` 的所有导图挂载记录，避免导图节点残留悬空角标。
4. **删除小节标题（H1/H2）**：
   - 硬删目标标题（删除 H1 时一并硬删其下 H2），不删除笔记本身，仅将关联笔记的 `heading_id` 置回 `''`（退回章顶默认区）。
5. **删除核心概念**：
   - 硬删目标核心概念，不删除笔记本身，仅将关联笔记的 `concept_id` 置回 `''`。

### 8.3 外部笔记同步机制（多导入源通用内核，一期适配微信读书）

1. **平台无关的统一单书同步内核（唯一事实源）**：
   - 领域层通过通用抓取端口 `ExternalNoteFetcher`（按 `source` 路由到对应外部适配器，如一期 `infrastructure/weread`，后续可扩展 Kindle / Readwise / Apple Books 等）获取标准化的 `RawExternalNote` 列表，**同步内核不感知任何具体第三方协议**；
   - 手动同步接口（`POST /api/reading/shelf/books/:bookId/notes/sync`）与定时同步任务（`POST /schedulers/reading/notes/sync`）共用同一套核心单书同步流程 `syncSingleBookNotes(ctx, userID, book, source)`，且共用同一把按 `book_id + source` 粒度的进程内防重入锁（`utils.ExclusiveKeyGate`），避免手动触发与定时任务撞车；
   - 核心步骤：
     1. **适配器拉取与标准化**：按 `source` 调用对应外部适配器拉取本书笔记并转为标准化结构（章节标识 `source_chapter_ref`、章节名、原文、想法、唯一标识 `source_ref_id`、外链）；
     2. **领域层同段合并与类型映射**：
        - 同段划线 + 个人想法 -> 合并为 1 条 `type = 'insight'`（洞见时刻），`content` 为想法正文、`source_quote` 为划线原文（跳过对应纯划线）；
        - 纯划线 -> `type = 'quote'`（金句收藏），`content` 为划线原文；
        - 独立想法 -> `type = 'insight'`，`content` 为想法正文、`source_quote` 为原文摘录；
     3. **目录与二级小节自动落位**：
        - **目录（Folder）落位**：优先按 `source_chapter_ref` 匹配已有目录（目录重命名后不重复建）-> 次选按章节标题 `name`（忽略大小写）匹配 -> 缺失章节名归入该来源默认目录（如微信读书对应「微信读书摘录」）-> 不存在则自动新建目录；
        - **二级小节（Heading，仅 `level = 1`）落位**：当标准化条目携带二级小节标识/标题时，在目标目录下优先按 `(folder_id, source_chapter_ref)` 匹配已有 `level = 1` 小节（重命名后不重复建）-> 次选按同目录 `level = 1` 小节标题（忽略大小写）匹配 -> 不存在则自动新建 `level = 1` 小节；无小节信息时落入章顶默认区（`heading_id = ''`）；
        - **排序与原子写入**：按 `(folder_id, heading_id)` 分别计算当前最大 `sort_order` 追加末尾，单事务内按 `folders -> headings -> notes` 顺序写入；
     4. **增量去重落库**：查询本书该来源全部已有 `source_ref_id`（含 `deleted_at IS NOT NULL` 软删墓碑），仅批量插入新条目（配合 `uk_book_source_ref` 唯一键兜底）；**绝不覆盖本地编辑，绝不复活已删笔记**；若某段纯划线已入库后用户在外部源补写想法，严格遵循只增不改原则，新增对应洞见笔记，不动原有纯划线。
2. **一期适配器：微信读书（`source = 'weread_sync'`）**：
   - 并行调用微信读书网关 `/book/bookmarklist`（划线，参数 `bookId`）与 `/review/list/mine`（个人想法，参数 `bookid`/`count`/`synckey` 游标分页），并结合 `/book/chapterinfo` 全书目录层级（`level`、`chapterIdx`）完成一级目录与二级小节映射：
     - 取全书有效 `level > 0` 的最小值作为一级基准 `rootLevel`（通常为 `1`）；按 `chapterIdx` 升序将 `level == rootLevel` 映射为碎片目录（`source_chapter_ref = "weread:" + topChapterUid`），`level == rootLevel + 1` 映射为目录内 `level = 1` 小节标题（`source_chapter_ref = "weread:" + subChapterUid`），`level >= rootLevel + 2` 向上归并至所属一级目录与二级小节（跳级无二级时落入一级目录章顶；前置无一级父节点时保留自身作为目录）；`location` 保留原始章节名；
     - 同段合并始终基于原始 `(chapterUid, range)`，避免同一一级章节下不同子章节因相同 `range` 误合并；
     - `/book/chapterinfo` 目录树按 `bookId` 写入跨用户共享的 Redis 长缓存（键前缀 `wasteland:reading:weread_chapters:`，默认 TTL 7 天）；命中时免调上游，若笔记中出现缓存缺失的新 `chapterUid` 则自动回源刷新一次缓存；若目录接口异常或无有效 `level` 则自动降级为原始章节落位。
     - `source_ref_id` 分别取 `bookmark:<bookmarkId>` 与 `review:<reviewId>`。
3. **双入口外层边界差异**：
   - **手动同步**：仅校验用户登录态、对应导入源凭据已绑定及书籍归属，**不受**连接器定时开关与书籍完成状态（`shelf_status`）限制；若该书正在同步中返回 `409 READING_NOTES_SYNC_IN_PROGRESS`；
   - **定时任务**：从 `user_configs` 筛选对应导入连接器已开启（一期为 `reading.connector.weread_import`，`enabled = 1`）且账号活跃、已绑定凭据的用户；**仅扫描其 `shelf_status = 'reading'` 的在读书籍**；若某书正被手动同步占用单书锁则静默跳过；任一本遇凭据失效则熔断该用户剩余抓取并计入 `keyInvalidUsers`。
4. **运行参数与调度周期**：
   - 外部 Cron 建议每 **30 分钟或 1 小时** 触发一次 `POST /schedulers/reading/notes/sync`；
   - 默认并发控制：用户级并发 `2`、单用户书籍并发 `2`、单用户同步超时 `45s`。

### 8.4 外部导出与映射机制（通用多平台扩展，一期适配飞书个人知识库）

1. **通用导出映射表（`reading_book_exports`，平台无关）**：
   - 支持同一本书同时导出到多个外部平台（如 `feishu_wiki`、`notion`、`yuque` 等），各自独立维护原地更新映射与导出时间，互不干扰。

| 列名 | 类型 | 约束与默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部代理主键 |
| `book_id` | `VARCHAR(64)` | `NOT NULL` | 关联 `reading_books.book_id` |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | 所属用户业务 ID |
| `provider` | `VARCHAR(32)` | `NOT NULL` | 外部导出平台枚举（如 `feishu_wiki`，后续可扩展 `notion` / `yuque` 等） |
| `target_type` | `VARCHAR(24)` | `NOT NULL` | 导出节点类型：`book_home` / `mindmap` / `note_folder` |
| `target_id` | `VARCHAR(64)` | `NOT NULL DEFAULT ''` | 对应业务 ID（`note_folder` 时填 `folder_id`，其余为空串） |
| `external_id` | `VARCHAR(128)` | `NOT NULL` | 外部平台主标识（如飞书为 `node_token`，Notion 为 `page_id`） |
| `external_url` | `VARCHAR(512)` | `NOT NULL DEFAULT ''` | 外部文档直达链接 |
| `external_meta_json` | `JSON` | `NULL` | 平台特有元数据（如飞书存 `{"spaceId":"...","objToken":"..."}`，由对应适配器强类型解析） |
| `last_exported_at` | `DATETIME(3)` | `NOT NULL` | 最近导出完成时间（UTC） |
| `created_at` | `DATETIME(3)` | `NOT NULL` | 首次导出时间（UTC） |
| `updated_at` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

- **索引**：`UNIQUE KEY uk_book_provider_target (book_id, provider, target_type, target_id)`、`KEY idx_user_book_provider (user_id, book_id, provider)`。
- **通用更新与清理规则**：
  - 重复导出时按 `(book_id, provider, target_type, target_id)` 复用已有外部节点原地覆盖更新（保持文档位置与链接不变，目录重命名时同步更新标题；外部节点已被删则自动重建；Wasteland 已删目录不强删外部旧文档）；
  - 移除书籍时事务内硬删 `reading_book_exports` 中该 `book_id` 的全部映射记录，**不删除外部平台已导出文档**；
  - 触发节奏：一期支持单书阅读页手动触发导出（按 `book_id + provider` 加防重入锁），二期按需在连接器扩展定时自动导出（基于 `updated_at > last_exported_at` 增量刷新）。

2. **一期适配器：飞书个人知识库（`provider = 'feishu_wiki'`）**：
   - **授权与凭据**：采用用户身份 OAuth（`user_access_token` + `refresh_token`，Scope 含 `wiki:wiki`、`docx:document`、`offline_access`），`refresh_token` 经 AES-256-GCM 加密存入现有 `user_credentials`（`provider = 'feishu_wiki'`），支持多用户隔离与自动续期；
   - **保存位置选择**：前端连接器提供「个人知识库与节点选择器」（调用飞书 `wiki/v2/spaces` 与 `wiki/v2/spaces/:space_id/nodes`），选定的 `{ spaceId, spaceName, parentNodeToken, parentNodeTitle }` 存入 `user_configs`（`config_key = 'reading.connector.feishu_export'`）；
   - **导出树结构（真父文档套子文档，1:1 镜像单书阅读页）**：
     - `<选定知识库节点>/<书名>`（父文档节点）：书籍档案 + 阅读目标 Callout 块 + 核心概念列表；
     - `全局思维导图`（子文档节点）：`mind-elixir` 树形 JSON 转为层级缩进大纲；
     - `<碎片目录 1..N>`（子文档节点）：按「章顶默认区 -> 一级标题 -> 二级标题」分组展示碎片笔记。

---

## 九、 后续演进与待讨论事项（Reading Backlog）

1. **笔记体系后续的 AI 对接与能力设计**
   - 待讨论：单书伴读笔记（金句、疑问、洞见、核心概念、目录大纲、思维导图）后续如何与 AI 深度结合，包括交互场景（如自动提炼概念、碎片归类与连线、基于阅读目标的追问/费曼检验、跨书知识关联与检索等）、数据建模（原文/笔记切片、向量化或结构化摘要）以及模型调用的成本与异步化边界。
