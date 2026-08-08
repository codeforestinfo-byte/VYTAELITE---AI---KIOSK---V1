package routers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/models"
)

type ProfileRouter struct {
	DB *pgxpool.Pool
}

func NewProfileRouter(db *pgxpool.Pool) *ProfileRouter {
	return &ProfileRouter{DB: db}
}

func parseJSONField(value interface{}) []string {
	if value == nil {
		return []string{}
	}
	switch v := value.(type) {
	case []byte:
		var result []string
		if err := json.Unmarshal(v, &result); err == nil {
			return result
		}
	case string:
		var result []string
		if err := json.Unmarshal([]byte(v), &result); err == nil {
			return result
		}
	case []interface{}:
		var result []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return []string{}
}

func parseGoalItems(value interface{}) []models.GoalItem {
	if value == nil {
		return []models.GoalItem{}
	}
	var raw []json.RawMessage
	switch v := value.(type) {
	case []byte:
		if err := json.Unmarshal(v, &raw); err != nil {
			return []models.GoalItem{}
		}
	case string:
		if err := json.Unmarshal([]byte(v), &raw); err != nil {
			return []models.GoalItem{}
		}
	default:
		return []models.GoalItem{}
	}

	var goals []models.GoalItem
	for _, r := range raw {
		var g models.GoalItem
		if err := json.Unmarshal(r, &g); err == nil {
			goals = append(goals, g)
		}
	}
	return goals
}

func (r *ProfileRouter) GetProfile(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	var id, uid string
	var age *int
	var gender, activityLevel *string
	var heightCm, weightKg, monthlyBudget *float64
	var dietaryPreferences, allergies, sensitivities, digestiveConcerns, lifestyleFactors []byte
	var goalsRaw []byte
	var createdAt, updatedAt *string

	err := r.DB.QueryRow(ctx,
		`SELECT id, user_id, age, gender, height_cm, weight_kg, activity_level, monthly_budget,
		        dietary_preferences, allergies, sensitivities, digestive_concerns, lifestyle_factors, goals,
		        created_at, updated_at
		 FROM wellness_profiles WHERE user_id = $1`, userID).Scan(
		&id, &uid, &age, &gender, &heightCm, &weightKg, &activityLevel, &monthlyBudget,
		&dietaryPreferences, &allergies, &sensitivities, &digestiveConcerns, &lifestyleFactors, &goalsRaw,
		&createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		empty := []string{}
		c.JSON(http.StatusOK, models.WellnessProfileResponse{
			ID:                 "",
			UserID:             userID,
			DietaryPreferences: empty,
			Allergies:          empty,
			Sensitivities:      empty,
			DigestiveConcerns:  empty,
			LifestyleFactors:   empty,
			Goals:              []models.GoalItem{},
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to get profile"})
		return
	}

	goals := parseGoalItems(goalsRaw)

	createdAtStr := ""
	if createdAt != nil {
		createdAtStr = *createdAt
	}
	updatedAtStr := ""
	if updatedAt != nil {
		updatedAtStr = *updatedAt
	}

	c.JSON(http.StatusOK, models.WellnessProfileResponse{
		ID:                 id,
		UserID:             uid,
		Age:                age,
		Gender:             gender,
		HeightCm:           heightCm,
		WeightKg:           weightKg,
		ActivityLevel:      activityLevel,
		MonthlyBudget:      monthlyBudget,
		DietaryPreferences: parseJSONField(dietaryPreferences),
		Allergies:          parseJSONField(allergies),
		Sensitivities:      parseJSONField(sensitivities),
		DigestiveConcerns:  parseJSONField(digestiveConcerns),
		LifestyleFactors:   parseJSONField(lifestyleFactors),
		Goals:              goals,
		CreatedAt:          &createdAtStr,
		UpdatedAt:          &updatedAtStr,
	})
}

func (r *ProfileRouter) UpsertProfile(c *gin.Context) {
	var data models.WellnessProfile
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid request body"})
		return
	}

	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	// Ensure user exists in local DB (auto-create if missing)
	var userExists bool
	_ = r.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", userID).Scan(&userExists)
	if !userExists {
		_, _ = r.DB.Exec(ctx,
			`INSERT INTO users (id, email, hashed_password, full_name) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`,
			userID, "", "supabase_auth_managed", "")
	}

	goalsJSON, _ := json.Marshal(data.Goals)
	dietaryJSON, _ := json.Marshal(data.DietaryPreferences)
	allergiesJSON, _ := json.Marshal(data.Allergies)
	sensitivitiesJSON, _ := json.Marshal(data.Sensitivities)
	digestiveJSON, _ := json.Marshal(data.DigestiveConcerns)
	lifestyleJSON, _ := json.Marshal(data.LifestyleFactors)

	var existingID string
	err := r.DB.QueryRow(ctx, "SELECT id FROM wellness_profiles WHERE user_id = $1", userID).Scan(&existingID)

	if err == nil {
		_, err = r.DB.Exec(ctx, `
			UPDATE wellness_profiles SET
				age = $2, gender = $3, height_cm = $4, weight_kg = $5,
				activity_level = $6, monthly_budget = $7,
				dietary_preferences = $8::jsonb, allergies = $9::jsonb, sensitivities = $10::jsonb,
				digestive_concerns = $11::jsonb, lifestyle_factors = $12::jsonb, goals = $13::jsonb,
				updated_at = NOW()
			WHERE user_id = $1`,
			userID, data.Age, data.Gender, data.HeightCm, data.WeightKg,
			data.ActivityLevel, data.MonthlyBudget,
			string(dietaryJSON), string(allergiesJSON), string(sensitivitiesJSON),
			string(digestiveJSON), string(lifestyleJSON), string(goalsJSON))
	} else {
		_, err = r.DB.Exec(ctx, `
			INSERT INTO wellness_profiles (
				user_id, age, gender, height_cm, weight_kg, activity_level,
				monthly_budget, dietary_preferences, allergies, sensitivities,
				digestive_concerns, lifestyle_factors, goals
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9::jsonb, $10::jsonb, $11::jsonb, $12::jsonb, $13::jsonb)`,
			userID, data.Age, data.Gender, data.HeightCm, data.WeightKg,
			data.ActivityLevel, data.MonthlyBudget,
			string(dietaryJSON), string(allergiesJSON), string(sensitivitiesJSON),
			string(digestiveJSON), string(lifestyleJSON), string(goalsJSON))
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": fmt.Sprintf("Failed to save profile: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile saved successfully"})
}

func (r *ProfileRouter) RegisterRoutes(router *gin.RouterGroup) {
	profileGroup := router.Group("/profile")
	{
		profileGroup.GET("", auth.AuthMiddleware(r.DB), r.GetProfile)
		profileGroup.PUT("", auth.AuthMiddleware(r.DB), r.UpsertProfile)
	}
}
