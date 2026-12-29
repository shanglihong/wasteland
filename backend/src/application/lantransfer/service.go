package lantransfer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domain "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
)

// Service 定义局域网互传应用层服务契约，供 api 驱动层调用。
type Service interface {
	GetMyRoom(ctx context.Context) (GetMyRoomResp, error)
	CreateRoom(ctx context.Context, req CreateRoomReq) (CreateRoomResp, error)
	CloseRoom(ctx context.Context, req CloseRoomReq) (CloseRoomResp, error)
	CheckJoinAccess(ctx context.Context, roomCode, clientIP string) error
	JoinRoom(ctx context.Context, req JoinRoomReq) (JoinRoomResp, error)
	LeaveRoom(peerID string)
	ForwardSignal(req ForwardSignalReq) error
	TouchActivity(peerID string)
	SweepInactive(now time.Time) int
}

var _ Service = (*serviceImpl)(nil)

type serviceImpl struct {
	domainSvc domain.DomainService
	logger    *slog.Logger
}

// NewService 创建局域网互传应用层服务。
func NewService(domainSvc domain.DomainService, logger *slog.Logger) (Service, error) {
	if domainSvc == nil {
		return nil, errors.New("lan transfer domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &serviceImpl{
		domainSvc: domainSvc,
		logger:    logger,
	}, nil
}

func (s *serviceImpl) GetMyRoom(ctx context.Context) (GetMyRoomResp, error) {
	session, ok := commonauth.SessionFromContext(ctx)
	if !ok || session.UserID == "" {
		return GetMyRoomResp{}, apperr.Of(apperr.KindAuthUnauthorized, errors.New("missing authenticated session"))
	}
	room, peerCount, exists := s.domainSvc.GetMyActiveRoom(session.UserID)
	if !exists {
		return GetMyRoomResp{Room: nil}, nil
	}
	return GetMyRoomResp{
		Room: &MyRoomView{
			Code:        room.Code,
			CreatorName: room.CreatorName,
			PeerCount:   peerCount,
			CreatedAt:   formatRFC3339UTC(room.CreatedAt),
		},
	}, nil
}

func (s *serviceImpl) CreateRoom(ctx context.Context, req CreateRoomReq) (CreateRoomResp, error) {
	session, ok := commonauth.SessionFromContext(ctx)
	if !ok || session.UserID == "" {
		return CreateRoomResp{}, apperr.Of(apperr.KindAuthUnauthorized, errors.New("missing authenticated session"))
	}

	room, err := s.domainSvc.CreateRoom(domain.CreateRoomInput{
		CreatorUserID: session.UserID,
		CreatorName:   session.DisplayName,
		CreatorIP:     req.ClientIP,
	})
	if err != nil {
		return CreateRoomResp{}, mapDomainError(err)
	}

	s.logger.Info("lan transfer room created",
		"room_code", room.Code,
		"user_id", session.UserID,
	)

	return CreateRoomResp{
		Code:        room.Code,
		CreatorName: room.CreatorName,
		CreatedAt:   formatRFC3339UTC(room.CreatedAt),
	}, nil
}

func (s *serviceImpl) CloseRoom(ctx context.Context, req CloseRoomReq) (CloseRoomResp, error) {
	session, ok := commonauth.SessionFromContext(ctx)
	if !ok || session.UserID == "" {
		return CloseRoomResp{}, apperr.Of(apperr.KindAuthUnauthorized, errors.New("missing authenticated session"))
	}

	normalized := domain.NormalizeRoomCode(req.Code)
	if err := s.domainSvc.CloseRoom(normalized, session.UserID); err != nil {
		return CloseRoomResp{}, mapDomainError(err)
	}

	s.logger.Info("lan transfer room closed by host",
		"room_code", normalized,
		"user_id", session.UserID,
	)

	return CloseRoomResp{
		Code:   normalized,
		Closed: true,
	}, nil
}

func (s *serviceImpl) CheckJoinAccess(_ context.Context, roomCode, clientIP string) error {
	if _, err := s.domainSvc.CheckJoinAccess(roomCode, clientIP); err != nil {
		return mapDomainError(err)
	}
	return nil
}

func (s *serviceImpl) JoinRoom(_ context.Context, req JoinRoomReq) (JoinRoomResp, error) {
	if req.Conn == nil {
		return JoinRoomResp{}, apperr.Of(apperr.KindInternal, errors.New("peer connection must not be nil"))
	}
	res, err := s.domainSvc.JoinRoom(domain.JoinRoomInput{
		RoomCode:    req.RoomCode,
		ClientIP:    req.ClientIP,
		UserID:      req.UserID,
		IsGuest:     req.IsGuest,
		DisplayName: req.DisplayName,
		AvatarURL:   req.AvatarURL,
		DeviceLabel: req.DeviceLabel,
		DeviceType:  domain.NormalizeDeviceType(req.DeviceType),
		Conn:        &peerConnAdapter{conn: req.Conn},
	})
	if err != nil {
		return JoinRoomResp{}, mapDomainError(err)
	}

	return JoinRoomResp{
		PeerID: res.Self.ID,
	}, nil
}

func (s *serviceImpl) LeaveRoom(peerID string) {
	s.domainSvc.LeaveRoom(peerID)
}

func (s *serviceImpl) ForwardSignal(req ForwardSignalReq) error {
	err := s.domainSvc.ForwardSignal(domain.SignalEnvelope{
		FromPeerID: req.FromPeerID,
		ToPeerID:   req.ToPeerID,
		SignalType: domain.SignalType(req.SignalType),
		Payload:    req.Payload,
	})
	if err != nil {
		return mapDomainError(err)
	}
	return nil
}

func (s *serviceImpl) TouchActivity(peerID string) {
	s.domainSvc.TouchActivity(peerID)
}

func (s *serviceImpl) SweepInactive(now time.Time) int {
	swept := s.domainSvc.SweepInactive(now)
	if swept > 0 {
		s.logger.Info("lan transfer swept inactive rooms", "count", swept)
	}
	return swept
}

type peerConnAdapter struct {
	conn PeerConn
}

func (a *peerConnAdapter) Send(event domain.ServerEvent) bool {
	return a.conn.Send(toAppServerEvent(event))
}

func (a *peerConnAdapter) Close() {
	a.conn.Close()
}

func toAppServerEvent(event domain.ServerEvent) ServerEvent {
	out := ServerEvent{
		Type: string(event.Type),
	}
	switch event.Type {
	case domain.EventWelcome:
		if event.Self != nil {
			dto := toPeerDTO(*event.Self)
			out.Self = &dto
		}
		if event.Room != nil {
			out.Room = &RoomDTO{
				Code:        event.Room.Code,
				CreatorName: event.Room.CreatorName,
				CreatedAt:   formatRFC3339UTC(event.Room.CreatedAt),
			}
		}
		peers := make([]PeerDTO, 0, len(event.Peers))
		for _, p := range event.Peers {
			peers = append(peers, toPeerDTO(p))
		}
		out.Peers = peers
	case domain.EventPeerJoined:
		if event.Peer != nil {
			dto := toPeerDTO(*event.Peer)
			out.Peer = &dto
		}
	case domain.EventPeerLeft:
		out.PeerID = event.PeerID
	case domain.EventRoomClosed:
		out.Code = event.CloseCode
		out.Reason = string(event.Reason)
	case domain.EventSignal:
		out.FromPeerID = event.FromPeerID
		out.SignalType = string(event.SignalType)
		out.Payload = event.Payload
	case domain.EventError:
		out.Code = event.ErrCode
		out.Message = event.ErrMessage
	}
	return out
}

func toPeerDTO(p domain.Peer) PeerDTO {
	return PeerDTO{
		ID:          p.ID,
		UserID:      p.UserID,
		IsGuest:     p.IsGuest,
		IsHost:      p.IsHost,
		DisplayName: p.DisplayName,
		AvatarURL:   p.AvatarURL,
		DeviceLabel: p.DeviceLabel,
		DeviceType:  string(p.DeviceType),
		JoinedAt:    formatRFC3339UTC(p.JoinedAt),
	}
}

func mapDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidRoomCode):
		return apperr.Of(apperr.KindLanTransferInvalidRoomCode, err)
	case errors.Is(err, domain.ErrRoomNotFound):
		return apperr.Of(apperr.KindLanTransferRoomNotFound, err)
	case errors.Is(err, domain.ErrLanOnly):
		return apperr.Of(apperr.KindLanTransferLanOnly, err)
	case errors.Is(err, domain.ErrForbidden):
		return apperr.Of(apperr.KindLanTransferForbidden, err)
	case errors.Is(err, domain.ErrRoomLimitExceeded):
		return apperr.Of(apperr.KindLanTransferRoomLimitExceeded, err)
	case errors.Is(err, domain.ErrPeerNotFound):
		return apperr.Of(apperr.KindLanTransferPeerNotFound, err)
	case errors.Is(err, domain.ErrInvalidSignal):
		return apperr.Of(apperr.KindLanTransferInvalidSignal, err)
	default:
		return apperr.Of(apperr.KindInternal, err)
	}
}
