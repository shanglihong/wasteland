package lantransfer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/shanglihong/wasteland/backend/src/api"
	applantransfer "github.com/shanglihong/wasteland/backend/src/application/lantransfer"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domain "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
	infralantransfer "github.com/shanglihong/wasteland/backend/src/infrastructure/lantransfer"
)

func setupTestServer(t *testing.T) (*httptest.Server, *infralantransfer.MemoryHub) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	hub := infralantransfer.NewMemoryHub()
	domainSvc, err := domain.NewDomainService(hub, nil)
	if err != nil {
		t.Fatalf("NewDomainService() error: %v", err)
	}
	appSvc, err := applantransfer.NewService(domainSvc, nil)
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}
	handler, err := NewHandler(appSvc, nil, "wasteland_session", gin.TestMode, nil)
	if err != nil {
		t.Fatalf("NewHandler() error: %v", err)
	}

	// 仅信任 127.0.0.1 以测试 X-Real-IP 强同局域网校验
	router, err := api.NewRouterWithTrustedProxies(
		gin.TestMode,
		[]string{"127.0.0.1"},
		[]gin.HandlerFunc{
			func(c *gin.Context) {
				if c.GetHeader("X-Test-User") == "host" {
					ctx := commonauth.WithSession(c.Request.Context(), commonauth.SessionContext{
						UserID:      "1001",
						DisplayName: "张三",
					})
					c.Request = c.Request.WithContext(ctx)
				}
				c.Next()
			},
		},
		handler,
	)
	if err != nil {
		t.Fatalf("NewRouterWithTrustedProxies() error: %v", err)
	}

	srv := httptest.NewServer(router)
	t.Cleanup(func() {
		srv.Close()
		hub.Close()
	})
	return srv, hub
}

func TestLanTransferHTTPAndWebSocketEndToEnd(t *testing.T) {
	srv, _ := setupTestServer(t)

	// 1. 未登录创建房间被拒（401）
	reqUnauth, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+RoomsPath, nil)
	reqUnauth.Header.Set("X-Real-IP", "203.0.113.8")
	respUnauth, err := http.DefaultClient.Do(reqUnauth)
	if err != nil {
		t.Fatalf("POST unauth error: %v", err)
	}
	respUnauth.Body.Close()
	if respUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth create room status = %d, want 401", respUnauth.StatusCode)
	}

	// 2. 已登录创建前查询我的房间为空，随后创建房间成功
	reqMineEmpty, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+MyRoomPath, nil)
	reqMineEmpty.Header.Set("X-Test-User", "host")
	respMineEmpty, err := http.DefaultClient.Do(reqMineEmpty)
	if err != nil {
		t.Fatalf("GET my room before create error: %v", err)
	}
	var mineEmptyBody struct {
		Data applantransfer.GetMyRoomResp `json:"data"`
	}
	_ = json.NewDecoder(respMineEmpty.Body).Decode(&mineEmptyBody)
	respMineEmpty.Body.Close()
	if respMineEmpty.StatusCode != http.StatusOK || mineEmptyBody.Data.Room != nil {
		t.Fatalf("GET my room before create = (%d, %+v), want (200, nil)", respMineEmpty.StatusCode, mineEmptyBody.Data.Room)
	}

	reqCreate, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+RoomsPath, nil)
	reqCreate.Header.Set("X-Test-User", "host")
	reqCreate.Header.Set("X-Real-IP", "203.0.113.8")
	respCreate, err := http.DefaultClient.Do(reqCreate)
	if err != nil {
		t.Fatalf("POST create room error: %v", err)
	}
	defer respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusOK {
		t.Fatalf("create room status = %d, want 200", respCreate.StatusCode)
	}
	var createBody struct {
		Code string                        `json:"code"`
		Data applantransfer.CreateRoomResp `json:"data"`
	}
	if err := json.NewDecoder(respCreate.Body).Decode(&createBody); err != nil {
		t.Fatalf("decode create response error: %v", err)
	}
	roomCode := createBody.Data.Code
	if !domain.IsValidRoomCode(roomCode) {
		t.Fatalf("unexpected room code: %q", roomCode)
	}

	reqMineActive, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+MyRoomPath, nil)
	reqMineActive.Header.Set("X-Test-User", "host")
	respMineActive, err := http.DefaultClient.Do(reqMineActive)
	if err != nil {
		t.Fatalf("GET my room after create error: %v", err)
	}
	var mineActiveBody struct {
		Data applantransfer.GetMyRoomResp `json:"data"`
	}
	_ = json.NewDecoder(respMineActive.Body).Decode(&mineActiveBody)
	respMineActive.Body.Close()
	if respMineActive.StatusCode != http.StatusOK || mineActiveBody.Data.Room == nil || mineActiveBody.Data.Room.Code != roomCode {
		t.Fatalf("GET my room after create = (%d, %+v), want code %q", respMineActive.StatusCode, mineActiveBody.Data.Room, roomCode)
	}

	wsBaseURL := "ws" + strings.TrimPrefix(srv.URL, "http") + WSPath + "?room=" + roomCode

	// 3. 异网段请求加入房间被强校验拦截（403 LAN_TRANSFER_LAN_ONLY）
	crossHeader := http.Header{}
	crossHeader.Set("X-Real-IP", "198.51.100.99")
	_, crossResp, err := websocket.DefaultDialer.Dial(wsBaseURL, crossHeader)
	if err == nil {
		t.Fatal("expected cross-network ws dial to fail, got nil")
	}
	if crossResp == nil || crossResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-network status = %v, want 403", crossResp)
	}
	var crossErr api.ResponseErr
	_ = json.NewDecoder(crossResp.Body).Decode(&crossErr)
	crossResp.Body.Close()
	if crossErr.Code != apperr.CodeLanTransferLanOnly {
		t.Fatalf("cross-network error code = %q, want %q", crossErr.Code, apperr.CodeLanTransferLanOnly)
	}

	// 4. 同局域网设备 A 与免登录访客 B 建立 WebSocket 连接
	lanHeader := http.Header{}
	lanHeader.Set("X-Real-IP", "203.0.113.8")
	connA, _, err := websocket.DefaultDialer.Dial(wsBaseURL+"&displayName=A", lanHeader)
	if err != nil {
		t.Fatalf("dial connA error: %v", err)
	}
	defer connA.Close()

	var welcomeA applantransfer.ServerEvent
	if err := connA.ReadJSON(&welcomeA); err != nil {
		t.Fatalf("read welcomeA error: %v", err)
	}
	if welcomeA.Type != applantransfer.EventWelcome || welcomeA.Self == nil || !welcomeA.Self.IsGuest {
		t.Fatalf("unexpected welcomeA: %+v", welcomeA)
	}

	connB, _, err := websocket.DefaultDialer.Dial(wsBaseURL+"&displayName=B", lanHeader)
	if err != nil {
		t.Fatalf("dial connB error: %v", err)
	}
	defer connB.Close()

	var welcomeB applantransfer.ServerEvent
	if err := connB.ReadJSON(&welcomeB); err != nil {
		t.Fatalf("read welcomeB error: %v", err)
	}
	if welcomeB.Type != applantransfer.EventWelcome || len(welcomeB.Peers) != 1 || welcomeB.Peers[0].ID != welcomeA.Self.ID {
		t.Fatalf("unexpected welcomeB: %+v", welcomeB)
	}

	// A 收到 B 加入广播
	var joinedOnA applantransfer.ServerEvent
	if err := connA.ReadJSON(&joinedOnA); err != nil {
		t.Fatalf("read joinedOnA error: %v", err)
	}
	if joinedOnA.Type != applantransfer.EventPeerJoined || joinedOnA.Peer == nil || joinedOnA.Peer.ID != welcomeB.Self.ID {
		t.Fatalf("unexpected joinedOnA: %+v", joinedOnA)
	}

	// 5. A 向 B 转发 WebRTC offer 信令，并发送 activity 心跳
	if err := connA.WriteJSON(map[string]any{
		"type":       "signal",
		"toPeerId":   welcomeB.Self.ID,
		"signalType": "offer",
		"payload":    map[string]string{"type": "offer", "sdp": "v=0"},
	}); err != nil {
		t.Fatalf("write signal error: %v", err)
	}
	if err := connA.WriteJSON(map[string]any{"type": "activity"}); err != nil {
		t.Fatalf("write activity error: %v", err)
	}

	var sigOnB applantransfer.ServerEvent
	if err := connB.ReadJSON(&sigOnB); err != nil {
		t.Fatalf("read signal on B error: %v", err)
	}
	if sigOnB.Type != applantransfer.EventSignal || sigOnB.FromPeerID != welcomeA.Self.ID || sigOnB.SignalType != "offer" {
		t.Fatalf("unexpected signal on B: %+v", sigOnB)
	}

	// 6. 发送二进制帧必须被服务器立即拒绝断连
	if err := connB.WriteMessage(websocket.BinaryMessage, []byte{0x01, 0x02, 0x03}); err != nil {
		t.Fatalf("write binary frame error: %v", err)
	}
	_ = connB.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := connB.ReadMessage(); err == nil {
		t.Fatal("expected binary frame to close websocket connection")
	}

	// 7. 房主解散房间，A 收到 room-closed
	reqClose, _ := http.NewRequestWithContext(context.Background(), http.MethodDelete, srv.URL+"/api/lan-transfer/rooms/"+roomCode, nil)
	reqClose.Header.Set("X-Test-User", "host")
	respClose, err := http.DefaultClient.Do(reqClose)
	if err != nil {
		t.Fatalf("DELETE room error: %v", err)
	}
	respClose.Body.Close()
	if respClose.StatusCode != http.StatusOK {
		t.Fatalf("DELETE room status = %d, want 200", respClose.StatusCode)
	}

	_ = connA.SetReadDeadline(time.Now().Add(2 * time.Second))
	var closedFrame applantransfer.ServerEvent
	for {
		if err := connA.ReadJSON(&closedFrame); err != nil {
			t.Fatalf("expected room-closed frame on A, got err: %v", err)
		}
		if closedFrame.Type == applantransfer.EventRoomClosed {
			break
		}
	}
	if closedFrame.Reason != string(domain.RoomCloseHostClosed) {
		t.Fatalf("room-closed reason = %q, want host_closed", closedFrame.Reason)
	}
}
