package engine

import (
	"testing"
)

func TestGenerateRecommendations(t *testing.T) {
	profile := map[string]interface{}{
		"goals": []interface{}{
			map[string]interface{}{"name": "muscle_gain", "priority": "high"},
		},
		"monthly_budget": 50.0,
		"dietary_preferences": []interface{}{},
		"allergies":          []interface{}{},
		"sensitivities":      []interface{}{},
		"digestive_concerns": []interface{}{},
	}

	products := []map[string]interface{}{
		{
			"id":          "1",
			"name":        "Whey Protein",
			"brand":       "Optimum",
			"category":    "protein",
			"price":       29.99,
			"image_url":   "http://example.com/img.jpg",
			"stock_quantity": 10,
			"attributes": map[string]interface{}{
				"benefits":    []interface{}{"muscle_recovery"},
				"allergens":   []interface{}{},
				"contains_whey": false,
				"contains_lactose": false,
				"contains_gluten": false,
			},
		},
		{
			"id":          "2",
			"name":        "Pre-Workout",
			"brand":       "BSN",
			"category":    "pre_workout",
			"price":       39.99,
			"image_url":   "http://example.com/img2.jpg",
			"stock_quantity": 5,
			"attributes": map[string]interface{}{
				"benefits":    []interface{}{"energy", "focus"},
				"allergens":   []interface{}{},
				"contains_whey": false,
				"contains_lactose": false,
				"contains_gluten": false,
			},
		},
	}

	recs := GenerateRecommendations(profile, products)

	if len(recs) == 0 {
		t.Error("Expected at least one recommendation")
	}

	if len(recs) > 5 {
		t.Errorf("Expected at most 5 recommendations, got %d", len(recs))
	}
}

func TestHasAllergyConflict(t *testing.T) {
	profile := map[string]interface{}{
		"allergies":    []interface{}{"milk"},
		"sensitivities": []interface{}{},
		"dietary_preferences": []interface{}{},
		"digestive_concerns": []interface{}{},
	}

	productAttrs := map[string]interface{}{
		"contains_whey":    true,
		"contains_lactose": true,
		"contains_gluten":  false,
		"allergens":        []interface{}{"milk"},
		"caffeine_mg":      0.0,
	}

	reason := hasAllergyConflict(productAttrs, profile)
	if reason == "" {
		t.Error("Expected allergy conflict for product with whey when user is allergic to milk")
	}

	// Non-conflicting product
	productAttrs2 := map[string]interface{}{
		"contains_whey":    false,
		"contains_lactose": false,
		"contains_gluten":  false,
		"allergens":        []interface{}{},
		"caffeine_mg":      0.0,
	}

	reason = hasAllergyConflict(productAttrs2, profile)
	if reason != "" {
		t.Errorf("Expected no allergy conflict, got: %s", reason)
	}
}

func TestScoreProduct(t *testing.T) {
	profile := map[string]interface{}{
		"goals": []interface{}{
			map[string]interface{}{"name": "muscle_gain", "priority": "high"},
		},
		"monthly_budget": 50.0,
	}

	productAttrs := map[string]interface{}{
		"category": "protein",
		"price":    29.99,
		"benefits": []interface{}{"muscle_recovery"},
	}

	score, reason := scoreProduct(productAttrs, profile)

	if score <= 0 {
		t.Errorf("Expected positive score, got %f", score)
	}

	if reason == "" {
		t.Error("Expected non-empty reason")
	}
}
