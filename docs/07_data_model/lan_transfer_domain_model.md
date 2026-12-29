# 局域网互传（LAN Transfer）领域模型与架构规范

本文档定义 Wasteland **局域网互传**域（`lantransfer`）的领域实体、房间生命周期、分层鉴权边界与纯内存信令中心设计。对外 HTTP/WebSocket 契约与 WebRTC DataChannel 协议见 [lan_transfer_api.md](../08_api_specification/lan_transfer_api.md)。

---

## 一、 核心架构与权限原则

1. **控制面在云端，数据面在局域网**：
   - 后端仅承载轻量房间管理与 WebSocket 信令服务（设备发现、房间校验、SDP/ICE 转发），**不经手任何文件或文本内容**。
   - 实际文件流与文本/剪贴板消息通过浏览器端 WebRTC `RTCDataChannel` 点对点直传，不消耗云服务器带宽。
2. **分层鉴权与强局域网约束：创建需登录，加入免登录但强制同局域网**：
   - **创建与解散房间（强制登录）**：必须通过现有 `middleware.Session` 登录校验；创建房间时服务端记录房主信息与房主真实出口公网 IP（`CreatorIP`），防止公网陌生人滥用信令资源。
   - **同局域网扫码/凭码加入（免登录 + 强 IP 校验）**：无论加入方是否登录，服务端**一律强制校验** `clientIP == room.CreatorIP`，仅允许同一局域网下的设备扫码或输入 6 位房间码加入；跨网段请求直接拒绝（`403 LAN_TRANSFER_LAN_ONLY`），不对外暴露公共房间列表。
   - **纯局域网直连，文件绝不经过服务器**：后端不提供任何文件中转接口，前端 WebRTC 配置 `iceServers: []`（不配置 STUN/TURN），仅通过局域网 Host/mDNS 候选建立点对点连接；WebSocket 仅允许文本信令帧并拒绝二进制帧。
   - 所有 WebSocket 连接均叠加同源 `Origin` 校验，防范跨站 WebSocket 劫持（CSWSH）。
3. **无持久化、纯内存单实例**：
   - 依托项目当前单实例部署形态，房间与在线连接状态完全维护在 Go 进程内存中，**不新增 MySQL 表结构，不占用 Redis 键空间**。

---

## 二、 领域边界与分层职责

遵循 [DDD 后端编程指南](../../.agents/rules/ddd.md) 单向依赖约束：

- **驱动层（`backend/src/api/lantransfer`）**：
  - 暴露房间管理 HTTP 接口（`POST /api/lan-transfer/rooms`、`DELETE /api/lan-transfer/rooms/:code`）与信令接口（`GET /api/lan-transfer/ws`）；
  - 提取可选/强制会话上下文（`UserID`、`DisplayName`、`AvatarURL`）与客户端真实公网 IP，校验 WebSocket `Origin` 同源性；
  - 管理单连接的 WebSocket 读写循环、Ping/Pong 心跳与出站队列，仅调用 `application/lantransfer.Service`。
- **应用层（`backend/src/application/lantransfer`）**：
  - 仅依赖 `domain/lantransfer.DomainService` 与通用错误契约（`apperr`）；
  - 编排房间创建/解散、设备加入/离开、以及点对点信令转发。
- **领域层（`backend/src/domain/lantransfer`）**：
  - 定义 `Room`、`Peer`、`DeviceType`、`SignalEnvelope` 等领域实体与值对象；
  - 在 `port.go` 中收拢 `PeerConn`（连接推送端口）、`Hub`（内存房间仓储端口）与 `DomainService`（领域服务接口）；
  - 实现 6 位房间码生成与校验、同局域网免登录准入判定、房主解散权限校验、信令目标同房校验等纯业务规则。
- **基础设施层（`backend/src/infrastructure/lantransfer`）**：
  - 实现并发安全（`sync.RWMutex`）的纯内存 `MemoryHub`，维护 `roomCode -> RoomEntry` 与 `peerID -> PeerEntry` 索引，并提供空闲房间定时清理。

---

## 三、 领域实体与值对象

### 3.1 设备类型枚举 `DeviceType`

| 枚举值 | 说明 |
| :--- | :--- |
| `desktop` | 桌面浏览器（macOS / Windows / Linux） |
| `mobile` | 移动手机浏览器（iOS / Android） |
| `tablet` | 平板浏览器 |

### 3.2 房间实体 `Room`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `Code` | `string` | 是 | 6 位唯一房间码（大写字母与数字，生成时剔除 `0/O/1/I`） |
| `CreatorUserID` | `string` | 是 | 房主用户 ID（必须为已登录用户） |
| `CreatorName` | `string` | 是 | 房主展示名称（用于房内展示） |
| `CreatorIP` | `string` | 是 | 创建房间时房主的真实出口公网 IP（归一化后存储） |
| `CreatedAt` | `time.Time` | 是 | 创建时间（UTC） |
| `LastActiveAt` | `time.Time` | 是 | 最近活跃时间（成员加入/离开、转发信令、或收到前端 `activity` 续命帧时刷新） |

### 3.3 在线设备实体 `Peer`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `string` | 是 | 服务端生成的单连接唯一标识（随机 16 字节 hex，32 字符） |
| `RoomCode` | `string` | 是 | 当前加入的 6 位房间码 |
| `UserID` | `string` | 否 | 已登录用户的 `UserID`；免登录局域网访客为空字符串 |
| `IsGuest` | `bool` | 是 | 是否为局域网免登录访客 |
| `IsHost` | `bool` | 是 | 是否为当前房间创建者（`UserID != "" && UserID == room.CreatorUserID`） |
| `DisplayName` | `string` | 是 | 展示名称（已登录优先取账号昵称；访客取前端传入昵称或回退 `"局域网访客"`） |
| `AvatarURL` | `string` | 否 | 登录账号头像 URL（访客为空） |
| `DeviceLabel` | `string` | 否 | 前端上报的设备简名（如 `Chrome · macOS`，截断至 40 字符） |
| `DeviceType` | `DeviceType` | 是 | 设备类型（`desktop` / `mobile` / `tablet`，默认 `desktop`） |
| `JoinedAt` | `time.Time` | 是 | 连接加入时间（UTC） |

### 3.4 信令转发载荷 `SignalEnvelope`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `FromPeerID` | `string` | 是 | 发送方连接 ID（由服务端强制覆写，防止伪造） |
| `ToPeerID` | `string` | 是 | 目标方连接 ID（必须与发送方处于同一房间，否则拒绝转发） |
| `SignalType` | `string` | 是 | 枚举：`offer` / `answer` / `ice-candidate` |
| `Payload` | `json.RawMessage` | 是 | WebRTC 原生 SDP 或 ICE Candidate 对象，服务端透传不解析 |

---

## 四、 核心业务规则与安全约束

1. **房间准入规则（强同局域网校验）**：
   - 目标房间必须存在，否则拒绝加入（`LAN_TRANSFER_ROOM_NOT_FOUND`）；
   - **无论接入方是否登录**，必须满足 `clientIP == room.CreatorIP`（同一局域网出口 IP），否则一律拒绝接入（`LAN_TRANSFER_LAN_ONLY`）；
   - 满足同局域网条件时：已登录用户以登录身份（`isGuest: false`）加入，未登录用户以局域网访客（`isGuest: true`）免登录加入。
2. **房间生命周期与三层自动回收机制**：
   - 单个已登录用户同时最多持有 `3` 个活跃房间，防止资源滥用；
   - **房主主动解散**：房主可随时解散房间，服务端向房内所有在线成员广播 `room-closed`（`reason: "host_closed"`）并关闭连接，立即释放房间；
   - **第一层（空房超时回收）**：创建后 `5 分钟` 内始终无人接入的空房间自动清理；房间内所有成员离线后保留 `10 分钟` 宽限期（便于刷新重连），超时无人重连则自动回收；
   - **第二层（挂机不活跃自动退出）**：后端后台巡检协程每 `1 分钟` 扫描一次活跃房间；若某房间虽仍有 WebSocket 连接，但距离 `LastActiveAt` 已超过 **`30 分钟`**（无新成员、无信令转发且无前端 `activity` 业务活跃续命），服务端主动向房内所有成员广播 `room-closed`（`reason: "inactive_timeout"`），随后关闭连接并回收房间；
   - **第三层（硬性最大存活上限）**：单个房间绝对最大存活时长为 **`6 小时`**（Hard TTL），到期强制广播 `room-closed`（`reason: "max_lifetime_reached"`）并关闭清理，兜底防止内存泄漏。
3. **同房隔离与容量保护**：
   - 信令转发必须校验 `FromPeerID` 与 `ToPeerID` 处于同一个 `RoomCode`；
   - 单房间在线设备上限 `16` 台，单条 WebSocket 消息上限 `64KB`，出站缓冲通道容量 `64` 条（慢连接主动断开）。
4. **心跳保活与僵尸清理**：
   - 服务端每 `25s` 发送一次 WebSocket Ping，读超时 `60s`；超时或断连时保证从 `Hub` 注销并广播 `peer-left`。
5. **信任代理配置（`app.trusted_proxies`）**：
   - `AppConfig` 新增 `TrustedProxies []string`（YAML 字段 `trusted_proxies`），线上通过宝塔 Nginx 本机反代时配置为 `["127.0.0.1"]`，确保 `c.ClientIP()` 正确解析 Nginx 透传的真实公网 IP。
