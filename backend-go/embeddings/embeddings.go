package embeddings

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

const EmbeddingDim = 384

func hashToFloat(value string) float64 {
	h := sha256.Sum256([]byte(value))
	rawInt := binary.BigEndian.Uint32(h[:4])
	return (float64(rawInt) / float64(0xFFFFFFFF)) * 2 - 1
}

func hashToIndex(value string) int {
	h := sha256.Sum256([]byte(value))
	return int(binary.BigEndian.Uint32(h[:4])) % EmbeddingDim
}

func buildSparseEmbedding(tokens []string, dim int) []float64 {
	vec := make([]float64, dim)
	for _, token := range tokens {
		idx := hashToIndex(token)
		weight := hashToFloat(token)
		vec[idx] += weight
	}

	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)

	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}

	for i, v := range vec {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			vec[i] = 0.0
		}
	}

	return vec
}

func EmbedProduct(product map[string]interface{}) []float64 {
	var tokens []string

	cat, _ := product["category"].(string)
	tokens = append(tokens, fmt.Sprintf("cat:%s", strings.ToLower(cat)))

	brand, _ := product["brand"].(string)
	tokens = append(tokens, fmt.Sprintf("brand:%s", strings.ToLower(brand)))

	attrs, _ := product["attributes"].(map[string]interface{})
	if attrs == nil {
		attrs = make(map[string]interface{})
	}

	if benefits, ok := attrs["benefits"].([]interface{}); ok {
		for _, b := range benefits {
			if s, ok := b.(string); ok {
				tokens = append(tokens, fmt.Sprintf("benefit:%s", strings.ToLower(s)))
			}
		}
	}

	if labels, ok := attrs["dietary_labels"].([]interface{}); ok {
		for _, l := range labels {
			if s, ok := l.(string); ok {
				tokens = append(tokens, fmt.Sprintf("diet:%s", strings.ToLower(s)))
			}
		}
	}

	if allergens, ok := attrs["allergens"].([]interface{}); ok {
		for _, a := range allergens {
			if s, ok := a.(string); ok {
				tokens = append(tokens, fmt.Sprintf("allergen:%s", strings.ToLower(s)))
			}
		}
	}

	price := 0.0
	if p, ok := product["price"].(float64); ok {
		price = p
	}
	switch {
	case price < 20:
		tokens = append(tokens, "price:low")
	case price < 35:
		tokens = append(tokens, "price:mid")
	case price < 50:
		tokens = append(tokens, "price:high")
	default:
		tokens = append(tokens, "price:premium")
	}

	caffeine := 0.0
	if c, ok := attrs["caffeine_mg"].(float64); ok {
		caffeine = c
	}
	switch {
	case caffeine > 200:
		tokens = append(tokens, "caffeine:high")
	case caffeine > 50:
		tokens = append(tokens, "caffeine:moderate")
	default:
		tokens = append(tokens, "caffeine:none")
	}

	protein := 0.0
	if p, ok := attrs["protein_g"].(float64); ok {
		protein = p
	}
	if protein > 20 {
		tokens = append(tokens, "protein:high")
	} else if protein > 10 {
		tokens = append(tokens, "protein:moderate")
	}

	if containsWhey, ok := attrs["contains_whey"].(bool); ok && containsWhey {
		tokens = append(tokens, "contains:whey")
	}
	if containsLactose, ok := attrs["contains_lactose"].(bool); ok && containsLactose {
		tokens = append(tokens, "contains:lactose")
	}
	if containsGluten, ok := attrs["contains_gluten"].(bool); ok && containsGluten {
		tokens = append(tokens, "contains:gluten")
	}

	name, _ := product["name"].(string)
	nameTokens := strings.Fields(strings.ToLower(name))
	for _, word := range nameTokens {
		if len(word) > 2 {
			tokens = append(tokens, fmt.Sprintf("name:%s", word))
		}
	}

	return buildSparseEmbedding(tokens, EmbeddingDim)
}

func EmbedProfile(profile map[string]interface{}) []float64 {
	var tokens []string

	if goals, ok := profile["goals"].([]interface{}); ok {
		for _, g := range goals {
			var goalName string
			if goalMap, ok := g.(map[string]interface{}); ok {
				goalName, _ = goalMap["name"].(string)
			} else if s, ok := g.(string); ok {
				goalName = s
			}
			goalLower := strings.ToLower(goalName)
			tokens = append(tokens, fmt.Sprintf("goal:%s", goalLower))
			tokens = append(tokens, fmt.Sprintf("goal:%s", strings.ReplaceAll(goalLower, "_", " ")))
		}
	}

	if prefs, ok := profile["dietary_preferences"].([]interface{}); ok {
		for _, p := range prefs {
			if s, ok := p.(string); ok {
				tokens = append(tokens, fmt.Sprintf("diet:%s", strings.ToLower(s)))
			}
		}
	}

	if allergies, ok := profile["allergies"].([]interface{}); ok {
		for _, a := range allergies {
			if s, ok := a.(string); ok {
				tokens = append(tokens, fmt.Sprintf("allergy:%s", strings.ToLower(s)))
			}
		}
	}

	if sensitivities, ok := profile["sensitivities"].([]interface{}); ok {
		for _, s := range sensitivities {
			if str, ok := s.(string); ok {
				tokens = append(tokens, fmt.Sprintf("sensitivity:%s", strings.ToLower(str)))
			}
		}
	}

	if concerns, ok := profile["digestive_concerns"].([]interface{}); ok {
		for _, c := range concerns {
			if s, ok := c.(string); ok {
				tokens = append(tokens, fmt.Sprintf("digestive:%s", strings.ToLower(s)))
			}
		}
	}

	if factors, ok := profile["lifestyle_factors"].([]interface{}); ok {
		for _, f := range factors {
			if s, ok := f.(string); ok {
				tokens = append(tokens, fmt.Sprintf("lifestyle:%s", strings.ToLower(s)))
			}
		}
	}

	activity, _ := profile["activity_level"].(string)
	if activity != "" {
		tokens = append(tokens, fmt.Sprintf("activity:%s", strings.ToLower(activity)))
	}

	budget := 0.0
	if b, ok := profile["monthly_budget"].(float64); ok {
		budget = b
	}
	if budget > 0 {
		switch {
		case budget < 30:
			tokens = append(tokens, "budget:low")
		case budget < 60:
			tokens = append(tokens, "budget:moderate")
		default:
			tokens = append(tokens, "budget:high")
		}
	}

	if age, ok := profile["age"].(float64); ok && age > 0 {
		intAge := int(age)
		switch {
		case intAge < 25:
			tokens = append(tokens, "age:young")
		case intAge < 40:
			tokens = append(tokens, "age:adult")
		case intAge < 55:
			tokens = append(tokens, "age:middle")
		default:
			tokens = append(tokens, "age:mature")
		}
	}

	weight := 0.0
	if w, ok := profile["weight_kg"].(float64); ok {
		weight = w
	}
	if weight > 0 {
		switch {
		case weight < 60:
			tokens = append(tokens, "weight:light")
		case weight < 85:
			tokens = append(tokens, "weight:medium")
		default:
			tokens = append(tokens, "weight:heavy")
		}
	}

	return buildSparseEmbedding(tokens, EmbeddingDim)
}

func CosineSimilarity(a, b []float64) float64 {
	dot := 0.0
	normA := 0.0
	normB := 0.0

	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	normA = math.Sqrt(normA)
	normB = math.Sqrt(normB)

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dot / (normA * normB)
}

func FormatVectorForPgvector(vec []float64) string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, v := range vec {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("%.6f", v))
	}
	sb.WriteString("]")
	return sb.String()
}
