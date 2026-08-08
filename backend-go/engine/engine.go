package engine

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

var CategoryGoalMap = map[string][]string{
	"muscle_gain":    {"protein", "creatine", "amino_acids", "performance"},
	"weight_loss":    {"protein", "greens", "fiber"},
	"recovery":       {"protein", "amino_acids", "electrolytes", "magnesium", "adaptogen"},
	"energy":         {"pre_workout", "electrolytes", "greens", "vitamin"},
	"endurance":      {"pre_workout", "electrolytes", "amino_acids", "performance"},
	"sleep":          {"magnesium", "sleep_support", "adaptogen"},
	"stress_relief":  {"adaptogen", "magnesium", "sleep_support"},
	"immunity":       {"vitamin", "probiotic", "greens"},
	"gut_health":     {"probiotic", "fiber", "prebiotic"},
	"overall_health": {"multivitamin", "vitamin", "omega3", "greens"},
	"focus":          {"pre_workout", "nootropic"},
	"hydration":      {"electrolytes"},
	"muscle_building": {"protein", "creatine", "amino_acids", "performance", "adaptogen"},
	"brain_health":   {"nootropic", "omega3"},
	"joint_health":   {"collagen", "omega3"},
	"skin_health":    {"collagen", "vitamin"},
	"heart_health":   {"omega3", "vitamin"},
}

func hasAllergyConflict(productAttrs map[string]interface{}, profile map[string]interface{}) string {
	allergies := toStringLower(profile["allergies"])
	sensitivities := toStringLower(profile["sensitivities"])
	dietary := toStringLower(profile["dietary_preferences"])

	productAllergens := toStringLower(productAttrs["allergens"])

	if containsStr(allergies, "milk") {
		if getBool(productAttrs, "contains_whey") || containsStr(productAllergens, "milk") {
			return "Contains allergen: milk/whey"
		}
	}

	if containsStr(sensitivities, "lactose_intolerance") {
		if getBool(productAttrs, "contains_lactose") {
			return "Contains lactose which may cause sensitivity"
		}
	}

	if containsStr(sensitivities, "caffeine_sensitivity") {
		if getFloat(productAttrs, "caffeine_mg") > 50 {
			return fmt.Sprintf("Too much caffeine (%.0fmg)", getFloat(productAttrs, "caffeine_mg"))
		}
	}

	if containsStr(dietary, "vegan") {
		labels := toStringLower(productAttrs["dietary_labels"])
		if !containsStr(labels, "vegan") {
			if getBool(productAttrs, "contains_whey") {
				return "Not vegan-friendly (contains whey)"
			}
		}
	}

	if containsStr(dietary, "gluten_free") {
		if getBool(productAttrs, "contains_gluten") {
			return "Contains gluten"
		}
	}

	digest := toStringLower(profile["digestive_concerns"])
	if containsStr(digest, "bloating_whey") {
		if getBool(productAttrs, "contains_whey") && getBool(productAttrs, "contains_lactose") {
			return "Whey concentrate may cause bloating"
		}
	}

	return ""
}

func scoreProduct(productAttrs map[string]interface{}, profile map[string]interface{}) (float64, string) {
	score := 0.0
	var reasons []string

	userGoals := toStringLowerSliceFromMaps(profile["goals"], "name")
	productBenefits := toStringLower(productAttrs["benefits"])
	productCategory := strings.ToLower(getString(productAttrs, "category"))

	for _, goal := range userGoals {
		mappedCategories, exists := CategoryGoalMap[goal]
		if exists {
			for _, cat := range mappedCategories {
				if cat == productCategory {
					score += 30
					reasons = append(reasons, fmt.Sprintf("Matches your %s goal", strings.ReplaceAll(goal, "_", " ")))
					break
				}
			}
		}

		for _, benefit := range productBenefits {
			if benefit == goal || strings.Contains(benefit, strings.ReplaceAll(goal, "_", " ")) {
				score += 10
				reasonStr := fmt.Sprintf("Matches your %s goal", strings.ReplaceAll(goal, "_", " "))
				if !containsStr(reasons, reasonStr) {
					reasons = append(reasons, fmt.Sprintf("Supports %s", strings.ReplaceAll(benefit, "_", " ")))
				}
			}
		}
	}

	monthlyBudget := getFloat(profile, "monthly_budget")
	price := getFloat(productAttrs, "price")
	if monthlyBudget > 0 && price > 0 {
		if price <= monthlyBudget {
			score += 20
			reasons = append(reasons, "Fits your budget")
		} else {
			diff := price - monthlyBudget
			budgetScore := 20.0 - diff/10.0
			if budgetScore > 0 {
				score += budgetScore
			}
		}
	}

	reason := "Recommended based on your profile"
	if len(reasons) > 0 {
		reason = reasons[0]
	}
	return score, reason
}

func GenerateRecommendations(profile map[string]interface{}, allProducts []map[string]interface{}) []map[string]interface{} {
	var candidates []map[string]interface{}

	for _, product := range allProducts {
		stockQty := getInt(product, "stock_quantity")
		if stockQty <= 0 {
			continue
		}

		attrs := getMap(product, "attributes")
		attrs["category"] = product["category"]
		attrs["price"] = product["price"]
		attrs["name"] = product["name"]

		exclusionReason := hasAllergyConflict(attrs, profile)
		if exclusionReason != "" {
			continue
		}

		score, reason := scoreProduct(attrs, profile)

		imgURL, _ := product["image_url"].(string)

		candidates = append(candidates, map[string]interface{}{
			"product_id": fmt.Sprintf("%v", product["id"]),
			"name":       product["name"],
			"brand":      product["brand"],
			"category":   product["category"],
			"price":      toFloat64(product["price"]),
			"image_url":  imgURL,
			"score":      roundFloat(score, 1),
			"reason":     reason,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i]["score"].(float64) > candidates[j]["score"].(float64)
	})

	if len(candidates) > 5 {
		candidates = candidates[:5]
	}
	return candidates
}

func GenerateVectorRecommendations(similarProducts []map[string]interface{}, profile map[string]interface{}, topN int) []map[string]interface{} {
	if topN == 0 {
		topN = 5
	}
	var results []map[string]interface{}
	seen := make(map[string]bool)

	for _, product := range similarProducts {
		stockQty := getInt(product, "stock_quantity")
		if stockQty <= 0 {
			continue
		}

		productID := fmt.Sprintf("%v", product["id"])
		if seen[productID] {
			continue
		}
		seen[productID] = true

		attrs := getMap(product, "attributes")
		attrs["category"] = product["category"]
		attrs["price"] = product["price"]
		attrs["name"] = product["name"]

		exclusionReason := hasAllergyConflict(attrs, profile)
		if exclusionReason != "" {
			continue
		}

		similarity := getFloat(product, "similarity")
		vectorScore := roundFloat(similarity*100, 1)

		_, ruleReason := scoreProduct(attrs, profile)
		combinedScore := vectorScore

		reason := ruleReason
		if vectorScore >= 50 {
			reason = fmt.Sprintf("Strong match (%.0f%% similarity)", vectorScore)
		}

		imgURL, _ := product["image_url"].(string)

		results = append(results, map[string]interface{}{
			"product_id": productID,
			"name":       product["name"],
			"brand":      product["brand"],
			"category":   product["category"],
			"price":      toFloat64(product["price"]),
			"image_url":  imgURL,
			"score":      roundFloat(combinedScore, 1),
			"reason":     reason,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i]["score"].(float64) > results[j]["score"].(float64)
	})

	if len(results) > topN {
		results = results[:topN]
	}
	return results
}

// Helper functions

func toStringLower(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []interface{}:
		var result []string
		for _, item := range val {
			if s, ok := item.(string); ok {
				result = append(result, strings.ToLower(s))
			}
		}
		return result
	case []string:
		var result []string
		for _, s := range val {
			result = append(result, strings.ToLower(s))
		}
		return result
	case string:
		if val == "" {
			return nil
		}
		// Try JSON array string
		var arr []string
		if err := json.Unmarshal([]byte(val), &arr); err == nil {
			for i, s := range arr {
				arr[i] = strings.ToLower(s)
			}
			return arr
		}
		return []string{strings.ToLower(val)}
	}
	return nil
}

func toStringLowerSliceFromMaps(v interface{}, key string) []string {
	if v == nil {
		return nil
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	var result []string
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			if s, ok := m[key].(string); ok {
				result = append(result, strings.ToLower(s))
			}
		}
	}
	return result
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func getBool(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key].(bool)
	return v && ok
}

func getFloat(m map[string]interface{}, key string) float64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	}
	return 0
}

func getInt(m map[string]interface{}, key string) int {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	}
	return 0
}

func getString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return make(map[string]interface{})
	}
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	// If it's a JSON string, try to unmarshal
	if s, ok := m[key].(string); ok && s != "" {
		var result map[string]interface{}
		if err := json.Unmarshal([]byte(s), &result); err == nil {
			return result
		}
	}
	return make(map[string]interface{})
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case json.Number:
		f, _ := val.Float64()
		return f
	}
	return 0
}

func roundFloat(f float64, places int) float64 {
	p := 1.0
	for i := 0; i < places; i++ {
		p *= 10
	}
	return float64(int(f*p+0.5)) / p
}
