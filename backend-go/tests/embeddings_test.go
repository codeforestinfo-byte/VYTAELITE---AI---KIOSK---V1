package embeddings

import (
	"testing"
)

func TestEmbedProduct(t *testing.T) {
	product := map[string]interface{}{
		"category": "protein",
		"brand":    "Optimum Nutrition",
		"name":     "Gold Standard Whey",
		"price":    29.99,
		"attributes": map[string]interface{}{
			"benefits":       []interface{}{"muscle_recovery", "muscle_gain"},
			"dietary_labels": []interface{}{"gluten_free"},
			"allergens":      []interface{}{"milk"},
			"caffeine_mg":    0.0,
			"protein_g":      24.0,
			"contains_whey":  true,
			"contains_lactose": true,
			"contains_gluten": false,
		},
	}

	vec := EmbedProduct(product)

	if len(vec) != EmbeddingDim {
		t.Errorf("Expected embedding dimension %d, got %d", EmbeddingDim, len(vec))
	}

	// Check that vector is normalized
	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	if norm < 0.99 || norm > 1.01 {
		t.Errorf("Expected normalized vector, got norm %f", norm)
	}
}

func TestEmbedProfile(t *testing.T) {
	profile := map[string]interface{}{
		"age":        30.0,
		"gender":     "male",
		"height_cm":  175.0,
		"weight_kg":  80.0,
		"activity_level": "active",
		"monthly_budget": 50.0,
		"dietary_preferences": []interface{}{"high_protein"},
		"allergies":          []interface{}{"nuts"},
		"sensitivities":      []interface{}{"lactose_intolerance"},
		"digestive_concerns": []interface{}{"bloating_whey"},
		"lifestyle_factors":  []interface{}{"gym_5x_week"},
		"goals": []interface{}{
			map[string]interface{}{"name": "muscle_gain", "priority": "high"},
			map[string]interface{}{"name": "weight_loss", "priority": "medium"},
		},
	}

	vec := EmbedProfile(profile)

	if len(vec) != EmbeddingDim {
		t.Errorf("Expected embedding dimension %d, got %d", EmbeddingDim, len(vec))
	}

	// Check that vector is normalized
	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	if norm < 0.99 || norm > 1.01 {
		t.Errorf("Expected normalized vector, got norm %f", norm)
	}
}

func TestCosineSimilarity(t *testing.T) {
	a := []float64{1, 0, 0, 0}
	b := []float64{1, 0, 0, 0}
	sim := CosineSimilarity(a, b)
	if sim < 0.99 || sim > 1.01 {
		t.Errorf("Expected similarity ~1.0 for identical vectors, got %f", sim)
	}

	c := []float64{0, 1, 0, 0}
	sim = CosineSimilarity(a, c)
	if sim > 0.01 {
		t.Errorf("Expected similarity ~0.0 for orthogonal vectors, got %f", sim)
	}
}

func TestFormatVectorForPgvector(t *testing.T) {
	vec := []float64{0.1, 0.2, 0.3}
	result := FormatVectorForPgvector(vec)
	expected := "[0.100000,0.200000,0.300000]"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
