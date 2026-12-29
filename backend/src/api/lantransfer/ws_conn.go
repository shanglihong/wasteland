package lantransfer

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	applantransfer "github.com/shanglihong/wasteland/backend/src/application/lantransfer"
)

const (
	wsMaxMessageBytes = 64 << 10 // 64 KiB
	wsWriteWait       = 10 * time.Second
	wsPongWait        = 60 * time.Second
	wsPingPeriod      = 25 * time.Second
	wsSendQueueSize   = 64
)

type wsClientFrame struct {
	Type       string          `json:"type"`
	ToPeerID   string          `json:"toPeerId"`
	SignalType string          `json:"signalType"`
	Payload    json.RawMessage `json:"payload"`
}

var _ applantransfer.PeerConn = (*wsPeerConn)(nil)

type wsPeerConn struct {
	conn      *websocket.Conn
	sendCh    chan []byte
	closeOnce sync.Once
	closed    bool
	mu        sync.RWMutex
}

func newWSPeerConn(conn *websocket.Conn) *wsPeerConn {
	return &wsPeerConn{
		conn:   conn,
		sendCh: make(chan []byte, wsSendQueueSize),
	}
}

func (c *wsPeerConn) Send(event applantransfer.ServerEvent) bool {
	payload, err := json.Marshal(event)
	if err != nil {
		return false
	}

	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()
		return false
	}
	select {
	case c.sendCh <- payload:
		c.mu.RUnlock()
		return true
	default:
		c.mu.RUnlock()
		// 慢连接出站缓冲已满，主动断开以防止拖垮同房广播。
		c.Close()
		return false
	}
}

func (c *wsPeerConn) Close() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		close(c.sendCh)
		c.mu.Unlock()
	})
}

func (c *wsPeerConn) writeLoop() {
	ticker := time.NewTicker(wsPingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.sendCh:
			_ = c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if !ok {
				_ = c.conn.WriteMessage(
					websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
				)
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
