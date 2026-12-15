package mysql

import (
	"fmt"
	"time"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// userCredentialDO 为 user_credentials 表的物理落库模型（DO），仅在包内使用，不对外导出。
type userCredentialDO struct {
	ID               uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID           string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_provider"`
	Provider         string    `gorm:"column:provider;type:varchar(32);not null;uniqueIndex:uk_user_provider"`
	SecretCiphertext string    `gorm:"column:secret_ciphertext;type:varchar(512);not null"`
	SecretMask       string    `gorm:"column:secret_mask;type:varchar(64);not null"`
	CreatedAt        time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt        time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (userCredentialDO) TableName() string {
	return "user_credentials"
}

func toUserCredentialDO(cred *domainuser.Credential) userCredentialDO {
	return userCredentialDO{
		ID:               cred.ID,
		UserID:           cred.UserID,
		Provider:         string(cred.Provider),
		SecretCiphertext: cred.SecretCiphertext,
		SecretMask:       cred.SecretMask,
		CreatedAt:        cred.CreatedAt.UTC(),
		UpdatedAt:        cred.UpdatedAt.UTC(),
	}
}

func toDomainCredential(row userCredentialDO) (domainuser.Credential, error) {
	provider, ok := domainuser.ParseCredentialProvider(row.Provider)
	if !ok {
		return domainuser.Credential{}, fmt.Errorf("corrupted user credential record (id=%d): unsupported provider %q", row.ID, row.Provider)
	}
	cred, err := domainuser.NewCredential(
		row.UserID,
		provider,
		row.SecretCiphertext,
		row.SecretMask,
		row.CreatedAt,
		row.UpdatedAt,
	)
	if err != nil {
		return domainuser.Credential{}, fmt.Errorf("corrupted user credential record (id=%d): %s", row.ID, err.Error())
	}
	cred.ID = row.ID
	return cred, nil
}
