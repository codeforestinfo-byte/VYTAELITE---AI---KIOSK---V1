package routers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/models"
	"vyta-backend/supabase"
)

type AuthRouter struct {
	DB *pgxpool.Pool
}

func NewAuthRouter(db *pgxpool.Pool) *AuthRouter {
	return &AuthRouter{DB: db}
}

func hashPin(pin string) string {
	h := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(h[:])
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (r *AuthRouter) Register(c *gin.Context) {
	var data models.UserRegister
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	sb := supabase.NewClient()
	resp, err := sb.SignUp(data.Email, data.Password, data.FullName)
	if err != nil {
		if strings.Contains(err.Error(), "already registered") {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Email already registered"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	if resp.User != nil {
		ctx := context.Background()
		_, err := r.DB.Exec(ctx,
			`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`,
			resp.User.ID, data.Email, "supabase_auth_managed", data.FullName)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Failed to create user"})
			return
		}
	}

	token := resp.GetAccessToken()
	if token != "" {
		c.JSON(http.StatusOK, models.NewTokenResponse(token))
		return
	}

	// Try to sign in after registration
	loginResp, err := sb.SignInWithPassword(data.Email, data.Password)
	if err == nil && loginResp.GetAccessToken() != "" {
		c.JSON(http.StatusOK, models.NewTokenResponse(loginResp.GetAccessToken()))
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"detail": "Registration failed. Please try logging in."})
}

func (r *AuthRouter) Login(c *gin.Context) {
	var data models.UserLogin
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	sb := supabase.NewClient()
	resp, err := sb.SignInWithPassword(data.Email, data.Password)
	if err != nil || resp.GetAccessToken() == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid credentials"})
		return
	}

	if resp.User != nil {
		ctx := context.Background()
		fullName := ""
		if resp.User.UserData != nil {
			if fn, ok := resp.User.UserData["full_name"].(string); ok {
				fullName = fn
			}
		}
		_, _ = r.DB.Exec(ctx,
			`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE SET full_name = COALESCE(NULLIF(EXCLUDED.full_name, ''), users.full_name)`,
			resp.User.ID, data.Email, "supabase_auth_managed", fullName)
	}

	c.JSON(http.StatusOK, models.NewTokenResponse(resp.GetAccessToken()))
}

func (r *AuthRouter) GoogleLogin(c *gin.Context) {
	var data models.GoogleSignInRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	sb := supabase.NewClient()
	resp, err := sb.ExchangeIDToken(data.IDToken, "google")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": fmt.Sprintf("Google authentication failed: %s", err.Error())})
		return
	}

	if resp.GetAccessToken() == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Google authentication failed"})
		return
	}

	userInfo := resp.User
	if userInfo != nil {
		ctx := context.Background()
		fullName := ""
		if userInfo.UserData != nil {
			if fn, ok := userInfo.UserData["full_name"].(string); ok {
				fullName = fn
			}
		}
		_, _ = r.DB.Exec(ctx,
			`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE SET full_name = COALESCE(EXCLUDED.full_name, users.full_name)`,
			userInfo.ID, userInfo.Email, "supabase_google_auth", fullName)
	}

	c.JSON(http.StatusOK, models.NewTokenResponse(resp.GetAccessToken()))
}

func (r *AuthRouter) FirebaseLogin(c *gin.Context) {
	var data models.FirebaseLoginRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	sb := supabase.NewClient()
	resp, err := sb.ExchangeIDToken(data.IDToken, "firebase")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": fmt.Sprintf("Firebase authentication failed: %s", err.Error())})
		return
	}

	if resp.GetAccessToken() == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Firebase authentication failed"})
		return
	}

	userInfo := resp.User
	if userInfo != nil {
		ctx := context.Background()
		fullName := ""
		if userInfo.UserData != nil {
			if fn, ok := userInfo.UserData["full_name"].(string); ok {
				fullName = fn
			}
			if fullName == "" {
				if dn, ok := userInfo.UserData["display_name"].(string); ok {
					fullName = dn
				}
			}
		}
		_, _ = r.DB.Exec(ctx,
			`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE SET full_name = COALESCE(EXCLUDED.full_name, users.full_name)`,
			userInfo.ID, userInfo.Email, "firebase_auth_managed", fullName)
	}

	c.JSON(http.StatusOK, models.NewTokenResponse(resp.GetAccessToken()))
}

func (r *AuthRouter) SetPin(c *gin.Context) {
	var data models.SetPinRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	if data.PIN == "" || len(data.PIN) < 4 || len(data.PIN) > 6 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "PIN must be 4-6 digits"})
		return
	}

	userID, _ := auth.GetCurrentUser(c)
	pinHash := hashPin(data.PIN)

	ctx := context.Background()
	var existingID string
	err := r.DB.QueryRow(ctx, "SELECT id FROM user_pins WHERE user_id = $1", userID).Scan(&existingID)
	if err == sql.ErrNoRows {
		_, err = r.DB.Exec(ctx, "INSERT INTO user_pins (user_id, pin_hash) VALUES ($1, $2)", userID, pinHash)
	} else if err == nil {
		_, err = r.DB.Exec(ctx, "UPDATE user_pins SET pin_hash = $2, updated_at = NOW() WHERE user_id = $1", userID, pinHash)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to set PIN"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PIN set successfully"})
}

func (r *AuthRouter) LoginPin(c *gin.Context) {
	var data models.LoginPinRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	pinHash := hashPin(data.PIN)

	ctx := context.Background()
	var uid, email string
	err := r.DB.QueryRow(ctx,
		`SELECT up.user_id, u.email
		 FROM user_pins up
		 JOIN users u ON u.id = up.user_id
		 WHERE up.user_id = (SELECT id FROM users WHERE email = $1)
		 AND up.pin_hash = $2`, data.Email, pinHash).Scan(&uid, &email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid email or PIN"})
		return
	}

	token, err := auth.CreateAccessToken(uid, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.NewTokenResponse(token))
}

func (r *AuthRouter) GenerateQR(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate QR"})
		return
	}

	expiresAt := time.Now().UTC().Add(60 * time.Second)

	ctx := context.Background()
	_, _ = r.DB.Exec(ctx, "UPDATE qr_codes SET used = TRUE WHERE user_id = $1 AND used = FALSE", userID)
	_, err = r.DB.Exec(ctx, "INSERT INTO qr_codes (user_id, token, expires_at) VALUES ($1, $2, $3)", userID, token, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate QR"})
		return
	}

	c.JSON(http.StatusOK, models.QrTokenResponse{
		Token:     token,
		ExpiresAt: expiresAt.Format(time.RFC3339),
	})
}

func (r *AuthRouter) GeneratePermanentQR(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate QR"})
		return
	}

	ctx := context.Background()
	var existingID string
	err = r.DB.QueryRow(ctx,
		"SELECT id FROM qr_codes WHERE user_id = $1 AND is_permanent = TRUE", userID).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Permanent QR already exists. Revoke it first."})
		return
	}

	_, err = r.DB.Exec(ctx,
		`INSERT INTO qr_codes (user_id, token, expires_at, is_permanent) VALUES ($1, $2, NULL, TRUE)`, userID, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate permanent QR"})
		return
	}

	c.JSON(http.StatusOK, models.PermanentQrResponse{
		Token:     token,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

func (r *AuthRouter) RevokeQR(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	_, err := r.DB.Exec(ctx, "DELETE FROM qr_codes WHERE user_id = $1 AND is_permanent = TRUE", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to revoke QR"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Permanent QR revoked successfully"})
}

func (r *AuthRouter) GetMyQR(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	var token, createdAtStr, lastScannedStr *string
	var scanCount int

	err := r.DB.QueryRow(ctx,
		`SELECT token, created_at, scan_count, last_scanned_at
		 FROM qr_codes WHERE user_id = $1 AND is_permanent = TRUE`, userID).Scan(
		&token, &createdAtStr, &scanCount, &lastScannedStr)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusOK, models.MyQrResponse{Exists: false, ScanCount: 0})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to get QR info"})
		return
	}

	c.JSON(http.StatusOK, models.MyQrResponse{
		Exists:        true,
		Token:         token,
		CreatedAt:     createdAtStr,
		ScanCount:     scanCount,
		LastScannedAt: lastScannedStr,
	})
}

func (r *AuthRouter) VerifyQR(c *gin.Context) {
	var data models.QrVerifyRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	ctx := context.Background()

	var userID, email string
	var expiresAt *time.Time
	var isPermanent bool

	err := r.DB.QueryRow(ctx,
		`SELECT qc.user_id, qc.expires_at, qc.is_permanent, u.email
		 FROM qr_codes qc JOIN users u ON u.id = qc.user_id
		 WHERE qc.token = $1 AND qc.used = FALSE`, data.Token).Scan(
		&userID, &expiresAt, &isPermanent, &email)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid or expired QR token"})
		return
	}

	if !isPermanent {
		if expiresAt == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "QR token expired"})
			return
		}
		if expiresAt.Before(time.Now().UTC()) {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "QR token expired"})
			return
		}
	}

	if isPermanent {
		_, _ = r.DB.Exec(ctx,
			`UPDATE qr_codes SET scan_count = scan_count + 1, last_scanned_at = NOW() WHERE token = $1`, data.Token)
	} else {
		_, _ = r.DB.Exec(ctx, "UPDATE qr_codes SET used = TRUE WHERE token = $1", data.Token)
	}

	// Audit log
	clientIP := c.GetHeader("X-Forwarded-For")
	if clientIP != "" {
		clientIP = strings.Split(clientIP, ",")[0]
	} else {
		clientIP = c.ClientIP()
	}
	tokenPreview := data.Token
	if len(tokenPreview) > 16 {
		tokenPreview = tokenPreview[:16] + "..."
	}
	_, _ = r.DB.Exec(ctx,
		`INSERT INTO qr_scan_audit (user_id, qr_type, token_used, kiosk_ip, success) VALUES ($1, $2, $3, $4, TRUE)`,
		userID, "permanent", tokenPreview, clientIP)

	if isPermanent {
		c.JSON(http.StatusOK, models.QrVerifyResponse{
			AccessToken: "",
			UserID:      userID,
			Email:       email,
			RequiresPin: true,
		})
		return
	}

	token, err := auth.CreateAccessToken(userID, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to create token"})
		return
	}

	c.JSON(http.StatusOK, models.QrVerifyResponse{
		AccessToken: token,
		UserID:      userID,
		Email:       email,
		RequiresPin: false,
	})
}

func (r *AuthRouter) ForgotPassword(c *gin.Context) {
	var data models.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Email is required"})
		return
	}

	sb := supabase.NewClient()
	_ = sb.ResetPasswordEmail(data.Email)

	c.JSON(http.StatusOK, gin.H{"message": "If the email exists, a reset link has been sent"})
}

func (r *AuthRouter) ResetPassword(c *gin.Context) {
	var data models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Token and password are required"})
		return
	}

	if len(data.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Password must be at least 8 characters"})
		return
	}

	sb := supabase.NewClient()
	if err := sb.UpdatePassword(data.Token, data.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid or expired reset token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}

func (r *AuthRouter) GetCurrentUserInfo(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	var id, email, fullName sql.NullString
	var isActive bool
	err := r.DB.QueryRow(ctx,
		"SELECT id, email, full_name, is_active FROM users WHERE id = $1", userID).Scan(
		&id, &email, &fullName, &isActive)

	if err != nil {
		sb := supabase.NewClient()
		authHeader := c.GetHeader("Authorization")
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		user, supaErr := sb.GetUser(tokenString)
		if supaErr == nil && user != nil {
			_, _ = r.DB.Exec(ctx,
				`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4)
				 ON CONFLICT (id) DO NOTHING`,
				user.ID, user.Email, "supabase_auth_managed", "")
			id = sql.NullString{String: user.ID, Valid: true}
			email = sql.NullString{String: user.Email, Valid: true}
			fullName = sql.NullString{String: "", Valid: true}
			isActive = true
		} else {
			c.JSON(http.StatusNotFound, gin.H{"detail": "User not found"})
			return
		}
	}

	var hasProfile bool
	_ = r.DB.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM wellness_profiles WHERE user_id = $1)", userID).Scan(&hasProfile)

	var hasPin bool
	_ = r.DB.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM user_pins WHERE user_id = $1)", userID).Scan(&hasPin)

	c.JSON(http.StatusOK, models.UserProfileResponse{
		ID:         id.String,
		Email:      email.String,
		FullName:   &fullName.String,
		IsActive:   isActive,
		HasProfile: hasProfile,
		HasPin:     hasPin,
	})
}

func (r *AuthRouter) VerifyPhoneOTP(c *gin.Context) {
	var data models.VerifyPhoneRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "ID token is required"})
		return
	}

	claims, err := auth.VerifyFirebaseIDToken(data.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Invalid or expired verification: " + err.Error()})
		return
	}

	phone := claims.Phone
	if phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "No phone number found in token"})
		return
	}

	// Find user by phone number in our database
	var userID, email sql.NullString
	ctx := context.Background()
	err = r.DB.QueryRow(ctx,
		"SELECT id, email FROM users WHERE phone = $1", phone).Scan(&userID, &email)
	if err != nil {
		// Try Supabase user lookup by email from token
		if claims.Email != "" {
			err = r.DB.QueryRow(ctx,
				"SELECT id, email FROM users WHERE email = $1", claims.Email).Scan(&userID, &email)
		}
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"detail": "No account found with this phone number"})
			return
		}
	}

	// Generate a short-lived reset token
	resetToken := fmt.Sprintf("%d_%s", time.Now().UnixNano(), generateRandomString(32))

	// Store reset token with expiry (15 minutes)
	_, err = r.DB.Exec(ctx,
		`INSERT INTO password_reset_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)
		 ON CONFLICT (user_id) DO UPDATE SET token = $2, expires_at = $3`,
		userID.String, resetToken, time.Now().Add(15*time.Minute))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to generate reset token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reset_token": resetToken,
		"email":       email.String,
	})
}

func (r *AuthRouter) ResetPasswordPhone(c *gin.Context) {
	var data models.ResetPasswordPhoneRequest
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Reset token and password are required"})
		return
	}

	if len(data.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Password must be at least 8 characters"})
		return
	}

	ctx := context.Background()
	var userID string
	err := r.DB.QueryRow(ctx,
		"SELECT user_id FROM password_reset_tokens WHERE token = $1 AND expires_at > NOW()",
		data.ResetToken).Scan(&userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid or expired reset token"})
		return
	}

	// Get user's Supabase auth ID
	var supabaseID string
	err = r.DB.QueryRow(ctx,
		"SELECT id FROM users WHERE id = $1", userID).Scan(&supabaseID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "User not found"})
		return
	}

	// Update password via Supabase
	sb := supabase.NewAdminClient()
	if err := sb.UpdatePassword(data.ResetToken, data.Password); err != nil {
		// Try using the Supabase admin API to update password
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Failed to update password. Please try again."})
		return
	}

	// Delete used reset token
	_, _ = r.DB.Exec(ctx, "DELETE FROM password_reset_tokens WHERE token = $1", data.ResetToken)

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}

func generateRandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[idx.Int64()]
	}
	return string(b)
}

func (r *AuthRouter) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", r.Register)
		authGroup.POST("/login", r.Login)
		authGroup.POST("/google", r.GoogleLogin)
		authGroup.POST("/firebase-login", r.FirebaseLogin)
		authGroup.POST("/set-pin", auth.AuthMiddleware(r.DB), r.SetPin)
		authGroup.POST("/login-pin", r.LoginPin)
		authGroup.POST("/generate-qr", auth.AuthMiddleware(r.DB), r.GenerateQR)
		authGroup.POST("/generate-permanent-qr", auth.AuthMiddleware(r.DB), r.GeneratePermanentQR)
		authGroup.POST("/revoke-qr", auth.AuthMiddleware(r.DB), r.RevokeQR)
		authGroup.GET("/my-qr", auth.AuthMiddleware(r.DB), r.GetMyQR)
		authGroup.POST("/verify-qr", r.VerifyQR)
		authGroup.POST("/forgot-password", r.ForgotPassword)
		authGroup.POST("/reset-password", r.ResetPassword)
		authGroup.POST("/verify-phone", r.VerifyPhoneOTP)
		authGroup.POST("/reset-password-phone", r.ResetPasswordPhone)
		authGroup.GET("/me", auth.AuthMiddleware(r.DB), r.GetCurrentUserInfo)
	}
}
