package database

import (
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
)

func Health(ctx context.Context, db *sqlx.DB) error {
	return db.PingContext(ctx)
}

func IsNoRows(err error) bool {
	return err == sql.ErrNoRows
}
