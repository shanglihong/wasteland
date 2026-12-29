package lantransfer

import (
	"encoding/json"
	"time"
)

const (
	// EventWelcome 建连成功后下发的房间与成员快照事件。
	EventWelcome = "welcome"
	// EventPeerJoined 同房有新设备加入事件。
	EventPeerJoined = "peer-joined"
	// EventPeerLeft 同房有设备离开事件。
	EventPeerLeft = "peer-left"
	// EventRoomClosed 房间关闭（主动解散/超时回收）事件。
	EventRoomClosed = "room-closed"
	// EventSignal 点对点转发的 WebRTC 信令事件。
	EventSignal = "signal"
	// EventError 非致命信令错误事件。
	EventError = "error"
)

// PeerDTO 定义面向驱动层协议序列化的在线设备视图。
type PeerDTO struct {
	ID          string `json:"id"`
	UserID      string `json:"userId,omitempty"`
	IsGuest     bool   `json:"isGuest"`
	IsHost      bool   `json:"isHost"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	DeviceLabel string `json:"deviceLabel,omitempty"`
	DeviceType  string `json:"deviceType"`
	JoinedAt    string `json:"joinedAt"`
}

// RoomDTO 定义面向驱动层协议序列化的房间摘要视图。
type RoomDTO struct {
	Code        string `json:"code"`
	CreatorName string `json:"creatorName"`
	CreatedAt   string `json:"createdAt"`
}

// ServerEvent 定义应用层向驱动层推送的标准化信令事件。
type ServerEvent struct {
	Type       string          `json:"type"`
	Self       *PeerDTO        `json:"self,omitempty"`
	Room       *RoomDTO        `json:"room,omitempty"`
	Peers      []PeerDTO       `json:"peers,omitempty"`
	Peer       *PeerDTO        `json:"peer,omitempty"`
	PeerID     string          `json:"peerId,omitempty"`
	Code       string          `json:"code,omitempty"`
	Reason     string          `json:"reason,omitempty"`
	FromPeerID string          `json:"fromPeerId,omitempty"`
	SignalType string          `json:"signalType,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	Message    string          `json:"message,omitempty"`
}

// PeerConn 定义驱动层向应用层注册的单连接推送与关闭契约，隔离领域层实现细节。
type PeerConn interface {
	Send(event ServerEvent) bool
	Close()
}

// CreateRoomReq 定义创建房间应用层入参。
type CreateRoomReq struct {
	ClientIP string `json:"-"`
}

// CreateRoomResp 定义创建房间响应视图。
type CreateRoomResp struct {
	Code        string `json:"code"`
	CreatorName string `json:"creatorName"`
	CreatedAt   string `json:"createdAt"`
}

// MyRoomView 定义当前登录用户已创建的活跃房间摘要。
type MyRoomView struct {
	Code        string `json:"code"`
	CreatorName string `json:"creatorName"`
	PeerCount   int    `json:"peerCount"`
	CreatedAt   string `json:"createdAt"`
}

// GetMyRoomResp 定义查询当前用户活跃房间的响应视图。
type GetMyRoomResp struct {
	Room *MyRoomView `json:"room"`
}

// CloseRoomReq 定义房主解散房间应用层入参。
type CloseRoomReq struct {
	Code string `json:"-"`
}

// CloseRoomResp 定义房主解散房间响应视图。
type CloseRoomResp struct {
	Code   string `json:"code"`
	Closed bool   `json:"closed"`
}

// JoinRoomReq 定义 WebSocket 加入房间应用层入参。
type JoinRoomReq struct {
	RoomCode    string
	ClientIP    string
	UserID      string
	IsGuest     bool
	DisplayName string
	AvatarURL   string
	DeviceLabel string
	DeviceType  string
	Conn        PeerConn
}

// JoinRoomResp 返回设备成功加入房间后的连接标识。
type JoinRoomResp struct {
	PeerID string
}

// ForwardSignalReq 定义点对点 WebRTC 信令转发入参。
type ForwardSignalReq struct {
	FromPeerID string
	ToPeerID   string
	SignalType string
	Payload    json.RawMessage
}

func formatRFC3339UTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
