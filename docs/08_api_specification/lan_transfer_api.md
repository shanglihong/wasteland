# 局域网互传（LAN Transfer）API 与通信协议规范

本文档定义 Wasteland **局域网互传**域（`lantransfer`）的 HTTP 房间接口、WebSocket 信令协议、WebRTC `RTCDataChannel` 文件与文本传输协议，以及 Nginx 反向代理配置约定。底层领域模型见 [lan_transfer_domain_model.md](../07_data_model/lan_transfer_domain_model.md)。

---

## 一、 路由与鉴权矩阵

前端路由统一为 `/lan-transfer`（导航与页面标题统一展示中文 **“局域网互传”**；支持 `/lan-transfer?room=XXXXXX` 扫码或链接直达）。

| 接口 | 鉴权策略 | 说明 |
| :--- | :--- | :--- |
| `GET /api/lan-transfer/rooms/mine` | **强制登录** | 查询当前登录用户已创建的活跃房间（无则返回 `room: null`） |
| `POST /api/lan-transfer/rooms` | **强制登录** | 创建新房间并绑定当前公网 IP，返回 6 位房间码（单用户限 1 个） |
| `DELETE /api/lan-transfer/rooms/:code` | **强制登录（仅房主）** | 房主主动解散房间，断开房内全部连接 |
| `GET /api/lan-transfer/ws?room=<CODE>` | **免登录 + 强制同局域网校验** | 凭 6 位房间码（手输或扫码）建立 WebSocket 信令连接，强制校验与房主同公网 IP 且同源 `Origin` |

---

## 二、 房间管理 HTTP API

成功响应统一为 `{ "code": "OK", "data": ... }`，失败响应为 `{ "code": "<ERROR_CODE>", "message": "<中文提示>" }`。

### 2.1 查询当前用户已创建的活跃房间

- **Endpoint**：`GET /api/lan-transfer/rooms/mine`
- **鉴权**：强制登录（未登录返回 `401 AUTH_UNAUTHORIZED`）

#### 成功响应（`200 OK`）
```json
{
  "code": "OK",
  "data": {
    "room": {
      "code": "A7K9M2",
      "creatorName": "张三",
      "peerCount": 1,
      "createdAt": "2026-12-29T01:40:00Z"
    }
  }
}
```
若当前用户尚无活跃房间，`data.room` 为 `null`。

### 2.2 创建房间

- **Endpoint**：`POST /api/lan-transfer/rooms`
- **鉴权**：强制登录（未登录返回 `401 AUTH_UNAUTHORIZED`）
- **请求体**：空

#### 成功响应（`200 OK`）
```json
{
  "code": "OK",
  "data": {
    "code": "A7K9M2",
    "creatorName": "张三",
    "createdAt": "2026-12-29T01:40:00Z"
  }
}
```

### 2.2 解散房间

- **Endpoint**：`DELETE /api/lan-transfer/rooms/:code`
- **鉴权**：强制登录，且当前登录用户必须是该房间创建者（否则返回 `403 LAN_TRANSFER_FORBIDDEN`）

#### 成功响应（`200 OK`）
```json
{
  "code": "OK",
  "data": {
    "code": "A7K9M2",
    "closed": true
  }
}
```

---

## 三、 WebSocket 信令接入约定

### 3.1 连接端点与准入校验

- **Endpoint**：`GET /api/lan-transfer/ws`（线上 `wss://<domain>/api/lan-transfer/ws`）
- **Query 参数**：
  - `room`：**必填**，6 位房间码。
  - `displayName`：可选，免登录访客自定义昵称（最长 24 字符；已登录用户忽略该参数，强制使用账号昵称）。
  - `deviceLabel`：可选，设备简名（如 `Safari · iOS`，最长 40 字符）。
  - `deviceType`：可选，枚举 `desktop` / `mobile` / `tablet`，默认 `desktop`。
- **同源校验**：校验 `Origin` 与 `Host` 一致（`debug` 模式额外放行 `localhost` / `127.0.0.1`），否则返回 `403`。
- **准入判定**：
  - 房间不存在 -> 返回 `404 LAN_TRANSFER_ROOM_NOT_FOUND`；
  - **强同局域网校验**：无论是否登录，若 `clientIP != room.CreatorIP` -> 一律返回 `403 LAN_TRANSFER_LAN_ONLY`（提示“当前设备与房主不在同一局域网，无法加入房间”）；
  - 校验通过后解析可选 `wasteland_session` Cookie：已登录以账号身份（`isGuest: false`）准入，未登录以局域网访客（`isGuest: true`）准入。
- **帧类型限制**：WebSocket 仅接受文本 JSON 信令帧（单帧上限 `64KB`），收到二进制帧直接关闭连接，从协议层杜绝文件流进入服务器。

### 3.2 信令消息封装格式

#### 服务端 -> 客户端（Server Events）

1. **`welcome`**（建连成功后立即下发）
```json
{
  "type": "welcome",
  "self": {
    "id": "a1b2c3d4e5f6...",
    "isGuest": true,
    "isHost": false,
    "displayName": "局域网访客",
    "avatarUrl": "",
    "deviceLabel": "Safari · iOS",
    "deviceType": "mobile",
    "joinedAt": "2026-12-29T01:41:00Z"
  },
  "room": {
    "code": "A7K9M2",
    "creatorName": "张三",
    "createdAt": "2026-12-29T01:40:00Z"
  },
  "peers": [
    {
      "id": "9f8e7d6c5b4a...",
      "userId": "10001",
      "isGuest": false,
      "isHost": true,
      "displayName": "张三",
      "avatarUrl": "https://...",
      "deviceLabel": "Chrome · macOS",
      "deviceType": "desktop",
      "joinedAt": "2026-12-29T01:40:02Z"
    }
  ]
}
```

2. **`peer-joined`**（同房有新设备加入）
```json
{
  "type": "peer-joined",
  "peer": {
    "id": "a1b2c3d4e5f6...",
    "isGuest": true,
    "isHost": false,
    "displayName": "局域网访客",
    "deviceLabel": "Safari · iOS",
    "deviceType": "mobile",
    "joinedAt": "2026-12-29T01:41:00Z"
  }
}
```

3. **`peer-left`**（同房有设备离开）
```json
{
  "type": "peer-left",
  "peerId": "a1b2c3d4e5f6..."
}
```

4. **`room-closed`**（房主主动解散、房间长时间不活跃超时或达到最大存活时长时广播给所有成员，随后服务端关闭连接）
```json
{
  "type": "room-closed",
  "code": "A7K9M2",
  "reason": "host_closed"
}
```
`reason` 枚举值：
- `host_closed`：房主主动解散房间；
- `inactive_timeout`：房间超过 30 分钟无任何传输或操作，服务端自动关闭；
- `max_lifetime_reached`：房间达到 6 小时最大存活时长，服务端自动关闭。

5. **`signal`**（点对点转发 WebRTC 信令）
```json
{
  "type": "signal",
  "fromPeerId": "a1b2c3d4e5f6...",
  "signalType": "offer",
  "payload": { "type": "offer", "sdp": "..." }
}
```

6. **`error`**（目标设备已离线或信令格式异常等非致命错误）
```json
{
  "type": "error",
  "code": "LAN_TRANSFER_PEER_NOT_FOUND",
  "message": "目标设备已离线或不在当前房间"
}
```

#### 客户端 -> 服务端（Client Commands）

1. **`signal`**（向同房指定设备转发 SDP / ICE）
```json
{
  "type": "signal",
  "toPeerId": "9f8e7d6c5b4a...",
  "signalType": "offer",
  "payload": { "type": "offer", "sdp": "..." }
}
```
`signalType` 允许值：`offer`、`answer`、`ice-candidate`。

2. **`activity`**（前端业务活跃续命帧，用于刷新房间 `LastActiveAt`，避免正在传大文件或正常使用时被判定为挂机超时）
```json
{
  "type": "activity"
}
```
- **上报时机**：仅在发生真实业务活动时上报（发起/进行文件传输、收发文本消息、用户主动交互），**严禁在无人操作的空闲页面定时空转发送**；
- **前端节流**：每 `60 秒` 最多发送 `1` 次；服务端收到后仅刷新房间 `LastActiveAt`，不回包、不广播。

### 3.3 错误码定义

| HTTP 状态码 | 错误码 (`code`) | 对应 `apperr.Kind` | 说明 |
| :--- | :--- | :--- | :--- |
| `400` | `LAN_TRANSFER_INVALID_ROOM_CODE` | `lan_transfer.invalid_room_code` | 房间码格式无效（非 6 位字母/数字） |
| `404` | `LAN_TRANSFER_ROOM_NOT_FOUND` | `lan_transfer.room_not_found` | 房间不存在或已过期关闭 |
| `403` | `LAN_TRANSFER_LAN_ONLY` | `lan_transfer.lan_only` | 当前设备与房主不在同一局域网，无法加入房间 |
| `403` | `LAN_TRANSFER_FORBIDDEN` | `lan_transfer.forbidden` | 非房主无权解散该房间 |
| `409` | `LAN_TRANSFER_ROOM_LIMIT_EXCEEDED` | `lan_transfer.room_limit_exceeded` | 当前账号创建的活跃房间数已达上限或房间人数已满 |
| `404` | `LAN_TRANSFER_PEER_NOT_FOUND` | `lan_transfer.peer_not_found` | 目标设备不在线或不在当前房间 |
| `400` | `LAN_TRANSFER_INVALID_SIGNAL` | `lan_transfer.invalid_signal` | 信令消息格式或 `signalType` 非法 |

---

## 四、 WebRTC DataChannel 应用层协议

两台设备建立 `RTCPeerConnection` 后，由发起方创建有序可靠的 `RTCDataChannel`（label: `wasteland-lan-transfer`，`ordered: true`）。

### 4.1 连接配置（纯局域网直连，零服务器流量）
- `RTCPeerConnection` 配置 **`iceServers: []`**（**不配置任何 STUN 或 TURN 服务器**），仅使用局域网本机 Host / mDNS 候选建立端到端直连。
- 若因路由器开启 AP 隔离等原因无法在局域网内建立 P2P 直连，前端直接提示“局域网直连失败，请检查是否处于同一 Wi-Fi 且未开启 AP 隔离”，**绝不降级走服务器中转**。

### 4.2 消息帧约定
- **控制帧与文本消息**：发送 UTF-8 JSON 字符串。
- **文件数据块**：发送二进制 `ArrayBuffer`（每片 `64KB` = `65536` 字节）。
- **串行传输规则**：同一对设备之间每次仅进行一个文件的二进制流传输（多文件自动进入发送队列顺序执行），避免二进制块交错。

#### 文本 / 剪贴板消息
```json
{
  "type": "text-message",
  "id": "msg_1735400000_abcd",
  "content": "https://example.com/some-link",
  "sentAt": "2026-12-29T01:42:00Z"
}
```
- 单条上限 `64KB`，接收方实时展示并支持一键复制。

#### 文件传输握手与流控
1. **发起请求（`file-offer`）**：
```json
{
  "type": "file-offer",
  "transferId": "tr_1735400000_1",
  "name": "design.pdf",
  "size": 12582912,
  "mimeType": "application/pdf"
}
```
- 前端默认单文件上限 **500MB**（`500 * 1024 * 1024` 字节）。

2. **接收方确认（`file-accept` / `file-reject`）**：
```json
{ "type": "file-accept", "transferId": "tr_1735400000_1" }
{ "type": "file-reject", "transferId": "tr_1735400000_1", "reason": "user_rejected" }
```

3. **分片发送与背压控制**：
   - 使用 `file.slice(offset, offset + 65536).arrayBuffer()` 顺序读取发送；
   - `channel.bufferedAmountLowThreshold = 256 * 1024`（256KB），当 `bufferedAmount >= 1024 * 1024`（1MB）时暂停读取，待 `bufferedamountlow` 触发后继续。

4. **传输完成（`file-complete`）**：
```json
{ "type": "file-complete", "transferId": "tr_1735400000_1" }
```
- 接收方校验总字节数一致后合并分片为 `Blob` 触发下载。

5. **中途取消（`file-cancel`）**：
```json
{ "type": "file-cancel", "transferId": "tr_1735400000_1" }
```

---

## 五、 部署与反向代理配置要求

### 5.1 宝塔 Nginx 配置补充

在现有 `location ^~ /api/` **之前**新增精确匹配的 WebSocket 代理块（`docs/11_integration_and_deployment/backend_ci_cd_guide.md` 需同步更新）：

```nginx
    # 局域网互传 WebSocket 信令反代
    location = /api/lan-transfer/ws {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 5s;
        proxy_send_timeout 120s;
        proxy_read_timeout 120s;
    }
```

### 5.2 后端配置项补充

在 `backend/config.yaml`（线上私有配置）与 `backend/config.dev.yaml` 中补充：

```yaml
app:
  trusted_proxies:
    - "127.0.0.1"
```

### 5.3 本地开发 Vite 代理补充

在 `frontend/vite.config.ts` 的 `/api` 代理中增加 `ws: true`。
