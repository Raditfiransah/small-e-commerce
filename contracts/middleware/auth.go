package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	UserIDKey = "user_id"
	RoleKey   = "role"
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// Auth validates the access token created by auth-service.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c)
			return
		}

		claims := Claims{}
		parsed, err := jwt.ParseWithClaims(token, &claims, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(secret), nil
		}, jwt.WithIssuer("orderflow-auth"))
		if err != nil || !parsed.Valid {
			unauthorized(c)
			return
		}

		c.Set(UserIDKey, claims.Subject)
		c.Set(RoleKey, claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		role, exists := c.Get(RoleKey)
		roleName, isString := role.(string)
		if !exists || !isString || !allowed[roleName] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func UserID(c *gin.Context) (string, bool) {
	id, ok := c.Get(UserIDKey)
	value, isString := id.(string)
	return value, ok && isString && value != ""
}

func IsAdmin(c *gin.Context) bool {
	role, ok := c.Get(RoleKey)
	value, isString := role.(string)
	return ok && isString && (value == "ADMIN" || value == "SUPER_ADMIN")
}

// RequireOwner protects routes whose resource owner is present in a path parameter.
// Administrators may access any owner's resource.
func RequireOwner(param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := UserID(c)
		if !ok || (!IsAdmin(c) && c.Param(param) != userID) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return token, token != ""
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
}
