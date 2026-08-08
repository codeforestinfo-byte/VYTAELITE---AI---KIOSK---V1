package auth

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/supabase"
)

var (
	JWTSecret    string
	JWTAlgorithm = "HS256"
	JWTAudience  = "authenticated"
)

func Init() {
	JWTSecret = os.Getenv("JWT_SECRET")
}

type Claims struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
	Aud   string `json:"aud"`
	Role  string `json:"role"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
	jwt.RegisteredClaims
}

func CreateAccessToken(userID, email string) (string, error) {
	now := time.Now()
	claims := Claims{
		Sub:   userID,
		Email: email,
		Aud:   JWTAudience,
		Role:  "authenticated",
		Iat:   now.Unix(),
		Exp:   now.Add(1 * time.Hour).Unix(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

func DecodeTokenHS256(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}

func AuthMiddleware(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid authorization format"})
			c.Abort()
			return
		}

		// Method 1: Try HS256 (our self-signed tokens from verify-qr / login-pin)
		claims, err := DecodeTokenHS256(tokenString)
		if err == nil && claims.Sub != "" {
			c.Set("user_id", claims.Sub)
			c.Set("user_email", claims.Email)
			c.Set("user_sub", claims.Sub)
			c.Next()
			return
		}

		// Method 2: Try Supabase client (Supabase-issued tokens from login/register)
		sb := supabase.NewClient()
		user, err := sb.GetUser(tokenString)
		if err == nil && user.ID != "" {
			c.Set("user_id", user.ID)
			c.Set("user_email", user.Email)
			c.Set("user_sub", user.ID)
			c.Next()
			return
		}

		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid token"})
		c.Abort()
	}
}

func GetCurrentUser(c *gin.Context) (string, string) {
	userID, _ := c.Get("user_id")
	email, _ := c.Get("user_email")
	return fmt.Sprintf("%v", userID), fmt.Sprintf("%v", email)
}

func RequireAdmin(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		userIDStr := fmt.Sprintf("%v", userID)

		var role string
		err := db.QueryRow(c.Request.Context(), "SELECT role FROM users WHERE id = $1", userIDStr).Scan(&role)
		if err != nil || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"detail": "Admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}
