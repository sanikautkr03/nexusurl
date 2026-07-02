package model

type RefreshToken struct {
	ID        string `db:"id" json:"id"`
	UserID    string `db:"user_id" json:"user_id"`
	TokenHash string `db:"token_hash" json:"-"`
	ExpiresAt int64  `db:"expires_at" json:"expires_at"`
	Revoked   bool   `db:"revoked" json:"revoked"`
}
