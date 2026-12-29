package lantransfer

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// RoomCodeLength 固定 6 位房间码长度。
	RoomCodeLength = 6
	// MaxRoomsPerUser 单个已登录用户同时可持有的最大活跃房间数。
	MaxRoomsPerUser = 3
	// MaxPeersPerRoom 单个房间允许的最大在线设备数。
	MaxPeersPerRoom = 16
	// MaxGuestNameRunes 免登录访客昵称最大字符数。
	MaxGuestNameRunes = 24
	// MaxDeviceLabelRunes 设备简名最大字符数。
	MaxDeviceLabelRunes = 40
	// DefaultGuestDisplayName 访客默认展示名称。
	DefaultGuestDisplayName = "局域网访客"
	// DefaultUserDisplayName 已登录用户昵称为空时的兜底展示名称。
	DefaultUserDisplayName = "设备"

	// RoomUnjoinedTTL 房间创建后始终无人接入的自动回收超时。
	RoomUnjoinedTTL = 5 * time.Minute
	// RoomEmptyGraceTTL 房间全员离线后的宽限保留时长。
	RoomEmptyGraceTTL = 10 * time.Minute
	// RoomInactiveTTL 房间持续无新成员/信令/活跃续命的挂机自动退出超时。
	RoomInactiveTTL = 30 * time.Minute
	// RoomMaxLifetimeTTL 房间硬性最大存活时长（Hard TTL）。
	RoomMaxLifetimeTTL = 6 * time.Hour

	roomCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// DeviceType 表示接入设备的终端形态。
type DeviceType string

const (
	DeviceDesktop DeviceType = "desktop"
	DeviceMobile  DeviceType = "mobile"
	DeviceTablet  DeviceType = "tablet"
)

// NormalizeDeviceType 归一化设备类型，非法或空值回退为 desktop。
func NormalizeDeviceType(raw string) DeviceType {
	switch DeviceType(strings.ToLower(strings.TrimSpace(raw))) {
	case DeviceMobile:
		return DeviceMobile
	case DeviceTablet:
		return DeviceTablet
	default:
		return DeviceDesktop
	}
}

// RoomCloseReason 表示房间关闭的原因枚举。
type RoomCloseReason string

const (
	RoomCloseHostClosed         RoomCloseReason = "host_closed"
	RoomCloseInactiveTimeout    RoomCloseReason = "inactive_timeout"
	RoomCloseMaxLifetimeReached RoomCloseReason = "max_lifetime_reached"
)

// SignalType 表示 WebRTC 信令消息类型。
type SignalType string

const (
	SignalOffer        SignalType = "offer"
	SignalAnswer       SignalType = "answer"
	SignalICECandidate SignalType = "ice-candidate"
)

// IsValidSignalType 校验信令类型是否合法。
func IsValidSignalType(t SignalType) bool {
	switch t {
	case SignalOffer, SignalAnswer, SignalICECandidate:
		return true
	default:
		return false
	}
}

// Room 表示局域网互传房间领域实体。
type Room struct {
	Code          string
	CreatorUserID string
	CreatorName   string
	CreatorIP     string
	CreatedAt     time.Time
	LastActiveAt  time.Time
	HasEverJoined bool
	EmptySince    *time.Time
}

// Peer 表示房间内的单个在线设备连接实体。
type Peer struct {
	ID          string
	RoomCode    string
	UserID      string
	IsGuest     bool
	IsHost      bool
	DisplayName string
	AvatarURL   string
	DeviceLabel string
	DeviceType  DeviceType
	JoinedAt    time.Time
}

// SignalEnvelope 表示点对点转发的 WebRTC 信令载荷。
type SignalEnvelope struct {
	FromPeerID string
	ToPeerID   string
	SignalType SignalType
	Payload    json.RawMessage
}

// ServerEventType 表示服务端下发至客户端的信令事件类型。
type ServerEventType string

const (
	EventWelcome    ServerEventType = "welcome"
	EventPeerJoined ServerEventType = "peer-joined"
	EventPeerLeft   ServerEventType = "peer-left"
	EventRoomClosed ServerEventType = "room-closed"
	EventSignal     ServerEventType = "signal"
	EventError      ServerEventType = "error"
)

// ServerEvent 表示服务端向客户端推送的统一事件对象。
type ServerEvent struct {
	Type       ServerEventType
	Self       *Peer
	Room       *Room
	Peers      []Peer
	Peer       *Peer
	PeerID     string
	CloseCode  string
	Reason     RoomCloseReason
	FromPeerID string
	SignalType SignalType
	Payload    json.RawMessage
	ErrCode    string
	ErrMessage string
}

// NormalizeRoomCode 去除首尾空白并转大写。
func NormalizeRoomCode(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// IsValidRoomCode 校验房间码是否为 6 位 ASCII 大写字母或数字。
func IsValidRoomCode(code string) bool {
	if len(code) != RoomCodeLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		isUpper := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if !isUpper && !isDigit {
			return false
		}
	}
	return true
}

// GenerateRoomCode 使用加密随机数生成 6 位易读房间码（剔除 0/O/1/I）。
func GenerateRoomCode() (string, error) {
	var buf [RoomCodeLength]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	out := make([]byte, RoomCodeLength)
	for i, b := range buf {
		out[i] = roomCodeAlphabet[int(b)%len(roomCodeAlphabet)]
	}
	return string(out), nil
}

// GeneratePeerID 生成 32 位随机 hex 连接标识。
func GeneratePeerID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

// NormalizeClientIP 归一化客户端公网 IP（解包 IPv4-mapped IPv6，并统一本机回环地址）。
func NormalizeClientIP(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return trimmed
	}
	addr = addr.Unmap()
	if addr.IsLoopback() {
		return "127.0.0.1"
	}
	return addr.String()
}

// TruncateRunes 清洗首尾空白并将文本按 Unicode 字符数截断。
func TruncateRunes(raw string, maxRunes int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(trimmed) <= maxRunes {
		return trimmed
	}
	runes := []rune(trimmed)
	return string(runes[:maxRunes])
}
