package model

type User struct {
	ID             string   `db:"id" json:"id"`
	Email          string   `db:"email" json:"email"`
	PasswordHash   string   `db:"password_hash" json:"-"`
	OrganizationID string   `db:"organization_id" json:"organization_id,omitempty"`
	Role           string   `db:"role" json:"role,omitempty"`
	Permissions    []string `db:"-" json:"permissions,omitempty"`
}
