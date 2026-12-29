package lantransfer

import (
	"errors"
	"slices"
	"sync"
	"time"

	domain "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
)

var (
	_ domain.Hub = (*MemoryHub)(nil)

	errRoomCodeExists = errors.New("room code already exists")
)

type roomEntry struct {
	room  domain.Room
	peers map[string]*peerEntry
}

type peerEntry struct {
	peer domain.Peer
	conn domain.PeerConn
}

// MemoryHub 基于进程内内存与读写锁实现的局域网互传房间与连接仓储（适用于单实例部署）。
type MemoryHub struct {
	mu      sync.RWMutex
	rooms   map[string]*roomEntry
	peers   map[string]*peerEntry
	stopCh  chan struct{}
	stopWg  sync.WaitGroup
	stopped sync.Once
}

// NewMemoryHub 创建纯内存房间与信令连接仓储实例。
func NewMemoryHub() *MemoryHub {
	return &MemoryHub{
		rooms:  make(map[string]*roomEntry),
		peers:  make(map[string]*peerEntry),
		stopCh: make(chan struct{}),
	}
}

// StartSweeper 启动后台不活跃房间定时巡检协程；调用 Close 时优雅退出。
func (h *MemoryHub) StartSweeper(interval time.Duration, sweep func(now time.Time)) {
	if h == nil || interval <= 0 || sweep == nil {
		return
	}
	h.stopWg.Add(1)
	go func() {
		defer h.stopWg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-h.stopCh:
				return
			case now := <-ticker.C:
				sweep(now.UTC())
			}
		}
	}()
}

// CreateRoom 在内存中原子创建房间，并校验同用户活跃房间数量上限与房间码唯一性。
func (h *MemoryHub) CreateRoom(room domain.Room, maxRoomsPerUser int) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.rooms[room.Code]; exists {
		return errRoomCodeExists
	}
	if maxRoomsPerUser > 0 {
		userRoomCount := 0
		for _, entry := range h.rooms {
			if entry.room.CreatorUserID == room.CreatorUserID {
				userRoomCount++
			}
		}
		if userRoomCount >= maxRoomsPerUser {
			return domain.ErrRoomLimitExceeded
		}
	}

	h.rooms[room.Code] = &roomEntry{
		room:  room,
		peers: make(map[string]*peerEntry),
	}
	return nil
}

// GetRoom 按房间码读取房间只读副本。
func (h *MemoryHub) GetRoom(code string) (domain.Room, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	entry, ok := h.rooms[code]
	if !ok {
		return domain.Room{}, false
	}
	return entry.room, true
}

// GetRoomByCreator 按创建者用户 ID 查询其当前活跃房间及在线设备数。
func (h *MemoryHub) GetRoomByCreator(userID string) (domain.Room, int, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, entry := range h.rooms {
		if entry.room.CreatorUserID == userID {
			return entry.room, len(entry.peers), true
		}
	}
	return domain.Room{}, 0, false
}

// CloseRoom 从内存中移除房间及所有关联设备，并返回待通知关闭的连接列表。
func (h *MemoryHub) CloseRoom(code string, reason domain.RoomCloseReason) (domain.ClosedRoomBatch, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	entry, ok := h.rooms[code]
	if !ok {
		return domain.ClosedRoomBatch{}, false
	}

	conns := make([]domain.PeerConn, 0, len(entry.peers))
	for peerID, p := range entry.peers {
		delete(h.peers, peerID)
		if p.conn != nil {
			conns = append(conns, p.conn)
		}
	}
	delete(h.rooms, code)

	return domain.ClosedRoomBatch{
		RoomCode: code,
		Reason:   reason,
		Conns:    conns,
	}, true
}

// JoinPeer 将设备原子加入房间，返回更新后的房间信息、已有设备快照及已有连接列表。
func (h *MemoryHub) JoinPeer(code string, peer domain.Peer, conn domain.PeerConn, maxPeersPerRoom int, now time.Time) (domain.Room, []domain.Peer, []domain.PeerConn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	entry, ok := h.rooms[code]
	if !ok {
		return domain.Room{}, nil, nil, domain.ErrRoomNotFound
	}
	if maxPeersPerRoom > 0 && len(entry.peers) >= maxPeersPerRoom {
		return domain.Room{}, nil, nil, domain.ErrRoomLimitExceeded
	}

	existingPeers := make([]domain.Peer, 0, len(entry.peers))
	existingConns := make([]domain.PeerConn, 0, len(entry.peers))
	for _, p := range entry.peers {
		existingPeers = append(existingPeers, p.peer)
		if p.conn != nil {
			existingConns = append(existingConns, p.conn)
		}
	}
	slices.SortFunc(existingPeers, func(a, b domain.Peer) int {
		if a.JoinedAt.Before(b.JoinedAt) {
			return -1
		}
		if a.JoinedAt.After(b.JoinedAt) {
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})

	pe := &peerEntry{peer: peer, conn: conn}
	entry.peers[peer.ID] = pe
	h.peers[peer.ID] = pe

	entry.room.HasEverJoined = true
	entry.room.EmptySince = nil
	entry.room.LastActiveAt = now

	return entry.room, existingPeers, existingConns, nil
}

// LeavePeer 将设备从所属房间移除，并返回房间剩余连接列表用于广播 peer-left。
func (h *MemoryHub) LeavePeer(peerID string, now time.Time) (string, []domain.PeerConn, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	pe, ok := h.peers[peerID]
	if !ok {
		return "", nil, false
	}
	delete(h.peers, peerID)

	roomCode := pe.peer.RoomCode
	entry, exists := h.rooms[roomCode]
	if !exists {
		return roomCode, nil, true
	}
	delete(entry.peers, peerID)
	entry.room.LastActiveAt = now
	if len(entry.peers) == 0 {
		t := now
		entry.room.EmptySince = &t
	}

	remaining := make([]domain.PeerConn, 0, len(entry.peers))
	for _, other := range entry.peers {
		if other.conn != nil {
			remaining = append(remaining, other.conn)
		}
	}
	return roomCode, remaining, true
}

// FindSignalTarget 校验收发双方处于同一房间并返回目标连接，同时刷新房间活跃时间。
func (h *MemoryHub) FindSignalTarget(fromPeerID, toPeerID string, now time.Time) (domain.PeerConn, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	from, okFrom := h.peers[fromPeerID]
	to, okTo := h.peers[toPeerID]
	if !okFrom || !okTo || from.peer.RoomCode != to.peer.RoomCode || to.conn == nil {
		return nil, false
	}
	if entry, ok := h.rooms[from.peer.RoomCode]; ok {
		entry.room.LastActiveAt = now
	}
	return to.conn, true
}

// TouchRoomByPeer 刷新设备所属房间的最近活跃时间。
func (h *MemoryHub) TouchRoomByPeer(peerID string, now time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	pe, ok := h.peers[peerID]
	if !ok {
		return false
	}
	entry, exists := h.rooms[pe.peer.RoomCode]
	if !exists {
		return false
	}
	entry.room.LastActiveAt = now
	return true
}

// SweepExpired 按三层生命周期规则扫描并移除过期房间，返回待通知与断开的连接批次。
func (h *MemoryHub) SweepExpired(now time.Time, unjoinedTTL, emptyGraceTTL, inactiveTTL, maxLifetimeTTL time.Duration) []domain.ClosedRoomBatch {
	h.mu.Lock()
	defer h.mu.Unlock()

	var batches []domain.ClosedRoomBatch
	for code, entry := range h.rooms {
		reason, expired := classifyRoomExpiry(entry, now, unjoinedTTL, emptyGraceTTL, inactiveTTL, maxLifetimeTTL)
		if !expired {
			continue
		}
		conns := make([]domain.PeerConn, 0, len(entry.peers))
		for peerID, p := range entry.peers {
			delete(h.peers, peerID)
			if p.conn != nil {
				conns = append(conns, p.conn)
			}
		}
		delete(h.rooms, code)
		batches = append(batches, domain.ClosedRoomBatch{
			RoomCode: code,
			Reason:   reason,
			Conns:    conns,
		})
	}
	return batches
}

func classifyRoomExpiry(entry *roomEntry, now time.Time, unjoinedTTL, emptyGraceTTL, inactiveTTL, maxLifetimeTTL time.Duration) (domain.RoomCloseReason, bool) {
	room := entry.room
	if maxLifetimeTTL > 0 && now.Sub(room.CreatedAt) >= maxLifetimeTTL {
		return domain.RoomCloseMaxLifetimeReached, true
	}
	if len(entry.peers) == 0 {
		if !room.HasEverJoined {
			if unjoinedTTL > 0 && now.Sub(room.CreatedAt) >= unjoinedTTL {
				return domain.RoomCloseInactiveTimeout, true
			}
			return "", false
		}
		if room.EmptySince != nil && emptyGraceTTL > 0 && now.Sub(*room.EmptySince) >= emptyGraceTTL {
			return domain.RoomCloseInactiveTimeout, true
		}
		return "", false
	}
	if inactiveTTL > 0 && now.Sub(room.LastActiveAt) >= inactiveTTL {
		return domain.RoomCloseInactiveTimeout, true
	}
	return "", false
}

// Close 停止后台巡检协程并关闭全部残留连接。
func (h *MemoryHub) Close() {
	if h == nil {
		return
	}
	h.stopped.Do(func() {
		close(h.stopCh)
	})
	h.stopWg.Wait()

	h.mu.Lock()
	conns := make([]domain.PeerConn, 0, len(h.peers))
	for _, p := range h.peers {
		if p.conn != nil {
			conns = append(conns, p.conn)
		}
	}
	h.rooms = make(map[string]*roomEntry)
	h.peers = make(map[string]*peerEntry)
	h.mu.Unlock()

	for _, conn := range conns {
		conn.Close()
	}
}
