package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
)

type RefreshTokenRepository struct {
	db *sqlx.DB
}

func NewRefreshTokenRepository(db *sqlx.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Store(ctx context.Context, token *model.RefreshToken) error {
	const insertQuery = `
	INSERT INTO auth_refresh_tokens (id, user_id, token_hash, expires_at, revoked)
	VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, insertQuery, token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.Revoked)
	return err
}

func (r *RefreshTokenRepository) FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	const selectQuery = `
	SELECT id, user_id, token_hash, expires_at, revoked
	FROM auth_refresh_tokens
	WHERE token_hash = $1
	`
	var token model.RefreshToken
	if err := r.db.GetContext(ctx, &token, selectQuery, hash); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, hash string) error {
	const updateQuery = `
	UPDATE auth_refresh_tokens
	SET revoked = true
	WHERE token_hash = $1
	`
	_, err := r.db.ExecContext(ctx, updateQuery, hash)
	return err
}
