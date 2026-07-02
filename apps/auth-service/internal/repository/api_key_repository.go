package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
)

type APIKeyRepository struct {
	db *sqlx.DB
}

func NewAPIKeyRepository(db *sqlx.DB) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

func (r *APIKeyRepository) Create(ctx context.Context, key *model.APIKey) error {
	const insertQuery = `
	INSERT INTO auth_api_keys (id, user_id, key_hash, name, revoked, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, insertQuery, key.ID, key.UserID, key.KeyHash, key.Name, key.Revoked, key.CreatedAt)
	return err
}

func (r *APIKeyRepository) Revoke(ctx context.Context, id string, userID string) error {
	const updateQuery = `
	UPDATE auth_api_keys
	SET revoked = true
	WHERE id = $1 AND user_id = $2
	`
	_, err := r.db.ExecContext(ctx, updateQuery, id, userID)
	return err
}

func (r *APIKeyRepository) FindByID(ctx context.Context, id string, userID string) (*model.APIKey, error) {
	const selectQuery = `
	SELECT id, user_id, key_hash, name, revoked, created_at
	FROM auth_api_keys
	WHERE id = $1 AND user_id = $2
	`
	var key model.APIKey
	if err := r.db.GetContext(ctx, &key, selectQuery, id, userID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &key, nil
}

func (r *APIKeyRepository) FindByHash(ctx context.Context, hash string) (*model.APIKey, error) {
	const selectQuery = `
	SELECT id, user_id, key_hash, name, revoked, created_at
	FROM auth_api_keys
	WHERE key_hash = $1
	`
	var key model.APIKey
	if err := r.db.GetContext(ctx, &key, selectQuery, hash); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &key, nil
}

func (r *APIKeyRepository) FindByUserID(ctx context.Context, userID string) ([]*model.APIKey, error) {
	const selectQuery = `
	SELECT id, user_id, key_hash, name, revoked, created_at
	FROM auth_api_keys
	WHERE user_id = $1
	ORDER BY created_at DESC
	`
	var keys []*model.APIKey
	if err := r.db.SelectContext(ctx, &keys, selectQuery, userID); err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *APIKeyRepository) UpdateKeyHash(ctx context.Context, id string, userID string, hash string) error {
	const updateQuery = `
	UPDATE auth_api_keys
	SET key_hash = $1
	WHERE id = $2 AND user_id = $3
	`
	_, err := r.db.ExecContext(ctx, updateQuery, hash, id, userID)
	return err
}
