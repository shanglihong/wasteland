package lantransfer

import (
	"context"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domain "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
)

type stubDomainService struct {
	createRoomFn      func(domain.CreateRoomInput) (domain.Room, error)
	closeRoomFn       func(string, string) error
	checkJoinAccessFn func(string, string) (domain.Room, error)
	joinRoomFn        func(domain.JoinRoomInput) (domain.JoinRoomResult, error)
	forwardSignalFn   func(domain.SignalEnvelope) error
}

func (s *stubDomainService) CreateRoom(in domain.CreateRoomInput) (domain.Room, error) {
	return s.createRoomFn(in)
}
func (s *stubDomainService) GetMyActiveRoom(string) (domain.Room, int, bool) {
	return domain.Room{}, 0, false
}
func (s *stubDomainService) CloseRoom(code, op string) error {
	return s.closeRoomFn(code, op)
}
func (s *stubDomainService) CheckJoinAccess(code, ip string) (domain.Room, error) {
	return s.checkJoinAccessFn(code, ip)
}
func (s *stubDomainService) JoinRoom(in domain.JoinRoomInput) (domain.JoinRoomResult, error) {
	return s.joinRoomFn(in)
}
func (s *stubDomainService) LeaveRoom(string) {}
func (s *stubDomainService) ForwardSignal(env domain.SignalEnvelope) error {
	return s.forwardSignalFn(env)
}
func (s *stubDomainService) TouchActivity(string)      {}
func (s *stubDomainService) SweepInactive(time.Time) int { return 0 }

func TestServiceRequiresAuthAndMapsErrors(t *testing.T) {
	stub := &stubDomainService{
		createRoomFn: func(in domain.CreateRoomInput) (domain.Room, error) {
			return domain.Room{
				Code:          "W8K6M2",
				CreatorUserID: in.CreatorUserID,
				CreatorName:   in.CreatorName,
				CreatedAt:     time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
			}, nil
		},
		closeRoomFn: func(string, string) error {
			return domain.ErrForbidden
		},
		checkJoinAccessFn: func(string, string) (domain.Room, error) {
			return domain.Room{}, domain.ErrLanOnly
		},
		forwardSignalFn: func(domain.SignalEnvelope) error {
			return domain.ErrPeerNotFound
		},
	}

	svc, err := NewService(stub, nil)
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	// 未登录创建房间返回 AUTH_UNAUTHORIZED
	if _, err := svc.CreateRoom(context.Background(), CreateRoomReq{ClientIP: "10.0.0.1"}); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("CreateRoom(unauth) err = %v, want KindAuthUnauthorized", err)
	}

	// 已登录创建房间成功
	authCtx := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		UserID:      "u1",
		DisplayName: "张三",
	})
	resp, err := svc.CreateRoom(authCtx, CreateRoomReq{ClientIP: "10.0.0.1"})
	if err != nil || resp.Code != "W8K6M2" || resp.CreatorName != "张三" {
		t.Fatalf("CreateRoom(auth) = (%+v, %v)", resp, err)
	}

	// 错误映射核验
	if _, err := svc.CloseRoom(authCtx, CloseRoomReq{Code: "W8K6M2"}); !apperr.IsKind(err, apperr.KindLanTransferForbidden) {
		t.Fatalf("CloseRoom() err = %v, want KindLanTransferForbidden", err)
	}
	if err := svc.CheckJoinAccess(context.Background(), "W8K6M2", "1.2.3.4"); !apperr.IsKind(err, apperr.KindLanTransferLanOnly) {
		t.Fatalf("CheckJoinAccess() err = %v, want KindLanTransferLanOnly", err)
	}
	if err := svc.ForwardSignal(ForwardSignalReq{}); !apperr.IsKind(err, apperr.KindLanTransferPeerNotFound) {
		t.Fatalf("ForwardSignal() err = %v, want KindLanTransferPeerNotFound", err)
	}
}
