# 局域网互传（LAN Transfer）领域模型与架构规范

本文档定义 Wasteland **局域网互传**域（`lantransfer`）的领域实体、房间分组模型、纯内存信令中心设计及分层职责。对外 WebSocket 信令协议与 WebRTC DataChannel 通信契约见 [lan_transfer_api.md](../08_api_specification/lan_transfer_api.md)。

---

## 一、 核心架构原则

1. **控制面在云端，数据面在局域网**：
   - 后端仅承载轻量 WebSocket 信令服务（设备发现、房间管理、SDP/ICE 转发），**不经手任何文件或文本内容**。
   - 实际文件流与文本/剪贴板消息通过浏览器端 WebRTC `RTCDataChannel` 在局域网内点对点直传，不消耗云服务器带宽。
2. **强制登录鉴权**：
   - `GET /api/lan-transfer/ws` 不加入公开白名单，复用项目统一的 `middleware.Session` Cookie 鉴权；未登录请求在 HTTP 握手阶段直接返回 `401`。
   - 叠加 WebSocket 同源 `Origin` 校验，防范跨站 WebSocket 劫持（CSWSH）。
3. **无持久化、纯内存单实例**：
   - 依托项目当前单实例部署形态，房间与在线连接状态完全维护在 Go 进程内存中，**不新增 MySQL 表结构，不占用 Redis 键空间**。

---

## 二、 领域边界与分层职责

遵循 [DDD 后端编程指南](../../.agents/rules/ddd.md) 单向依赖约束：

- **驱动层（`backend/src/api/lantransfer`）**：
  - 暴露 `GET /api/lan-transfer/ws` 路由；
  - 校验 WebSocket `Origin` 同源性，提取会话上下文（`UserID`、`DisplayName`、`AvatarURL`）与客户端真实公网 IP；
  - 管理单连接的 WebSocket 读写循环、Ping/Pong 心跳与出站发送队列，仅调用 `application/lantransfer.Service`。
- **应用层（`backend/src/application/lantransfer`）**：
  - 仅依赖 `domain/lantransfer.DomainService` 与通用错误契约（`apperr`）；
  - 编排设备注册上线、离开清理、默认局域网房与配对码房切换、以及点对点信令转发。
- **领域层（`backend/src/domain/lantransfer`）**：
  - 定义 `Peer`、`RoomKey`、`RoomMode`、`DeviceType`、`SignalEnvelope` 等领域实体与值对象；
  - 在 `port.go` 中收拢 `PeerConn`（连接推送端口）、`Hub`（内存房间仓储端口）与 `DomainService`（领域服务接口）；
  - 实现房间键归一化（`lan:<ip>` / `code:<6位码>`）、配对码校验与生成、信令目标同房校验等纯业务规则。
- **基础设施层（`backend/src/infrastructure/lantransfer`）**：
  - 实现并发安全（`sync.RWMutex`）的纯内存 `MemoryHub`，负责维护 `peerID -> PeerEntry` 与 `roomKey -> map[peerID]struct{}` 双索引。

---

## 三、 领域实体与值对象

### 3.1 设备类型枚举 `DeviceType`

| 枚举值 | 说明 |
| :--- | :--- |
| `desktop` | 桌面浏览器（macOS / Windows / Linux） |
| `mobile` | 移动手机浏览器（iOS / Android） |
| `tablet` | 平板浏览器 |

### 3.2 房间模式枚举 `RoomMode`

| 枚举值 | 房间键格式 | 说明 |
| :--- | :--- | :--- |
| `lan` | `lan:<normalizedIP>` | 默认局域网房，按客户端真实出口公网 IP 自动归组 |
| `code` | `code:<6位大写字母数字>` | 配对码私有房，用于 IPv4/IPv6 双栈、代理/VPN 或跨网段兜底 |

配对码校验规则：去除首尾空白并转大写后，长度固定为 6 位，仅允许字符集 `A-Z`、`0-9`（服务端自动生成时剔除易混淆字符 `0/O/1/I`）。

### 3.3 在线设备实体 `Peer`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `string` | 是 | 服务端生成的单连接唯一标识（随机 16 字节 hex，32 字符） |
| `UserID` | `int64` | 是 | 当前登录用户 ID（来自 `SessionContext`） |
| `DisplayName` | `string` | 是 | 展示名称（优先取登录账号 `DisplayName`，为空时回退 `"设备"`） |
| `AvatarURL` | `string` | 否 | 登录账号头像 URL |
| `DeviceLabel` | `string` | 否 | 前端上报的设备简名（如 `Chrome · macOS`，截断至 40 字符） |
| `DeviceType` | `DeviceType` | 是 | 设备类型（`desktop` / `mobile` / `tablet`，默认 `desktop`） |
| `RoomKey` | `string` | 是 | 当前所在房间键（`lan:<ip>` 或 `code:<CODE>`） |
| `RoomMode` | `RoomMode` | 是 | 当前房间模式（`lan` / `code`） |
| `RoomCode` | `string` | 否 | 当 `RoomMode == "code"` 时返回 6 位配对码，否则为空 |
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

1. **同房隔离**：信令转发时，领域服务必须校验 `FromPeerID` 与 `ToPeerID` 当前处于同一个 `RoomKey`，禁止跨房间探测或发送信令。
2. **房间切换原子性**：客户端从 `lan` 房切换到 `code` 房（或切回 `lan` 房）时，服务端在锁内原子移除旧房索引并写入新房索引，随后向旧房发送 `peer-left`，向新房发送 `peer-joined`，向当前客户端下发新的 `welcome` 快照。
3. **连接容量与单消息保护**：
   - 单条 WebSocket 信令消息读取上限 `64KB`（SDP 与 ICE 远小于此值），防止恶意大包耗尽内存。
   - 每个连接的出站缓冲通道容量固定（`64` 条），若消费积压导致写入阻塞，主动断开慢连接，避免拖垮同房广播。
4. **心跳保活与僵尸清理**：
   - 服务端每 `25s` 发送一次 WebSocket Ping，读超时 `60s`；超时或断连时通过 `defer` 保证从 `Hub` 彻底注销并广播 `peer-left`。
5. **信任代理配置（`app.trusted_proxies`）**：
   - `AppConfig` 新增 `TrustedProxies []string`（YAML 字段 `trusted_proxies`），默认为空（等价原 `SetTrustedProxies(nil)`）；线上通过宝塔 Nginx 本机反代时配置为 `["127.0.0.1"]`，确保 `c.ClientIP()` 正确解析 Nginx 透传的真实公网 IP。
