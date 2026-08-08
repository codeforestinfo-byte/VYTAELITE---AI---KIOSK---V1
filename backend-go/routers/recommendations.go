package routers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/database"
	"vyta-backend/embeddings"
	"vyta-backend/engine"
	"vyta-backend/models"
)

type RecommendationsRouter struct {
	DB *pgxpool.Pool
}

func NewRecommendationsRouter(db *pgxpool.Pool) *RecommendationsRouter {
	return &RecommendationsRouter{DB: db}
}

func (r *RecommendationsRouter) Generate(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	var age *int
	var gender, activityLevel *string
	var heightCm, weightKg, monthlyBudget *float64
	var dietaryPreferences, allergies, sensitivities, digestiveConcerns, lifestyleFactors []byte
	var goalsRaw []byte

	err := r.DB.QueryRow(ctx,
		`SELECT age, gender, height_cm, weight_kg, activity_level, monthly_budget,
		        dietary_preferences, allergies, sensitivities, digestive_concerns, lifestyle_factors, goals
		 FROM wellness_profiles WHERE user_id = $1`, userID).Scan(
		&age, &gender, &heightCm, &weightKg, &activityLevel, &monthlyBudget,
		&dietaryPreferences, &allergies, &sensitivities, &digestiveConcerns, &lifestyleFactors, &goalsRaw)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Please complete your wellness profile first"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch profile"})
		return
	}

	profile := map[string]interface{}{
		"age":                age,
		"gender":             gender,
		"height_cm":          heightCm,
		"weight_kg":          weightKg,
		"activity_level":     activityLevel,
		"monthly_budget":     monthlyBudget,
		"dietary_preferences": parseJSONArray(dietaryPreferences),
		"allergies":          parseJSONArray(allergies),
		"sensitivities":      parseJSONArray(sensitivities),
		"digestive_concerns": parseJSONArray(digestiveConcerns),
		"lifestyle_factors":  parseJSONArray(lifestyleFactors),
		"goals":              parseGoalArray(goalsRaw),
	}

	// Generate profile embedding
	profileVec := embeddings.EmbedProfile(profile)
	profileEmbeddingStr := embeddings.FormatVectorForPgvector(profileVec)
	_ = database.UpdateProfileEmbedding(userID, profileEmbeddingStr)

	// Backfill missing product embeddings
	missing, _ := database.GetProductsWithoutEmbeddings()
	if len(missing) > 0 {
		var embeddingsList []map[string]string
		for _, prod := range missing {
			vec := embeddings.EmbedProduct(prod)
			embeddingsList = append(embeddingsList, map[string]string{
				"product_id":    fmt.Sprintf("%v", prod["id"]),
				"embedding_str": embeddings.FormatVectorForPgvector(vec),
			})
		}
		_ = database.UpdateAllProductEmbeddings(embeddingsList)
	}

	// Find similar products
	similarProducts, _ := database.FindSimilarProducts(profileEmbeddingStr, 10)
	recommendations := engine.GenerateVectorRecommendations(similarProducts, profile, 5)

	// Fallback to rule-based if no vector results
	if len(recommendations) == 0 {
		var allProducts []map[string]interface{}
		rows, err := r.DB.Query(ctx, "SELECT id, name, description, category, brand, price, image_url, attributes, stock_quantity FROM products ORDER BY name")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, name, description, category, brand, price, imageURL interface{}
				var stockQuantity int
				var attributes json.RawMessage

				err := rows.Scan(&id, &name, &description, &category, &brand, &price, &imageURL, &attributes, &stockQuantity)
				if err != nil {
					continue
				}

				item := map[string]interface{}{
					"id":              fmt.Sprintf("%v", id),
					"name":            name,
					"description":     description,
					"category":        category,
					"brand":           brand,
					"price":           price,
					"image_url":       fmt.Sprintf("%v", imageURL),
					"stock_quantity":  stockQuantity,
				}

				var attrs map[string]interface{}
				if err := json.Unmarshal(attributes, &attrs); err == nil {
					item["attributes"] = attrs
				}

				allProducts = append(allProducts, item)
			}
		}
		recommendations = engine.GenerateRecommendations(profile, allProducts)
	}

	// Build profile summary
	var profileSummaryParts []string
	if goals, ok := profile["goals"].([]interface{}); ok && len(goals) > 0 {
		var goalNames []string
		for _, g := range goals {
			if goalMap, ok := g.(map[string]interface{}); ok {
				if name, ok := goalMap["name"].(string); ok {
					goalNames = append(goalNames, fmt.Sprintf("%s", name))
				}
			}
		}
		if len(goalNames) > 0 {
			profileSummaryParts = append(profileSummaryParts, fmt.Sprintf("Goals: %s", joinStrings(goalNames, ", ")))
		}
	}
	if budget, ok := profile["monthly_budget"].(float64); ok && budget > 0 {
		profileSummaryParts = append(profileSummaryParts, fmt.Sprintf("Budget: $%.2f/mo", budget))
	}

	var profileSummary *string
	if len(profileSummaryParts) > 0 {
		s := joinStrings(profileSummaryParts, " | ")
		profileSummary = &s
	}

	// Save to history
	recommendationsJSON, _ := json.Marshal(recommendations)
	_, _ = r.DB.Exec(ctx,
		`INSERT INTO recommendation_history (user_id, recommendations, profile_summary) VALUES ($1, $2, $3)`,
		userID, recommendationsJSON, profileSummary)

	// Convert to response
	var items []models.RecommendationItem
	for _, rec := range recommendations {
		item := models.RecommendationItem{
			ProductID: fmt.Sprintf("%v", rec["product_id"]),
			Name:      fmt.Sprintf("%v", rec["name"]),
			Brand:     fmt.Sprintf("%v", rec["brand"]),
			Category:  fmt.Sprintf("%v", rec["category"]),
			Price:     rec["price"].(float64),
			Score:     rec["score"].(float64),
			Reason:    fmt.Sprintf("%v", rec["reason"]),
		}
		if imgURL, ok := rec["image_url"].(string); ok {
			item.ImageURL = &imgURL
		}
		items = append(items, item)
	}

	c.JSON(http.StatusOK, models.RecommendationResponse{
		Recommendations: items,
		ProfileSummary:  profileSummary,
	})
}

func (r *RecommendationsRouter) GetHistory(c *gin.Context) {
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	rows, err := r.DB.Query(ctx,
		`SELECT id, recommendations, profile_summary, created_at
		 FROM recommendation_history WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT 50`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch history"})
		return
	}
	defer rows.Close()

	var results []models.RecommendationHistoryItem
	for rows.Next() {
		var id, profileSummary, createdAt sql.NullString
		var recsRaw []byte

		err := rows.Scan(&id, &recsRaw, &profileSummary, &createdAt)
		if err != nil {
			continue
		}

		var recs []models.RecommendationItem
		_ = json.Unmarshal(recsRaw, &recs)

		createdAtStr := ""
		if createdAt.Valid {
			createdAtStr = createdAt.String
		}

		results = append(results, models.RecommendationHistoryItem{
			ID:              id.String,
			Recommendations: recs,
			ProfileSummary:  &profileSummary.String,
			CreatedAt:       createdAtStr,
		})
	}

	if results == nil {
		results = []models.RecommendationHistoryItem{}
	}

	c.JSON(http.StatusOK, results)
}

func (r *RecommendationsRouter) GetSessionDetail(c *gin.Context) {
	sessionID := c.Param("session_id")
	userID, _ := auth.GetCurrentUser(c)
	ctx := context.Background()

	var id, profileSummary sql.NullString
	var createdAt sql.NullTime
	var recsRaw []byte

	err := r.DB.QueryRow(ctx,
		`SELECT id, recommendations, profile_summary, created_at
		 FROM recommendation_history WHERE id = $1 AND user_id = $2`,
		sessionID, userID).Scan(&id, &recsRaw, &profileSummary, &createdAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Session not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch session"})
		return
	}

	var recs []models.RecommendationItem
	_ = json.Unmarshal(recsRaw, &recs)

	createdAtStr := ""
	if createdAt.Valid {
		createdAtStr = createdAt.Time.Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, models.RecommendationHistoryItem{
		ID:              id.String,
		Recommendations: recs,
		ProfileSummary:  &profileSummary.String,
		CreatedAt:       createdAtStr,
	})
}

func (r *RecommendationsRouter) RegisterRoutes(router *gin.RouterGroup) {
	recGroup := router.Group("/recommendations")
	{
		recGroup.POST("/generate", auth.AuthMiddleware(r.DB), r.Generate)
		recGroup.GET("/history", auth.AuthMiddleware(r.DB), r.GetHistory)
		recGroup.GET("/history/:session_id", auth.AuthMiddleware(r.DB), r.GetSessionDetail)
	}
}

// Helpers

func parseJSONArray(data []byte) []string {
	if data == nil {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal(data, &result); err != nil {
		return []string{}
	}
	return result
}

func parseGoalArray(data []byte) []interface{} {
	if data == nil {
		return []interface{}{}
	}
	var result []interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return []interface{}{}
	}
	return result
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
