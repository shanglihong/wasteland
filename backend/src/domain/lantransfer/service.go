package lantransfer

import (
	"errors"
	"strings"
	"time"
)

var _ DomainService = (*Service)(nil)

// Service 实现局域网互传核心领域规则，收拢所有对 Hub 仓储的访问。
type Service struct {
	hub   Hub
	clock func() time.Time
}

// NewDomainService 创建局域网互传领域服务。
func NewDomainService(hub Hub, clock func() time.Time) (*Service, error) {
	if hub == nil {
		return nil, errors.New("lan transfer hub must not be nil")
	}
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	return &Service{
		hub:   hub,
		clock: clock,
	}, nil
}

// CreateRoom 为已登录用户创建 6 位房间码房间，并绑定归一化后的出口公网 IP。
func (s *Service) CreateRoom(input CreateRoomInput) (Room, error) {
	creatorUserID := strings.TrimSpace(input.CreatorUserID)
	if creatorUserID == "" {
		return Room{}, ErrForbidden
	}
	clientIP := NormalizeClientIP(input.CreatorIP)
	if clientIP == "" {
		return Room{}, ErrLanOnly
	}
	creatorName := TruncateRunes(input.CreatorName, MaxGuestNameRunes)
	if creatorName == "" {
		creatorName = DefaultUserDisplayName
	}

	now := s.clock().UTC()
	for attempt := 0; attempt < 8; attempt++ {
		code, err := GenerateRoomCode()
		if err != nil {
			return Room{}, err
		}
		room := Room{
			Code:          code,
			CreatorUserID: creatorUserID,
			CreatorName:   creatorName,
			CreatorIP:     clientIP,
			CreatedAt:     now,
			LastActiveAt:  now,
		}
		err = s.hub.CreateRoom(room, MaxRoomsPerUser)
		if err == nil {
			return room, nil
		}
		if errors.Is(err, ErrRoomLimitExceeded) {
			return Room{}, err
		}
		// 极小概率房间码碰撞则重试生成。
	}
	return Room{}, ErrRoomLimitExceeded
}

// GetMyActiveRoom 查询指定已登录用户当前持有的活跃房间及在线设备数。
func (s *Service) GetMyActiveRoom(userID string) (Room, int, bool) {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return Room{}, 0, false
	}
	return s.hub.GetRoomByCreator(uid)
}

// CloseRoom 校验房主身份后主动解散房间，向所有在线成员广播 room-closed 并关闭连接。
func (s *Service) CloseRoom(code string, operatorUserID string) error {
	normalized := NormalizeRoomCode(code)
	if !IsValidRoomCode(normalized) {
		return ErrInvalidRoomCode
	}
	room, ok := s.hub.GetRoom(normalized)
	if !ok {
		return ErrRoomNotFound
	}
	operator := strings.TrimSpace(operatorUserID)
	if operator == "" || room.CreatorUserID != operator {
		return ErrForbidden
	}
	batch, closed := s.hub.CloseRoom(normalized, RoomCloseHostClosed)
	if !closed {
		return ErrRoomNotFound
	}
	notifyAndCloseBatch(batch)
	return nil
}

// CheckJoinAccess 在 WebSocket 升级前前置校验房间存在性与强同局域网 IP 约束。
func (s *Service) CheckJoinAccess(code, clientIP string) (Room, error) {
	normalized := NormalizeRoomCode(code)
	if !IsValidRoomCode(normalized) {
		return Room{}, ErrInvalidRoomCode
	}
	room, ok := s.hub.GetRoom(normalized)
	if !ok {
		return Room{}, ErrRoomNotFound
	}
	normalizedIP := NormalizeClientIP(clientIP)
	if normalizedIP == "" || normalizedIP != room.CreatorIP {
		return Room{}, ErrLanOnly
	}
	return room, nil
}

// JoinRoom 注册设备连接至房间，向当前设备推送 welcome 快照并向同房成员广播 peer-joined。
func (s *Service) JoinRoom(input JoinRoomInput) (JoinRoomResult, error) {
	if input.Conn == nil {
		return JoinRoomResult{}, errors.New("peer connection must not be nil")
	}
	room, err := s.CheckJoinAccess(input.RoomCode, input.ClientIP)
	if err != nil {
		return JoinRoomResult{}, err
	}

	peerID, err := GeneratePeerID()
	if err != nil {
		return JoinRoomResult{}, err
	}

	now := s.clock().UTC()
	displayName := TruncateRunes(input.DisplayName, MaxGuestNameRunes)
	if displayName == "" {
		if input.IsGuest {
			displayName = DefaultGuestDisplayName
		} else {
			displayName = DefaultUserDisplayName
		}
	}

	userID := strings.TrimSpace(input.UserID)
	peer := Peer{
		ID:          peerID,
		RoomCode:    room.Code,
		UserID:      userID,
		IsGuest:     input.IsGuest,
		IsHost:      !input.IsGuest && userID != "" && userID == room.CreatorUserID,
		DisplayName: displayName,
		AvatarURL:   strings.TrimSpace(input.AvatarURL),
		DeviceLabel: TruncateRunes(input.DeviceLabel, MaxDeviceLabelRunes),
		DeviceType:  NormalizeDeviceType(string(input.DeviceType)),
		JoinedAt:    now,
	}

	joinedRoom, existingPeers, existingConns, err := s.hub.JoinPeer(room.Code, peer, input.Conn, MaxPeersPerRoom, now)
	if err != nil {
		return JoinRoomResult{}, err
	}

	selfCopy := peer
	roomCopy := joinedRoom
	input.Conn.Send(ServerEvent{
		Type:  EventWelcome,
		Self:  &selfCopy,
		Room:  &roomCopy,
		Peers: existingPeers,
	})

	joinedEvent := ServerEvent{
		Type: EventPeerJoined,
		Peer: &selfCopy,
	}
	for _, conn := range existingConns {
		conn.Send(joinedEvent)
	}

	return JoinRoomResult{
		Room:  joinedRoom,
		Self:  peer,
		Peers: existingPeers,
	}, nil
}

// LeaveRoom 注销设备连接并向同房剩余在线成员广播 peer-left。
func (s *Service) LeaveRoom(peerID string) {
	if strings.TrimSpace(peerID) == "" {
		return
	}
	_, remainingConns, removed := s.hub.LeavePeer(peerID, s.clock().UTC())
	if !removed {
		return
	}
	leftEvent := ServerEvent{
		Type:   EventPeerLeft,
		PeerID: peerID,
	}
	for _, conn := range remainingConns {
		conn.Send(leftEvent)
	}
}

// ForwardSignal 校验信令合法性与同房隔离后，将 SDP/ICE 点对点转发至目标设备。
func (s *Service) ForwardSignal(env SignalEnvelope) error {
	if strings.TrimSpace(env.FromPeerID) == "" || strings.TrimSpace(env.ToPeerID) == "" || env.FromPeerID == env.ToPeerID {
		return ErrInvalidSignal
	}
	if !IsValidSignalType(env.SignalType) || len(env.Payload) == 0 {
		return ErrInvalidSignal
	}
	targetConn, ok := s.hub.FindSignalTarget(env.FromPeerID, env.ToPeerID, s.clock().UTC())
	if !ok {
		return ErrPeerNotFound
	}
	targetConn.Send(ServerEvent{
		Type:       EventSignal,
		FromPeerID: env.FromPeerID,
		SignalType: env.SignalType,
		Payload:    env.Payload,
	})
	return nil
}

// TouchActivity 收到前端节流业务活跃续命帧时刷新房间最近活跃时间。
func (s *Service) TouchActivity(peerID string) {
	if strings.TrimSpace(peerID) == "" {
		return
	}
	s.hub.TouchRoomByPeer(peerID, s.clock().UTC())
}

// SweepInactive 执行一次三层不活跃房间巡检清理，返回本次关闭的房间数量。
func (s *Service) SweepInactive(now time.Time) int {
	if now.IsZero() {
		now = s.clock().UTC()
	}
	batches := s.hub.SweepExpired(now, RoomUnjoinedTTL, RoomEmptyGraceTTL, RoomInactiveTTL, RoomMaxLifetimeTTL)
	for _, batch := range batches {
		notifyAndCloseBatch(batch)
	}
	return len(batches)
}

func notifyAndCloseBatch(batch ClosedRoomBatch) {
	if len(batch.Conns) == 0 {
		return
	}
	closedEvent := ServerEvent{
		Type:      EventRoomClosed,
		CloseCode: batch.RoomCode,
		Reason:    batch.Reason,
	}
	for _, conn := range batch.Conns {
		if conn == nil {
			continue
		}
		conn.Send(closedEvent)
		conn.Close()
	}
}
