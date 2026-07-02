package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/model"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	const insertQuery = `
	INSERT INTO auth_users (id, email, password_hash, organization_id, role)
	VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, insertQuery, user.ID, user.Email, user.PasswordHash, user.OrganizationID, user.Role)
	return err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	const selectQuery = `
	SELECT id, email, password_hash, organization_id, role
	FROM auth_users
	WHERE email = $1
	`
	var user model.User
	if err := r.db.GetContext(ctx, &user, selectQuery, email); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	const selectQuery = `
	SELECT id, email, password_hash, organization_id, role
	FROM auth_users
	WHERE id = $1
	`
	var user model.User
	if err := r.db.GetContext(ctx, &user, selectQuery, id); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByEmailOrNil(ctx context.Context, email string) (*model.User, error) {
	user, err := r.GetByEmail(ctx, email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	const updateQuery = `
	UPDATE auth_users
	SET email = $1, organization_id = $2
	WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, updateQuery, user.Email, user.OrganizationID, user.ID)
	return err
}
