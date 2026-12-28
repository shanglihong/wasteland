# 局域网互传（LAN Transfer）API 与通信协议规范

本文档定义 Wasteland **局域网互传**域（`lantransfer`）的 WebSocket 信令协议、WebRTC `RTCDataChannel` 文件与文本传输协议，以及 Nginx 反向代理配置约定。底层领域模型见 [lan_transfer_domain_model.md](../07_data_model/lan_transfer_domain_model.md)。

---

## 一、 WebSocket 信令接入约定

### 1.1 连接端点

- **Endpoint**：`GET /api/lan-transfer/ws`（线上 `wss://<domain>/api/lan-transfer/ws`）
- **前端路由**：`/lan-transfer`（页面与导航入口统一展示中文名称 **“局域网互传”**；支持 `/lan-transfer?room=XXXXXX` 扫码直达指定配对码房间）
- **鉴权**：**强制登录**（受全局 `middleware.Session` 保护，未登录在 HTTP 握手阶段直接返回 `401` + `AUTH_UNAUTHORIZED`，不升级 WebSocket）。
- **同源校验**：服务端校验 `Origin` 请求头与当前 `Host` 一致（`debug` 模式下额外放行 `localhost` / `127.0.0.1`），非同源返回 `403`。
- **可选 Query 参数**：
  - `room`：可选，6 位配对码；传入合法配对码时直接加入对应 `code` 房间，否则加入当前公网 IP 对应的 `lan` 默认房间。
  - `deviceLabel`：可选，前端上报的设备简名（如 `Chrome · macOS`，最长 40 字符）。
  - `deviceType`：可选，枚举 `desktop` / `mobile` / `tablet`，默认 `desktop`。

### 1.2 信令消息封装格式

所有 WebSocket 文本帧均为 JSON 对象，顶层包含 `type` 字段：

#### 服务端 -> 客户端（Server Events）

1. **`welcome`**（建连成功或切换房间后立即下发）
```json
{
  "type": "welcome",
  "self": {
    "id": "a1b2c3d4e5f6...",
    "userId": 10001,
    "displayName": "张三",
    "avatarUrl": "https://...",
    "deviceLabel": "Chrome · macOS",
    "deviceType": "desktop",
    "joinedAt": "2026-12-29T01:40:00Z"
  },
  "room": {
    "mode": "lan",
    "code": ""
  },
  "peers": [
    {
      "id": "9f8e7d6c5b4a...",
      "userId": 10001,
      "displayName": "张三",
      "avatarUrl": "https://...",
      "deviceLabel": "Safari · iOS",
      "deviceType": "mobile",
      "joinedAt": "2026-12-29T01:39:10Z"
    }
  ]
}
```

2. **`peer-joined`**（同房有新设备加入时广播给房间内其他成员）
```json
{
  "type": "peer-joined",
  "peer": {
    "id": "9f8e7d6c5b4a...",
    "userId": 10001,
    "displayName": "张三",
    "avatarUrl": "https://...",
    "deviceLabel": "Safari · iOS",
    "deviceType": "mobile",
    "joinedAt": "2026-12-29T01:41:00Z"
  }
}
```

3. **`peer-left`**（同房有设备断开或切换房间时广播给房间内剩余成员）
```json
{
  "type": "peer-left",
  "peerId": "9f8e7d6c5b4a..."
}
```

4. **`signal`**（点对点转发 WebRTC 信令）
```json
{
  "type": "signal",
  "fromPeerId": "a1b2c3d4e5f6...",
  "signalType": "offer",
  "payload": { "type": "offer", "sdp": "..." }
}
```

5. **`error`**（房间码非法、目标设备已离线等非致命业务错误）
```json
{
  "type": "error",
  "code": "LAN_TRANSFER_INVALID_ROOM_CODE",
  "message": "房间码格式无效，请输入 6 位字母或数字"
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

2. **`join-room`**（切换房间）
```json
{
  "type": "join-room",
  "mode": "code",
  "code": "A7K9M2"
}
```
- `mode: "lan"`：切回基于当前公网 IP 的默认局域网房（忽略 `code`）。
- `mode: "code"`：加入指定 6 位配对码房间；若 `code` 为空，由服务端自动生成一个随机 6 位配对码并返回。

### 1.3 错误码定义

| 错误码 (`code`) | 对应 `apperr.Kind` | 说明 |
| :--- | :--- | :--- |
| `LAN_TRANSFER_INVALID_ROOM_CODE` | `lan_transfer.invalid_room_code` | 配对码格式无效（非 6 位字母/数字） |
| `LAN_TRANSFER_PEER_NOT_FOUND` | `lan_transfer.peer_not_found` | 目标设备不在线或不在当前房间 |
| `LAN_TRANSFER_INVALID_SIGNAL` | `lan_transfer.invalid_signal` | 信令消息格式或 `signalType` 非法 |

---

## 二、 WebRTC DataChannel 应用层协议

两台设备建立 `RTCPeerConnection` 后，由发起方创建有序可靠的 `RTCDataChannel`（label: `wasteland-lan-transfer`，`ordered: true`）。

### 2.1 连接配置
- 默认配置公共 STUN 服务器（如 `stun:stun.l.google.com:19302`、`stun:stun.miwifi.com:3478`），同局域网内 ICE 会自动优选本机内网 Host 候选直连。
- **不配置 TURN 中继**，保证零云服务器流量消耗。

### 2.2 消息帧约定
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
- 文本内容前端限制单条上限 `64KB`。
- 接收方收到后立即展示在消息历史中，支持一键复制到剪贴板。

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
- 前端默认单文件上限 **500MB**（`500 * 1024 * 1024` 字节），适用于几百 MB 以内的日常文件互传，超出时直接提示不支持以保护浏览器内存。

2. **接收方确认（`file-accept` / `file-reject`）**：
```json
{ "type": "file-accept", "transferId": "tr_1735400000_1" }
{ "type": "file-reject", "transferId": "tr_1735400000_1", "reason": "user_rejected" }
```

3. **分片发送与背压控制**：
   - 发送方使用 `file.slice(offset, offset + 65536).arrayBuffer()` 顺序读取并调用 `channel.send(chunk)`。
   - 设置 `channel.bufferedAmountLowThreshold = 256 * 1024`（256KB）；当 `channel.bufferedAmount >= 1024 * 1024`（1MB）时暂停读取，等待 `bufferedamountlow` 事件触发后继续。

4. **传输完成（`file-complete`）**：
```json
{ "type": "file-complete", "transferId": "tr_1735400000_1" }
```
- 接收方收到 `file-complete` 后校验已收字节数是否等于 `size`，合并分片为 `Blob` 并触发浏览器下载（同时保留记录以便再次保存）。

5. **中途取消（`file-cancel`）**：
```json
{ "type": "file-cancel", "transferId": "tr_1735400000_1" }
```
- 发送方或接收方均可随时发送，双方立即释放当前文件缓冲并推进队列中的下一个文件。

---

## 三、 部署与反向代理配置要求

### 3.1 宝塔 Nginx 配置补充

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

### 3.2 后端配置项补充

在 `backend/config.yaml`（线上私有配置）与 `backend/config.dev.yaml` 中补充：

```yaml
app:
  trusted_proxies:
    - "127.0.0.1"
```

### 3.3 本地开发 Vite 代理补充

在 `frontend/vite.config.ts` 的 `/api` 代理中增加 `ws: true`，支持本地开发调试 WebSocket。
