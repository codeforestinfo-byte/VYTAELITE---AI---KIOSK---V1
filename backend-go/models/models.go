package models

import "time"

type UserRegister struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	FullName string `json:"full_name"`
}

type UserLogin struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type GoogleSignInRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type FirebaseLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func NewTokenResponse(token string) TokenResponse {
	return TokenResponse{
		AccessToken: token,
		TokenType:   "bearer",
	}
}

type GoalItem struct {
	Name     string `json:"name"`
	Priority string `json:"priority"`
}

type WellnessProfile struct {
	Age                 *int      `json:"age"`
	Gender              *string   `json:"gender"`
	HeightCm            *float64  `json:"height_cm"`
	WeightKg            *float64  `json:"weight_kg"`
	ActivityLevel       *string   `json:"activity_level"`
	MonthlyBudget       *float64  `json:"monthly_budget"`
	DietaryPreferences  []string  `json:"dietary_preferences"`
	Allergies           []string  `json:"allergies"`
	Sensitivities       []string  `json:"sensitivities"`
	DigestiveConcerns   []string  `json:"digestive_concerns"`
	LifestyleFactors    []string  `json:"lifestyle_factors"`
	Goals               []GoalItem `json:"goals"`
}

type WellnessProfileResponse struct {
	ID                 string     `json:"id"`
	UserID             string     `json:"user_id"`
	Age                *int       `json:"age"`
	Gender             *string    `json:"gender"`
	HeightCm           *float64   `json:"height_cm"`
	WeightKg           *float64   `json:"weight_kg"`
	ActivityLevel      *string    `json:"activity_level"`
	MonthlyBudget      *float64   `json:"monthly_budget"`
	DietaryPreferences []string   `json:"dietary_preferences"`
	Allergies          []string   `json:"allergies"`
	Sensitivities      []string   `json:"sensitivities"`
	DigestiveConcerns  []string   `json:"digestive_concerns"`
	LifestyleFactors   []string   `json:"lifestyle_factors"`
	Goals              []GoalItem `json:"goals"`
	CreatedAt          *string    `json:"created_at"`
	UpdatedAt          *string    `json:"updated_at"`
}

type RecommendationItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Brand     string  `json:"brand"`
	Category  string  `json:"category"`
	Price     float64 `json:"price"`
	ImageURL  *string `json:"image_url"`
	Score     float64 `json:"score"`
	Reason    string  `json:"reason"`
}

type RecommendationResponse struct {
	Recommendations []RecommendationItem `json:"recommendations"`
	ProfileSummary  *string              `json:"profile_summary"`
}

type ProductResponse struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Description    *string                `json:"description"`
	Category       string                 `json:"category"`
	Brand          *string                `json:"brand"`
	Price          float64                `json:"price"`
	ImageURL       *string                `json:"image_url"`
	Attributes     map[string]interface{} `json:"attributes"`
	SKU            *string                `json:"sku"`
	StockQuantity  int                    `json:"stock_quantity"`
	ReorderLevel   int                    `json:"reorder_level"`
	CostPrice      *float64              `json:"cost_price"`
	Supplier       *string                `json:"supplier"`
	IsActive       bool                   `json:"is_active"`
}

type InventoryTransaction struct {
	ID              string  `json:"id"`
	ProductID       string  `json:"product_id"`
	QuantityChange  int     `json:"quantity_change"`
	TransactionType string  `json:"transaction_type"`
	Reason          *string `json:"reason"`
	CreatedAt       *string `json:"created_at"`
	CreatedBy       *string `json:"created_by"`
}

type InventoryAdjustmentRequest struct {
	ProductID       string  `json:"product_id" binding:"required"`
	QuantityChange  int     `json:"quantity_change" binding:"required"`
	Reason          *string `json:"reason"`
	TransactionType string  `json:"transaction_type" binding:"required"`
}

type InventoryInfo struct {
	ProductID      string `json:"product_id"`
	Name           string `json:"name"`
	SKU            *string `json:"sku"`
	StockQuantity  int    `json:"stock_quantity"`
	ReorderLevel   int    `json:"reorder_level"`
	IsActive       bool   `json:"is_active"`
}

type SetPinRequest struct {
	PIN string `json:"pin" binding:"required"`
}

type LoginPinRequest struct {
	Email string `json:"email" binding:"required"`
	PIN   string `json:"pin" binding:"required"`
}

type QrTokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

type PermanentQrResponse struct {
	Token     string `json:"token"`
	CreatedAt string `json:"created_at"`
}

type QrVerifyRequest struct {
	Token string `json:"token" binding:"required"`
}

type QrVerifyResponse struct {
	AccessToken string `json:"access_token"`
	UserID      string `json:"user_id"`
	Email       string `json:"email"`
	RequiresPin bool   `json:"requires_pin"`
}

type MyQrResponse struct {
	Exists        bool    `json:"exists"`
	Token         *string `json:"token"`
	CreatedAt     *string `json:"created_at"`
	ScanCount     int     `json:"scan_count"`
	LastScannedAt *string `json:"last_scanned_at"`
}

type RecommendationHistoryItem struct {
	ID              string               `json:"id"`
	Recommendations []RecommendationItem `json:"recommendations"`
	ProfileSummary  *string              `json:"profile_summary"`
	CreatedAt       string               `json:"created_at"`
}

type UserProfileResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FullName    *string `json:"full_name"`
	IsActive    bool   `json:"is_active"`
	HasProfile  bool   `json:"has_profile"`
	HasPin      bool   `json:"has_pin"`
}

type AdvertisementCreate struct {
	Title            string `json:"title" binding:"required"`
	MediaType        string `json:"media_type"`
	DurationSeconds  int    `json:"duration_seconds"`
	IsActive         bool   `json:"is_active"`
	ShowImmediately  bool   `json:"show_immediately"`
	StartDate        *string `json:"start_date"`
	EndDate          *string `json:"end_date"`
	Priority         int    `json:"priority"`
}

type AdvertisementUpdate struct {
	Title            *string `json:"title"`
	MediaType        *string `json:"media_type"`
	DurationSeconds  *int    `json:"duration_seconds"`
	IsActive         *bool   `json:"is_active"`
	ShowImmediately  *bool   `json:"show_immediately"`
	StartDate        *string `json:"start_date"`
	EndDate          *string `json:"end_date"`
	Priority         *int    `json:"priority"`
}

type AdvertisementResponse struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	MediaType       string  `json:"media_type"`
	ImageID         *string `json:"image_id"`
	VideoID         *string `json:"video_id"`
	ImageURL        *string `json:"image_url"`
	VideoURL        *string `json:"video_url"`
	DurationSeconds int     `json:"duration_seconds"`
	IsActive        bool    `json:"is_active"`
	ShowImmediately bool    `json:"show_immediately"`
	StartDate       *string `json:"start_date"`
	EndDate         *string `json:"end_date"`
	Priority        int     `json:"priority"`
	CreatedAt       *string `json:"created_at"`
	UpdatedAt       *string `json:"updated_at"`
}

type ErrorResponse struct {
	Detail string `json:"detail"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type VerifyPhoneRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type ResetPasswordPhoneRequest struct {
	ResetToken string `json:"reset_token" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type UserContext struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
}

func PtrString(s string) *string {
	return &s
}

func PtrInt(i int) *int {
	return &i
}

func PtrFloat64(f float64) *float64 {
	return &f
}

func FormatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

func DerefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func DerefFloat64(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func DerefInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}
