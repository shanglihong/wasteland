package lantransfer

import (
	"errors"
	"time"
)

var (
	// ErrInvalidRoomCode 房间码格式无效。
	ErrInvalidRoomCode = errors.New("invalid lan transfer room code")
	// ErrRoomNotFound 房间不存在或已过期关闭。
	ErrRoomNotFound = errors.New("lan transfer room not found")
	// ErrLanOnly 当前设备与房主不在同一局域网。
	ErrLanOnly = errors.New("lan transfer requires same local network")
	// ErrForbidden 非房主无权执行该操作。
	ErrForbidden = errors.New("lan transfer action forbidden")
	// ErrRoomLimitExceeded 用户创建的活跃房间数或房间在线设备数已达上限。
	ErrRoomLimitExceeded = errors.New("lan transfer room or peer limit exceeded")
	// ErrPeerNotFound 目标设备不在线或不在同一房间。
	ErrPeerNotFound = errors.New("lan transfer target peer not found")
	// ErrInvalidSignal 信令类型或载荷格式无效。
	ErrInvalidSignal = errors.New("invalid lan transfer signal")
)

// PeerConn 定义单条在线设备连接的出站推送与断开端口（由驱动层实现）。
type PeerConn interface {
	Send(event ServerEvent) bool
	Close()
}

// CreateRoomInput 定义创建房间领域输入。
type CreateRoomInput struct {
	CreatorUserID string
	CreatorName   string
	CreatorIP     string
}

// JoinRoomInput 定义设备加入房间领域输入。
type JoinRoomInput struct {
	RoomCode    string
	ClientIP    string
	UserID      string
	IsGuest     bool
	DisplayName string
	AvatarURL   string
	DeviceLabel string
	DeviceType  DeviceType
	Conn        PeerConn
}

// JoinRoomResult 返回设备成功加入后的房间、本机身份与已有在线成员快照。
type JoinRoomResult struct {
	Room  Room
	Self  Peer
	Peers []Peer
}

// ClosedRoomBatch 表示一次房间关闭或巡检回收后待通知与断开的连接集合。
type ClosedRoomBatch struct {
	RoomCode string
	Reason   RoomCloseReason
	Conns    []PeerConn
}

// Hub 定义纯内存房间与连接仓储端口（由 infrastructure/lantransfer 实现）。
type Hub interface {
	CreateRoom(room Room, maxRoomsPerUser int) error
	GetRoom(code string) (Room, bool)
	GetRoomByCreator(userID string) (Room, int, bool)
	CloseRoom(code string, reason RoomCloseReason) (ClosedRoomBatch, bool)
	JoinPeer(code string, peer Peer, conn PeerConn, maxPeersPerRoom int, now time.Time) (Room, []Peer, []PeerConn, error)
	LeavePeer(peerID string, now time.Time) (roomCode string, remainingConns []PeerConn, removed bool)
	FindSignalTarget(fromPeerID, toPeerID string, now time.Time) (PeerConn, bool)
	TouchRoomByPeer(peerID string, now time.Time) bool
	SweepExpired(now time.Time, unjoinedTTL, emptyGraceTTL, inactiveTTL, maxLifetimeTTL time.Duration) []ClosedRoomBatch
	Close()
}

// DomainService 定义局域网互传核心领域服务接口，供 application 层依赖。
type DomainService interface {
	CreateRoom(input CreateRoomInput) (Room, error)
	GetMyActiveRoom(userID string) (Room, int, bool)
	CloseRoom(code string, operatorUserID string) error
	CheckJoinAccess(code, clientIP string) (Room, error)
	JoinRoom(input JoinRoomInput) (JoinRoomResult, error)
	LeaveRoom(peerID string)
	ForwardSignal(env SignalEnvelope) error
	TouchActivity(peerID string)
	SweepInactive(now time.Time) int
}
