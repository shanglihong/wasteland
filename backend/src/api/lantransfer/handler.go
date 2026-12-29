package lantransfer

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/shanglihong/wasteland/backend/src/api"
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	applantransfer "github.com/shanglihong/wasteland/backend/src/application/lantransfer"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const (
	// MyRoomPath 查询当前登录用户已创建的活跃房间路由（强制登录，默认受全局 Session 中间件保护）。
	MyRoomPath = "/api/lan-transfer/rooms/mine"
	// RoomsPath 创建局域网互传房间路由（强制登录，默认受全局 Session 中间件保护）。
	RoomsPath = "/api/lan-transfer/rooms"
	// RoomPath 房主解散指定房间路由（强制登录，默认受全局 Session 中间件保护）。
	RoomPath = "/api/lan-transfer/rooms/:code"
	// WSPath 局域网互传 WebSocket 信令路由（公开白名单 + 内部强同局域网 IP 校验 + 可选登录态解析）。
	WSPath = "/api/lan-transfer/ws"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供局域网互传 HTTP 与 WebSocket 驱动层入口，仅依赖应用层服务。
type Handler struct {
	service     applantransfer.Service
	authService appauth.Service
	cookieName  string
	allowDevOrg bool
	logger      *slog.Logger
}

// NewHandler 创建局域网互传 HTTP/WS 处理器。
func NewHandler(
	service applantransfer.Service,
	authService appauth.Service,
	cookieName string,
	ginMode string,
	logger *slog.Logger,
) (*Handler, error) {
	if service == nil {
		return nil, errors.New("lan transfer application service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	mode := strings.ToLower(strings.TrimSpace(ginMode))
	return &Handler{
		service:     service,
		authService: authService,
		cookieName:  strings.TrimSpace(cookieName),
		allowDevOrg: mode == gin.DebugMode || mode == gin.TestMode,
		logger:      logger,
	}, nil
}

// RegisterRoutes 注册局域网互传模块全部路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.GET(MyRoomPath, h.getMyRoom)
	router.POST(RoomsPath, h.createRoom)
	router.DELETE(RoomPath, h.closeRoom)
	router.GET(WSPath, h.connectWS)
}

func (h *Handler) getMyRoom(c *gin.Context) {
	resp, err := h.service.GetMyRoom(c.Request.Context())
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) createRoom(c *gin.Context) {
	resp, err := h.service.CreateRoom(c.Request.Context(), applantransfer.CreateRoomReq{
		ClientIP: c.ClientIP(),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) closeRoom(c *gin.Context) {
	resp, err := h.service.CloseRoom(c.Request.Context(), applantransfer.CloseRoomReq{
		Code: c.Param("code"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) connectWS(c *gin.Context) {
	if !h.checkOrigin(c.Request) {
		api.WriteError(c, apperr.New(http.StatusForbidden, apperr.CodeLanTransferForbidden, "非法请求来源", errors.New("cross-origin websocket rejected")))
		return
	}

	roomCode := c.Query("room")
	clientIP := c.ClientIP()
	if err := h.service.CheckJoinAccess(c.Request.Context(), roomCode, clientIP); err != nil {
		api.WriteError(c, err)
		return
	}

	// 可选解析登录态：已登录强制使用账号身份，未登录按局域网访客处理。
	var (
		userID      string
		isGuest     = true
		displayName = c.Query("displayName")
		avatarURL   string
	)
	if h.authService != nil && h.cookieName != "" {
		if sessionID := apiauth.ReadSessionCookie(c.Request, h.cookieName); sessionID != "" {
			if session, err := h.authService.VerifySession(c.Request.Context(), appauth.VerifySessionReq{
				SessionID: sessionID,
			}); err == nil && session.UserID != "" {
				userID = session.UserID
				isGuest = false
				displayName = session.DisplayName
				avatarURL = session.AvatarURL
			}
		}
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     h.checkOrigin,
	}
	rawConn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Warn("lan transfer websocket upgrade failed", "err", err)
		return
	}

	peerConn := newWSPeerConn(rawConn)
	joinResp, err := h.service.JoinRoom(c.Request.Context(), applantransfer.JoinRoomReq{
		RoomCode:    roomCode,
		ClientIP:    clientIP,
		UserID:      userID,
		IsGuest:     isGuest,
		DisplayName: displayName,
		AvatarURL:   avatarURL,
		DeviceLabel: c.Query("deviceLabel"),
		DeviceType:  c.Query("deviceType"),
		Conn:        peerConn,
	})
	if err != nil {
		peerConn.Close()
		_ = rawConn.Close()
		return
	}

	go peerConn.writeLoop()
	h.readLoop(rawConn, peerConn, joinResp.PeerID)
}

func (h *Handler) readLoop(rawConn *websocket.Conn, peerConn *wsPeerConn, peerID string) {
	defer func() {
		h.service.LeaveRoom(peerID)
		peerConn.Close()
	}()

	rawConn.SetReadLimit(wsMaxMessageBytes)
	_ = rawConn.SetReadDeadline(time.Now().Add(wsPongWait))
	rawConn.SetPongHandler(func(string) error {
		return rawConn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	for {
		msgType, data, err := rawConn.ReadMessage()
		if err != nil {
			return
		}
		// 严格禁止二进制帧，从协议层杜绝任何文件流进入服务器。
		if msgType != websocket.TextMessage {
			h.logger.Warn("lan transfer rejected non-text websocket frame", "peer_id", peerID, "msg_type", msgType)
			return
		}

		var frame wsClientFrame
		if err := json.Unmarshal(data, &frame); err != nil {
			h.sendWSError(peerConn, apperr.Of(apperr.KindLanTransferInvalidSignal, err))
			continue
		}

		switch strings.TrimSpace(frame.Type) {
		case "signal":
			if err := h.service.ForwardSignal(applantransfer.ForwardSignalReq{
				FromPeerID: peerID,
				ToPeerID:   frame.ToPeerID,
				SignalType: frame.SignalType,
				Payload:    frame.Payload,
			}); err != nil {
				h.sendWSError(peerConn, err)
			}
		case "activity":
			h.service.TouchActivity(peerID)
		default:
			h.sendWSError(peerConn, apperr.Of(apperr.KindLanTransferInvalidSignal, errors.New("unsupported client command type")))
		}
	}
}

func (h *Handler) sendWSError(peerConn *wsPeerConn, err error) {
	_, code, message := api.ResolveError(err)
	peerConn.Send(applantransfer.ServerEvent{
		Type:    applantransfer.EventError,
		Code:    code,
		Message: message,
	})
}

func (h *Handler) checkOrigin(r *http.Request) bool {
	if r == nil {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return h.allowDevOrg
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	if strings.EqualFold(parsed.Host, r.Host) {
		return true
	}
	if h.allowDevOrg {
		originHost := stripPort(parsed.Host)
		if originHost == "localhost" || originHost == "127.0.0.1" {
			return true
		}
	}
	return false
}

func stripPort(hostport string) string {
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		return host
	}
	return hostport
}
