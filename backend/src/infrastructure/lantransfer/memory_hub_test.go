package lantransfer

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	domain "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
)

type fakePeerConn struct {
	mu     sync.Mutex
	events []domain.ServerEvent
	closed bool
}

func (f *fakePeerConn) Send(event domain.ServerEvent) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return false
	}
	f.events = append(f.events, event)
	return true
}

func (f *fakePeerConn) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
}

func (f *fakePeerConn) snapshot() ([]domain.ServerEvent, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.ServerEvent, len(f.events))
	copy(out, f.events)
	return out, f.closed
}

func TestDomainServiceLifecycleAndLanOnlyCheck(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	hub := NewMemoryHub()
	defer hub.Close()

	svc, err := domain.NewDomainService(hub, func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewDomainService() error: %v", err)
	}

	room, err := svc.CreateRoom(domain.CreateRoomInput{
		CreatorUserID: "1001",
		CreatorName:   "张三",
		CreatorIP:     "203.0.113.10",
	})
	if err != nil {
		t.Fatalf("CreateRoom() error: %v", err)
	}
	if !domain.IsValidRoomCode(room.Code) {
		t.Fatalf("invalid generated room code: %q", room.Code)
	}

	// 同一用户不可重复创建第二个活跃房间
	if _, err := svc.CreateRoom(domain.CreateRoomInput{
		CreatorUserID: "1001",
		CreatorName:   "张三",
		CreatorIP:     "203.0.113.10",
	}); !errors.Is(err, domain.ErrRoomLimitExceeded) {
		t.Fatalf("second CreateRoom() err = %v, want ErrRoomLimitExceeded", err)
	}

	// 不同公网 IP 即使已登录也必须被强校验拦截
	if _, err := svc.CheckJoinAccess(room.Code, "198.51.100.7"); !errors.Is(err, domain.ErrLanOnly) {
		t.Fatalf("CheckJoinAccess() cross-network err = %v, want ErrLanOnly", err)
	}

	// 同局域网房主加入
	hostConn := &fakePeerConn{}
	hostRes, err := svc.JoinRoom(domain.JoinRoomInput{
		RoomCode:    room.Code,
		ClientIP:    "203.0.113.10",
		UserID:      "1001",
		IsGuest:     false,
		DisplayName: "张三",
		DeviceLabel: "Chrome · macOS",
		DeviceType:  domain.DeviceDesktop,
		Conn:        hostConn,
	})
	if err != nil {
		t.Fatalf("host JoinRoom() error: %v", err)
	}
	if !hostRes.Self.IsHost || hostRes.Self.IsGuest {
		t.Fatalf("unexpected host peer flags: %+v", hostRes.Self)
	}

	// 同局域网免登录访客加入
	guestConn := &fakePeerConn{}
	guestRes, err := svc.JoinRoom(domain.JoinRoomInput{
		RoomCode:    room.Code,
		ClientIP:    "::ffff:203.0.113.10",
		IsGuest:     true,
		DisplayName: "我的手机",
		DeviceLabel: "Safari · iOS",
		DeviceType:  domain.DeviceMobile,
		Conn:        guestConn,
	})
	if err != nil {
		t.Fatalf("guest JoinRoom() error: %v", err)
	}
	if guestRes.Self.IsHost || !guestRes.Self.IsGuest || len(guestRes.Peers) != 1 {
		t.Fatalf("unexpected guest join result: %+v", guestRes)
	}

	// 信令点对点转发
	payload := json.RawMessage(`{"type":"offer","sdp":"v=0"}`)
	if err := svc.ForwardSignal(domain.SignalEnvelope{
		FromPeerID: hostRes.Self.ID,
		ToPeerID:   guestRes.Self.ID,
		SignalType: domain.SignalOffer,
		Payload:    payload,
	}); err != nil {
		t.Fatalf("ForwardSignal() error: %v", err)
	}

	guestEvents, _ := guestConn.snapshot()
	if len(guestEvents) != 2 || guestEvents[1].Type != domain.EventSignal || guestEvents[1].FromPeerID != hostRes.Self.ID {
		t.Fatalf("unexpected guest events: %+v", guestEvents)
	}

	// 非房主解散房间被拒绝
	if err := svc.CloseRoom(room.Code, "9999"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("CloseRoom(non-host) err = %v, want ErrForbidden", err)
	}

	// 房主解散房间，全员收到 room-closed 且连接关闭
	if err := svc.CloseRoom(room.Code, "1001"); err != nil {
		t.Fatalf("CloseRoom(host) error: %v", err)
	}
	_, hostClosed := hostConn.snapshot()
	guestEventsAfter, guestClosed := guestConn.snapshot()
	if !hostClosed || !guestClosed {
		t.Fatalf("expected all connections closed, got host=%v guest=%v", hostClosed, guestClosed)
	}
	lastEvent := guestEventsAfter[len(guestEventsAfter)-1]
	if lastEvent.Type != domain.EventRoomClosed || lastEvent.Reason != domain.RoomCloseHostClosed {
		t.Fatalf("unexpected last guest event: %+v", lastEvent)
	}
}

func TestSweepInactiveThreeLayers(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	hub := NewMemoryHub()
	defer hub.Close()

	svc, err := domain.NewDomainService(hub, func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewDomainService() error: %v", err)
	}

	// 房间 1：创建后始终无人加入 -> 5 分钟后回收
	r1, err := svc.CreateRoom(domain.CreateRoomInput{CreatorUserID: "1", CreatorName: "A", CreatorIP: "10.0.0.1"})
	if err != nil {
		t.Fatalf("CreateRoom(r1) error: %v", err)
	}
	// 房间 2：有人加入后挂机 -> 30 分钟后被踢出
	r2, err := svc.CreateRoom(domain.CreateRoomInput{CreatorUserID: "2", CreatorName: "B", CreatorIP: "10.0.0.1"})
	if err != nil {
		t.Fatalf("CreateRoom(r2) error: %v", err)
	}
	conn2 := &fakePeerConn{}
	join2, err := svc.JoinRoom(domain.JoinRoomInput{
		RoomCode: r2.Code, ClientIP: "10.0.0.1", UserID: "2", Conn: conn2,
	})
	if err != nil {
		t.Fatalf("JoinRoom(r2) error: %v", err)
	}

	// 推进 6 分钟：r1 回收，r2 仍存活
	now = now.Add(6 * time.Minute)
	if swept := svc.SweepInactive(now); swept != 1 {
		t.Fatalf("SweepInactive(+6m) = %d, want 1", swept)
	}
	if _, ok := hub.GetRoom(r1.Code); ok {
		t.Fatalf("r1 should be swept after 6m unjoined")
	}

	// 推进到第 25 分钟时上报一次 activity 续命
	now = now.Add(19 * time.Minute)
	svc.TouchActivity(join2.Self.ID)

	// 再推进 15 分钟（距创建 40 分钟，距续命仅 15 分钟）-> r2 依然存活
	now = now.Add(15 * time.Minute)
	if swept := svc.SweepInactive(now); swept != 0 {
		t.Fatalf("SweepInactive(+15m after activity) = %d, want 0", swept)
	}

	// 再推进 16 分钟（距续命 31 分钟 > 30 分钟）-> r2 被判定不活跃自动退出
	now = now.Add(16 * time.Minute)
	if swept := svc.SweepInactive(now); swept != 1 {
		t.Fatalf("SweepInactive(+31m after activity) = %d, want 1", swept)
	}
	events2, closed2 := conn2.snapshot()
	if !closed2 || events2[len(events2)-1].Reason != domain.RoomCloseInactiveTimeout {
		t.Fatalf("expected conn2 closed with inactive_timeout, got closed=%v events=%+v", closed2, events2)
	}
}
