package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/noobconner21/yaktorr/internal/config"
)

// Manager validates JWTs issued by Supabase.
type Manager struct {
	secret   []byte
	audience string
}

func NewManager(cfg *config.Config) (*Manager, error) {
	secret := strings.TrimSpace(cfg.SupabaseJWTSecret)
	if len(secret) == 0 {
		return nil, errors.New("supabase jwt secret cannot be empty")
	}

	return &Manager{
		secret:   []byte(secret),
		audience: cfg.SupabaseAudience,
	}, nil
}

// ParseToken verifies and returns the Supabase claims embedded in the token string.
func (m *Manager) ParseToken(tokenString string) (*Claims, error) {
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return nil, errors.New("token not provided")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %s", token.Method.Alg())
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid jwt claims")
	}

	if m.audience != "" {
		match := false
		for _, aud := range claims.Audience {
			if aud == m.audience {
				match = true
				break
			}
		}
		if !match {
			return nil, fmt.Errorf("invalid audience, expected %s", m.audience)
		}
	}

	return claims, nil
}
