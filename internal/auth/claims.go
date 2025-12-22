package auth

import "github.com/golang-jwt/jwt/v5"

// Claims represents the Supabase/GoTrue JWT payload we care about.
type Claims struct {
	Email        string         `json:"email"`
	Phone        string         `json:"phone"`
	Role         string         `json:"role"`
	AppMetadata  map[string]any `json:"app_metadata"`
	UserMetadata map[string]any `json:"user_metadata"`
	jwt.RegisteredClaims
}
