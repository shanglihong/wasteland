package mysql

import (
	"context"
	"errors"
	"fmt"

	mysqldriver "github.com/go-sql-driver/mysql"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"gorm.io/gorm"
)

const mysqlErrCodeDuplicateEntry uint16 = 1062

var _ domainuser.Repository = (*UserRepository)(nil)

// UserRepository 提供基于 MySQL/GORM 的无状态用户聚合仓储实现。
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓储适配器实例。
func NewUserRepository(client *Client) (*UserRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &UserRepository{db: client.DB()}, nil
}

// FindByUserID 按雪花业务标识 user_id 查询用户聚合根及其绑定的第三方身份列表。
func (r *UserRepository) FindByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("mysql user repository is not initialized")
	}

	db := r.db.WithContext(ctx)

	var uDO userDO
	if err := db.Where("user_id = ?", userID).First(&uDO).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainuser.ErrUserNotFound
		}
		return nil, fmt.Errorf("query user by user_id: %w", err)
	}

	var identityDOs []userIdentityDO
	if err := db.Where("user_id = ?", uDO.UserID).Order("id ASC").Find(&identityDOs).Error; err != nil {
		return nil, fmt.Errorf("query user identities by user_id: %w", err)
	}

	var credentialDOs []userCredentialDO
	if err := db.Where("user_id = ?", uDO.UserID).Order("id ASC").Find(&credentialDOs).Error; err != nil {
		return nil, fmt.Errorf("query user credentials by user_id: %w", err)
	}

	var prefDO *userPreferenceDO
	var prefRow userPreferenceDO
	if err := db.Where("user_id = ?", uDO.UserID).First(&prefRow).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("query user preferences by user_id: %w", err)
		}
	} else {
		prefDO = &prefRow
	}

	return toDomainUser(uDO, identityDOs, credentialDOs, prefDO)
}

// FindByIdentity 按第三方身份唯一键 (provider, provider_open_id) 查询关联的用户聚合根。
func (r *UserRepository) FindByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*domainuser.User, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("mysql user repository is not initialized")
	}

	db := r.db.WithContext(ctx)

	var identityDO userIdentityDO
	if err := db.Where("provider = ? AND provider_open_id = ?", string(provider), openID).First(&identityDO).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainuser.ErrUserNotFound
		}
		return nil, fmt.Errorf("query user identity by provider and open_id: %w", err)
	}

	// 通过 FindByUserID 加载主档及全部已绑定渠道，保证返回的 User 聚合根完整。
	return r.FindByUserID(ctx, identityDO.UserID)
}

// Create 在内部数据库事务中原子持久化用户主档及其初始第三方身份绑定记录，全部成功后统一回填自增主键。
func (r *UserRepository) Create(ctx context.Context, u *domainuser.User) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}
	if u == nil {
		return domainuser.ErrInvalidUser
	}

	uDO := toUserDO(u)
	identityIDs := make([]uint64, len(u.Identities))

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&uDO).Error; err != nil {
			if isDuplicateKeyError(err) {
				return domainuser.ErrUserAlreadyExists
			}
			return fmt.Errorf("insert user: %w", err)
		}

		for i := range u.Identities {
			identityDO := toUserIdentityDO(u.Identities[i])
			if err := tx.Create(&identityDO).Error; err != nil {
				if isDuplicateKeyError(err) {
					return domainuser.ErrIdentityAlreadyBound
				}
				return fmt.Errorf("insert user identity: %w", err)
			}
			identityIDs[i] = identityDO.ID
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 事务提交成功后再统一回填自增主键，避免失败回滚时污染调用方内存对象。
	u.ID = uDO.ID
	for i, id := range identityIDs {
		u.Identities[i].ID = id
	}

	return nil
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlErrCodeDuplicateEntry {
		return true
	}
	return false
}
