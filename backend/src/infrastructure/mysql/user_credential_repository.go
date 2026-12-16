package mysql

import (
	"context"
	"errors"
	"fmt"

	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"gorm.io/gorm/clause"
)

// UpsertCredential 按 (user_id, provider) 唯一键幂等写入或更新外部服务凭据记录（更新时保留首次 created_at）。
func (r *UserRepository) UpsertCredential(ctx context.Context, cred *domainuser.Credential) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}
	if cred == nil {
		return domainuser.ErrInvalidCredential
	}

	row := toUserCredentialDO(cred)
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "provider"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"secret_ciphertext", "secret_mask", "updated_at"}),
		}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("upsert user credential: %w", err)
	}

	if row.ID > 0 {
		cred.ID = row.ID
	}
	return nil
}

// DeleteCredential 按 (user_id, provider) 幂等删除外部服务凭据记录。
func (r *UserRepository) DeleteCredential(ctx context.Context, userID string, provider domainuser.CredentialProvider) error {
	if r == nil || r.db == nil {
		return errors.New("mysql user repository is not initialized")
	}

	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND provider = ?", userID, string(provider)).
		Delete(&userCredentialDO{}).Error; err != nil {
		return fmt.Errorf("delete user credential: %w", err)
	}
	return nil
}

// ListActiveCredentialsByProvider 联表查询所有状态为 active 且绑定指定外部渠道的用户凭据记录。
func (r *UserRepository) ListActiveCredentialsByProvider(
	ctx context.Context,
	provider domainuser.CredentialProvider,
) ([]domainuser.Credential, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("mysql user repository is not initialized")
	}

	var rows []userCredentialDO
	err := r.db.WithContext(ctx).
		Model(&userCredentialDO{}).
		Select("user_credentials.*").
		Joins("INNER JOIN users ON users.user_id = user_credentials.user_id").
		Where("user_credentials.provider = ? AND users.status = ?", string(provider), string(domainuser.StatusActive)).
		Order("user_credentials.id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list active user credentials by provider %q: %w", provider, err)
	}

	out := make([]domainuser.Credential, 0, len(rows))
	for _, row := range rows {
		cred, convErr := toDomainCredential(row)
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, cred)
	}
	return out, nil
}
