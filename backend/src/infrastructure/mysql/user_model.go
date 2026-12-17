package mysql

import (
	"fmt"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// userDO 为 users 表的物理落库模型（DO），严格仅含基础列映射，不对外导出。
type userDO struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID      string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_id"`
	DisplayName string    `gorm:"column:display_name;type:varchar(128);not null"`
	AvatarURL   string    `gorm:"column:avatar_url;type:varchar(512);not null"`
	Email       string    `gorm:"column:email;type:varchar(255);not null"`
	Status      string    `gorm:"column:status;type:varchar(32);not null"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (userDO) TableName() string {
	return "users"
}

// userIdentityDO 为 user_identities 表的物理落库模型（DO），严格仅含基础列映射，不对外导出。
type userIdentityDO struct {
	ID                uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID            string    `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_id"`
	Provider          string    `gorm:"column:provider;type:varchar(32);not null;uniqueIndex:uk_provider_open_id"`
	ProviderOpenID    string    `gorm:"column:provider_open_id;type:varchar(128);not null;uniqueIndex:uk_provider_open_id"`
	ProviderUnionID   string    `gorm:"column:provider_union_id;type:varchar(128);not null"`
	ProviderTenantKey string    `gorm:"column:provider_tenant_key;type:varchar(128);not null"`
	CreatedAt         time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt         time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (userIdentityDO) TableName() string {
	return "user_identities"
}

func toUserDO(u *domainuser.User) userDO {
	return userDO{
		ID:          u.ID,
		UserID:      u.UserID,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
		Email:       u.Email,
		Status:      string(u.Status),
		CreatedAt:   u.CreatedAt.UTC(),
		UpdatedAt:   u.UpdatedAt.UTC(),
	}
}

func toUserIdentityDO(identity domainuser.Identity) userIdentityDO {
	return userIdentityDO{
		ID:                identity.ID,
		UserID:            identity.UserID,
		Provider:          string(identity.Provider),
		ProviderOpenID:    identity.OpenID,
		ProviderUnionID:   identity.UnionID,
		ProviderTenantKey: identity.TenantKey,
		CreatedAt:         identity.CreatedAt.UTC(),
		UpdatedAt:         identity.UpdatedAt.UTC(),
	}
}

func toDomainUser(
	uDO userDO,
	identityDOs []userIdentityDO,
	credentialDOs []userCredentialDO,
	prefDO *userPreferenceDO,
) (*domainuser.User, error) {
	status, ok := domainuser.ParseStatus(uDO.Status)
	if !ok {
		return nil, fmt.Errorf("corrupted user record (user_id=%q): unsupported status %q", uDO.UserID, uDO.Status)
	}

	var identities []domainuser.Identity
	if len(identityDOs) > 0 {
		identities = make([]domainuser.Identity, 0, len(identityDOs))
		for _, item := range identityDOs {
			provider, valid := commonauth.ParseProvider(item.Provider)
			if !valid {
				return nil, fmt.Errorf("corrupted user identity record (id=%d): unsupported provider %q", item.ID, item.Provider)
			}
			identity, err := domainuser.NewIdentity(
				item.UserID,
				provider,
				item.ProviderOpenID,
				item.ProviderUnionID,
				item.ProviderTenantKey,
				item.CreatedAt,
				item.UpdatedAt,
			)
			if err != nil {
				return nil, fmt.Errorf("corrupted user identity record (id=%d): %s", item.ID, err.Error())
			}
			identity.ID = item.ID
			identities = append(identities, identity)
		}
	}

	u, err := domainuser.NewUser(
		uDO.UserID,
		uDO.DisplayName,
		uDO.AvatarURL,
		uDO.Email,
		status,
		identities,
		uDO.CreatedAt,
		uDO.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("corrupted user record (user_id=%q): %s", uDO.UserID, err.Error())
	}
	u.ID = uDO.ID
	if len(credentialDOs) > 0 {
		credentials := make([]domainuser.Credential, 0, len(credentialDOs))
		for _, item := range credentialDOs {
			cred, err := toDomainCredential(item)
			if err != nil {
				return nil, err
			}
			credentials = append(credentials, cred)
		}
		u.Credentials = credentials
	}
	if prefDO != nil {
		prefs, err := toDomainPreferences(prefDO)
		if err != nil {
			return nil, err
		}
		u.Preferences = prefs
	}
	if len(u.Credentials) > 0 || prefDO != nil {
		if err := u.Validate(); err != nil {
			return nil, fmt.Errorf("corrupted user record (user_id=%q): %s", uDO.UserID, err.Error())
		}
	}
	return u, nil
}
