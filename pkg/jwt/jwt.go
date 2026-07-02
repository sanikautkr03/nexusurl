package jwt

import (
	"fmt"
	"time"

	jwtLib "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwtLib.RegisteredClaims
	UserID         string   `json:"user_id,omitempty"`
	OrganizationID string   `json:"organization_id,omitempty"`
	Role           string   `json:"role,omitempty"`
	Permissions    []string `json:"permissions,omitempty"`
}

func NewToken(secret, userID, organizationID, role string, permissions []string, duration time.Duration) (string, error) {
	claims := Claims{
		RegisteredClaims: jwtLib.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwtLib.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwtLib.NewNumericDate(time.Now()),
		},
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           role,
		Permissions:    permissions,
	}

	token := jwtLib.NewWithClaims(jwtLib.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseToken(secret, tokenString string) (*Claims, error) {
	claims := &Claims{}
	parser := jwtLib.NewParser()
	_, err := parser.ParseWithClaims(tokenString, claims, func(token *jwtLib.Token) (any, error) {
		if _, ok := token.Method.(*jwtLib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Method.Alg())
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
