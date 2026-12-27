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
  - `shelf_service.go`：编排 `domain/user.DomainService`、`domain/reading/book.ShelfDomainService`、`domain/reading/book.WeReadShelfFetcher` 与 `domain/reading/book.WeReadBookProgressFetcher`，提供微信读书个人书架选书搜索（含短缓存与防并发刷新）、书籍入架、双状态切换、标签关联、硬删除移除及自定义标签管理；
  - `progress_service.go`：编排 `domain/user.DomainService`、`domain/reading/book.ProgressDomainService`、`domain/reading/book.ShelfDomainService` 与 `domain/reading/book.WeReadBookProgressFetcher`，提供基于 `reading_books` 的首页在读进度只读查询，以及定时拉取微信读书单书进度回写 `reading_books` 与同步元信息的能力。
- **领域层（`backend/src/domain/reading` 及其子领域）**：
  - **`backend/src/domain/reading`（阅读榜单根包，保持不动）**：
    - `rank_entity.go` / `rank_service.go`：阅读榜单实体、值对象、变化信号计算、变更感知基准滚动及 `RankSnapshotStore` 仓储封装；
    - `port.go`：仅保留阅读榜单端口（`RankSourceFetcher`、`RankSnapshotStore`、`RankDomainService`）；
    - `errors.go`：仅保留阅读榜单哨兵错误（`ErrRankSnapshotNotFound`、`ErrInvalidRankSnapshot`、`ErrEmptyRankSnapshot`）。
  - **`backend/src/domain/reading/book`（书籍子领域）**：
    - `shelf_entity.go` / `shelf_service.go`：书架实体（`BookSource`、`BookStatus`、`ShelfBook`、`ShelfTag`、`WeReadBookCandidate`、`RawShelfBook`、`RawShelfBooks`）内聚不变式、双状态切换规则 A、选书过滤排序行为，领域服务封装 `WeReadShelfCacheStore` 短缓存与 `ShelfRepository` 持久层访问；
    - `progress_entity.go` / `progress_service.go`：从原根包迁移的个人阅读进度实体（`ProgressSyncStatus`、`RawBookProgress`、`ProgressSyncMeta`、`ProgressItem`）与同步元信息仓储（`ProgressSyncMetaStore`）封装；
    - `port.go`：统一收拢书籍子领域全部仓储、缓存、外部抓取与领域服务接口；
    - `errors.go`：统一收拢书籍子领域全部哨兵错误（原进度相关错误一并迁移至此）。
  - **`backend/src/domain/reading/note`（笔记子领域，预留）**：
    - 承载后续单书伴读的核心概念、子目录、一二级标题、局部碎片笔记、全局思维导图及外部笔记同步等领域模型与端口。
- **基础设施层**：
  - `backend/src/infrastructure/weread`：封装微信读书公开榜单抓取（实现 `domain/reading.RankSourceFetcher`）与共享官方 Agent Gateway 客户端（统一维护 `/shelf/sync` 与 `/book/getprogress` 适配器，实现 `domain/reading/book` 抓取端口）；
  - `backend/src/infrastructure/mysql/reading_shelf_repository.go`：基于 MySQL 实现 `domain/reading/book.ShelfRepository`（显式事务边界保证关联清理与硬删除原子性）；
  - `backend/src/infrastructure/redis/`：提供阅读榜单快照（`reading_rank_store.go`，实现 `domain/reading.RankSnapshotStore`）、微信读书个人书架短缓存（`reading_weread_shelf_cache.go`，实现 `domain/reading/book.WeReadShelfCacheStore`）与个人进度同步元信息（`reading_progress_store.go`，实现 `domain/reading/book.ProgressSyncMetaStore`）仓储适配器。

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

> 随着个人书架（`reading_books`）落地，个人阅读进度的唯一事实源收口为 MySQL `reading_books` 表，不再依赖定时全量拉取 `/shelf/sync` 猜测候选书。

### 6.1 领域实体与状态模型

归属位置：`backend/src/domain/reading/book/progress_entity.go`（由原 `domain/reading` 根包迁移至 `book` 子领域）。

1. **同步状态枚举 `ProgressSyncStatus`**：
   - `ok`：最近一次定时同步成功。
   - `key_invalid`：最近一次定时同步时微信读书官方网关明确拒绝了该用户的 API Key（HTTP `401`/`403` 或 `errcode` `-2010`/`-2012`/`-2013`），供首页与书架前端温和提示重新绑定。
2. **原始单书进度 `RawBookProgress`**（来自 `/book/getprogress`）：
   - `BookID`（微信读书原始 `bookId`）、`Progress`（`0..100` 整数）、`UpdateTime`（UTC）、`ReadingSeconds`（累计阅读秒数，不落库）；内聚 `LatestReadAt(fallback)` 与 `IsFinished()`（`Progress >= 100`）行为。
3. **个人进度同步元信息 `ProgressSyncMeta`**（持久化于 Redis）：
   - `UserID`、`Status`（`ok` / `key_invalid`）、`UpdatedAt`（UTC）；内聚 `NewKeyInvalidSyncMeta(userID, now)` 与 `IsKeyInvalid()`。
4. **首页在读进度条目 `ProgressItem`**（由 `ShelfBook` 投影构建）：
   - `BookID`（Wasteland 书架业务 ID）、`SourceBookID`（微信读书原始 `bookId`）、`Title`、`Author`、`Progress`（`0..100`）、`LastReadAt`（UTC，Unix 零点代表尚未翻开）、`URL`。

### 6.2 查询与定时同步规则

1. **首页只读查询（`GET /api/reading/progress`）**：
   - 经 `middleware.Session` 与 `middleware.RequireWeReadBinding` 校验通过后，先读取 Redis 中的 `ProgressSyncMeta`：若处于 `key_invalid` 状态，直接返回 `400 READING_WEREAD_KEY_INVALID`；
   - 从 MySQL `reading_books` 查询当前用户 `shelf_status = 'reading'` 的书籍，按 `last_read_at DESC, created_at DESC` 排序，最多返回 `MaxItems` 本（默认 `5` 本）；
   - `updatedAt` 取 Redis 同步元信息的 `UpdatedAt`（若用户尚无定时同步记录，可省略）。
2. **定时进度刷新（`POST /schedulers/reading/progress/refresh`）**：
   - 查出目标活跃且已绑定微信读书密钥的用户；
   - 从 `reading_books` 读取该用户全部 `shelf_status = 'reading'` 的书籍；若该用户书架暂无在读书籍，直接记录 `Status = ok` 的 `ProgressSyncMeta`（不穿透微信读书网关）；
   - 对每本在读书籍按小并发（默认 `BookConcurrency = 3`）调用 `/book/getprogress`：
     - 拉取成功：计算较新的 `last_read_at`（若已有值与新值均为零则保持 Unix 零点），根据 `progress >= 100`（或保持已有 `finished`）推导 `weread_status`，回写更新 `reading_books` 的 `progress`、`last_read_at`、`weread_status`（**严禁自动修改 `shelf_status`**）；
     - 任一本收到明确鉴权拒绝错误（`ErrProgressWeReadKeyRejected`）：中止该用户剩余抓取，写入 `Status = key_invalid` 的 `ProgressSyncMeta`；
     - 遇到网络超时、HTTP `429`/`5xx` 等临时故障：保留 `reading_books` 原值与旧同步元信息，并在统计中计入 `failedUsers`。

### 6.3 外部信源映射（微信读书官方 Agent Gateway）

统一通过 `POST <weread.gateway_url>`（默认 `https://i.weread.qq.com/api/agent/gateway`，携带 `Authorization: Bearer <apiKey>` 与 `skill_version`，禁止 3xx 重定向）：
- **`/book/getprogress`**：传入平铺参数 `bookId` 与 `skill_version`，读取 `book.progress`、`book.updateTime`。

### 6.4 容错与单用户隔离规则

1. **全量刷新用户级隔离**：某用户同步失败不影响其他用户；全量刷新使用进程内非阻塞互斥防并发重入，定向刷新按 `user_id` 粒度防并发重入（冲突返回 `409 READING_PROGRESS_REFRESH_IN_PROGRESS`）。
2. **密钥失效显式落盘**：收到明确鉴权拒绝错误时，写入 `Status = key_invalid` 的同步元信息并续期 `SnapshotTTL`，使前端尽快感知并引导重新绑定。
3. **上游临时故障保护**：临时网络或上游异常绝不覆盖既有进度与状态。

### 6.5 Redis 同步元信息存储与运行时配置

个人进度同步元信息存储于 Redis（默认前缀 `wasteland:reading:progress:`）：

| Key | Value 格式 | 默认 TTL | 用途 |
| :--- | :--- | :--- | :--- |
| `<prefix><user_id>` | `ProgressSyncMeta` JSON（含 `userId`、`status`、`updatedAt`） | `72h` | 记录用户最近一次进度同步状态与时间，用于首页感知密钥失效与同步时间 |

#### 共享微信读书网关配置与进度配置（`config.yaml`）

- 微信读书官方 Agent Gateway 配置为顶层共享节点 `weread`（环境变量前缀 `WEREAD_*`），同时服务 `user` 域凭据校验与 `reading` 域书架搜索/进度抓取（向下兼容读取 `USER_WEREAD_*` 环境变量）：

| YAML 路径 | 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `weread.gateway_url` | `WEREAD_GATEWAY_URL` | `https://i.weread.qq.com/api/agent/gateway` | 微信读书官方 Agent Gateway 地址 |
| `weread.skill_version` | `WEREAD_SKILL_VERSION` | `1.0.6` | 网关请求必需的 `skill_version` 字段 |
| `weread.http_timeout` | `WEREAD_HTTP_TIMEOUT` | `5s` | 单次网关 HTTP 请求超时 |
| `reading.progress.max_items` | `READING_PROGRESS_MAX_ITEMS` | `5` | 首页对外展示的最大在读书籍数 |
| `reading.progress.snapshot_ttl` | `READING_PROGRESS_SNAPSHOT_TTL` | `72h` | Redis 用户进度同步元信息过期时间 |
| `reading.progress.key_prefix` | `READING_PROGRESS_KEY_PREFIX` | `wasteland:reading:progress:` | Redis 用户进度同步元信息 Key 前缀 |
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
3. **双状态模型与规则 A（强校验）**：
   - 每本入架书籍同时维护两个状态字段：
     - `WeReadStatus`（`BookStatus`）：微信读书侧阅读状态。入架时若 `/shelf/sync` 中 `finishReading == 1` 或单书 `/book/getprogress` 返回 `progress >= 100` 则为 `finished`，否则为 `reading`；后续由定时同步自动更新。
     - `ShelfStatus`（`BookStatus`）：用户在 Wasteland 书架上的伴读状态。入架时默认固定为 `reading`；定时同步**绝不自动修改** `ShelfStatus`。
   - **规则 A 切换校验**：
     - 用户手动将 `ShelfStatus` 切换为 `finished` 时，领域实体方法强校验 `WeReadStatus == finished`；若微信读书尚未读完，拒绝切换并返回领域哨兵错误 `ErrBookWeReadNotFinished`。
     - 允许用户将 `ShelfStatus` 从 `finished` 切回 `reading`。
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
   - 核心字段：`ID`（自增代理主键）、`BookID`（Snowflake 业务唯一 ID）、`UserID`、`Source`（`weread`）、`SourceBookID`、`Title`、`Author`、`Cover`、`Genre`、`URL`、`ReadingGoal`（必填，去首尾空白后长度 `1..500` 字符）、`Progress`（`0..100`）、`LastReadAt`（UTC，默认 Unix 零点 `1970-01-01T00:00:00Z`）、`WeReadStatus`、`ShelfStatus`、`Tags`（`[]ShelfTag`）、`CreatedAt`、`UpdatedAt`。
7. **自定义标签实体 `ShelfTag`**：
   - 核心字段：`ID`、`TagID`（Snowflake 业务唯一 ID）、`UserID`、`Name`（去首尾空白后长度 `1..24` 字符，同用户下唯一）、`BookCount`（查询视图聚合字段）、`CreatedAt`、`UpdatedAt`。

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
   - 初始状态：`weread_status` 在 `finishReading || progress >= 100` 时为 `finished`（否则 `reading`），`shelf_status` 固定初始化为 `reading`。
3. **硬删除与事务边界**：
   - **移除书籍**：在数据库事务内先删除 `reading_book_tags` 中该书的关联记录，再硬删除 `reading_books` 记录（将来重加同一本微信读书书籍无唯一索引冲突）；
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
| `weread_status` | `VARCHAR(16)` | `NOT NULL DEFAULT 'reading'` | 微信读书侧状态（`reading` / `finished`） |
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

### 7.4 Redis 短缓存与运行时配置

| Key | Value 格式 | 默认 TTL | 用途 |
| :--- | :--- | :--- | :--- |
| `<prefix><user_id>` | `RawShelfBooks` JSON（已过滤私密书与有声书） | `5m` | 微信读书个人书架选书短缓存，避免频繁穿透 `/shelf/sync` |

| YAML 路径 | 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `reading.shelf.weread_cache_ttl` | `READING_SHELF_WEREAD_CACHE_TTL` | `5m` | 微信读书个人书架选书短缓存过期时间 |
| `reading.shelf.weread_cache_key_prefix` | `READING_SHELF_WEREAD_CACHE_KEY_PREFIX` | `wasteland:reading:weread_shelf:` | 微信读书个人书架短缓存 Redis Key 前缀 |

### 7.5 领域端口汇总

- **`backend/src/domain/reading/port.go`（阅读榜单根包，保持不动）**：
  - 仅保留 `RankSourceFetcher`、`RankSnapshotStore`、`RankDomainService`。
- **`backend/src/domain/reading/book/port.go`（书籍子领域）**：

| 端口接口 | 归属职责 | 实现位置 |
| :--- | :--- | :--- |
| `WeReadShelfFetcher` | 调用微信读书 `/shelf/sync` 拉取清洗后的个人电子书列表 | `infrastructure/weread` |
| `WeReadBookProgressFetcher` | 调用微信读书 `/book/getprogress` 拉取单书精确进度与阅读时间 | `infrastructure/weread` |
| `WeReadShelfCacheStore` | 按用户读写/失效微信读书书架短缓存 | `infrastructure/redis` |
| `ShelfRepository` | 书架书籍、标签及多对多关联的持久化与事务操作 | `infrastructure/mysql` |
| `ShelfDomainService` | 收口书架实体不变式、双状态规则 A、短缓存与书架仓储访问 | `domain/reading/book` |
| `ProgressSyncMetaStore` | 按用户读写/删除进度同步元信息（`ok` / `key_invalid`） | `infrastructure/redis` |
| `ProgressDomainService` | 收口进度同步元信息仓储访问与首页在读条目投影 | `domain/reading/book` |

- **`backend/src/domain/reading/note/`（笔记子领域，预留）**：
  - 后续单书伴读（核心概念、子目录、局部碎片笔记、全局思维导图、外部笔记同步）领域实体与端口统一落位于此。
