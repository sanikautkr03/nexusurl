package database

import (
	"context"
	"github.com/jmoiron/sqlx"
)

func Transaction[T any](ctx context.Context, db *sqlx.DB, fn func(*sqlx.Tx) (T, error)) (T, error) {
	tx, err := db.BeginTxx(ctx, nil)
	var zero T
	if err != nil {
		return zero, err
	}

	result, err := fn(tx)
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return zero, rollbackErr
		}
		return zero, err
	}

	if err := tx.Commit(); err != nil {
		return zero, err
	}
	return result, nil
}
