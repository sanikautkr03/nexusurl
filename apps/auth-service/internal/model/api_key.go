package model

type APIKey struct {
	ID        string `db:"id" json:"id"`
	UserID    string `db:"user_id" json:"user_id"`
	KeyHash   string `db:"key_hash" json:"-"`
	Name      string `db:"name" json:"name"`
	Revoked   bool   `db:"revoked" json:"revoked"`
	CreatedAt int64  `db:"created_at" json:"created_at"`
}
