package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const defaultSessionTokenBytes = 32

var _ DomainService = (*service)(nil)

type service struct {
	store    SessionStore
	tokenGen TokenGenerator
}

// NewDomainService 创建认证领域服务；若未传入自定义 tokenGen，默认使用 256-bit CSPRNG 生成器。
func NewDomainService(store SessionStore, tokenGen TokenGenerator) DomainService {
	if tokenGen == nil {
		tokenGen = func() (string, error) {
			return utils.GenerateOpaqueToken(defaultSessionTokenBytes)
		}
	}
	return &service{
		store:    store,
		tokenGen: tokenGen,
	}
}

// IssueSession 为指定用户签发高熵不透明会话并写入会话存储。
func (s *service) IssueSession(
	ctx context.Context,
	userID string,
	provider commonauth.Provider,
	profile SessionProfile,
	ttl time.Duration,
	now time.Time,
) (*Session, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("auth session store is not initialized")
	}

	if !utils.IsStrictToken(userID, 0) || !provider.IsValid() || ttl <= 0 {
		return nil, ErrInvalidSession
	}

	now = utils.NowUTCOr(now)

	sessionID, err := s.tokenGen()
	if err != nil {
		return nil, fmt.Errorf("generate session id: %w", err)
	}

	session, err := NewSession(sessionID, userID, provider, profile, now)
	if err != nil {
		return nil, err
	}

	if err := s.store.Save(ctx, session, ttl); err != nil {
		return nil, fmt.Errorf("save auth session: %w", err)
	}
	return session, nil
}

// VerifySession 严格校验并读取有效会话；非法令牌、未命中或存储数据损坏/不匹配均返回 ErrSessionNotFound。
func (s *service) VerifySession(ctx context.Context, sessionID string) (*Session, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("auth session store is not initialized")
	}

	if !utils.IsStrictToken(sessionID, 0) {
		return nil, ErrSessionNotFound
	}

	session, err := s.store.Get(ctx, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) || errors.Is(err, ErrInvalidSession) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("get auth session: %w", err)
	}

	if session == nil || session.ID != sessionID || session.Validate() != nil {
		return nil, ErrSessionNotFound
	}
	return session, nil
}

// RevokeSession 幂等销毁指定会话；空或非法令牌、以及会话本就不存在均视为成功。
func (s *service) RevokeSession(ctx context.Context, sessionID string) error {
	if s == nil || s.store == nil {
		return errors.New("auth session store is not initialized")
	}

	if !utils.IsStrictToken(sessionID, 0) {
		return nil
	}

	if err := s.store.Delete(ctx, sessionID); err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return nil
		}
		return fmt.Errorf("delete auth session: %w", err)
	}
	return nil
}
