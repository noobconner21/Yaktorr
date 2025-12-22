package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/noobconner21/yaktorr/internal/auth"
)

const userContextKey = "auth.user"

func RequireAuth(manager *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c.GetHeader("Authorization"))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header missing"})
			return
		}

		claims, err := manager.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.Set(userContextKey, claims)
		c.Next()
	}
}

func extractBearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func UserClaims(c *gin.Context) (*auth.Claims, bool) {
	value, ok := c.Get(userContextKey)
	if !ok {
		return nil, false
	}
	claims, _ := value.(*auth.Claims)
	return claims, claims != nil
}

func MustUserClaims(c *gin.Context) *auth.Claims {
	claims, _ := UserClaims(c)
	return claims
}
