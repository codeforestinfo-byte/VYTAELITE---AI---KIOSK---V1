from typing import List, Dict, Any


CATEGORY_GOAL_MAP = {
    "muscle_gain": ["protein", "creatine", "amino_acids", "performance"],
    "weight_loss": ["protein", "greens", "fiber"],
    "recovery": ["protein", "amino_acids", "electrolytes", "magnesium", "adaptogen"],
    "energy": ["pre_workout", "electrolytes", "greens", "vitamin"],
    "endurance": ["pre_workout", "electrolytes", "amino_acids", "performance"],
    "sleep": ["magnesium", "sleep_support", "adaptogen"],
    "stress_relief": ["adaptogen", "magnesium", "sleep_support"],
    "immunity": ["vitamin", "probiotic", "greens"],
    "gut_health": ["probiotic", "fiber", "prebiotic"],
    "overall_health": ["multivitamin", "vitamin", "omega3", "greens"],
    "focus": ["pre_workout", "nootropic"],
    "hydration": ["electrolytes"],
    "muscle_building": ["protein", "creatine", "amino_acids", "performance", "adaptogen"],
    "brain_health": ["nootropic", "omega3"],
    "joint_health": ["collagen", "omega3"],
    "skin_health": ["collagen", "vitamin"],
    "heart_health": ["omega3", "vitamin"],
}


def _has_allergy_conflict(product_attrs: dict, profile: dict) -> str | None:
    allergies = [a.lower() for a in profile.get("allergies", [])]
    sensitivities = [s.lower() for s in profile.get("sensitivities", [])]
    dietary = [d.lower() for d in profile.get("dietary_preferences", [])]

    product_allergens = [a.lower() for a in product_attrs.get("allergens", [])]

    if "milk" in allergies:
        if product_attrs.get("contains_whey", False) or "milk" in product_allergens:
            return "Contains allergen: milk/whey"

    if "lactose_intolerance" in sensitivities:
        if product_attrs.get("contains_lactose", False):
            return "Contains lactose which may cause sensitivity"

    if "caffeine_sensitivity" in sensitivities:
        if product_attrs.get("caffeine_mg", 0) > 50:
            return f"Too much caffeine ({product_attrs.get('caffeine_mg', 0)}mg)"

    if "vegan" in dietary:
        labels = [l.lower() for l in product_attrs.get("dietary_labels", [])]
        if "vegan" not in labels:
            if product_attrs.get("contains_whey", False):
                return "Not vegan-friendly (contains whey)"

    if "gluten_free" in dietary:
        if product_attrs.get("contains_gluten", False):
            return "Contains gluten"

    digest = [d.lower() for d in profile.get("digestive_concerns", [])]
    if "bloating_whey" in digest:
        if product_attrs.get("contains_whey", False) and not product_attrs.get("contains_lactose", False):
            pass
        elif product_attrs.get("contains_whey", False) and product_attrs.get("contains_lactose", False):
            return "Whey concentrate may cause bloating"

    return None


def _score_product(product_attrs: dict, profile: dict) -> tuple[float, str]:
    score = 0.0
    reasons = []

    user_goals = [g.get("name", "").lower() for g in profile.get("goals", [])]
    product_benefits = [b.lower() for b in product_attrs.get("benefits", [])]
    product_category = product_attrs.get("category", "").lower()

    for goal in user_goals:
        mapped_categories = CATEGORY_GOAL_MAP.get(goal, [])
        if product_category in mapped_categories:
            score += 30
            reasons.append(f"Matches your {goal.replace('_', ' ')} goal")

        for benefit in product_benefits:
            if benefit == goal or goal.replace("_", " ") in benefit:
                score += 10
                if f"Matches your {goal.replace('_', ' ')} goal" not in reasons:
                    reasons.append(f"Supports {benefit.replace('_', ' ')}")

    monthly_budget = float(profile.get("monthly_budget", 0) or 0)
    price = float(product_attrs.get("price", 0))
    if monthly_budget and price:
        if price <= monthly_budget:
            score += 20
            reasons.append("Fits your budget")
        else:
            diff = abs(price - monthly_budget)
            budget_score = max(0, 20 - diff / 10)
            score += budget_score

    return score, reasons[0] if reasons else "Recommended based on your profile"


def generate_recommendations(profile: dict, all_products: List[dict]) -> List[dict]:
    import json as _json
    candidates = []

    for product in all_products:
        attrs = product.get("attributes", {})
        if isinstance(attrs, str):
            attrs = _json.loads(attrs)
        attrs["category"] = product.get("category", "")
        attrs["price"] = product.get("price", 0)
        attrs["name"] = product.get("name", "")

        exclusion_reason = _has_allergy_conflict(attrs, profile)
        if exclusion_reason:
            continue

        score, reason = _score_product(attrs, profile)
        candidates.append({
            "product_id": str(product["id"]),
            "name": product["name"],
            "brand": product.get("brand", ""),
            "category": product.get("category", ""),
            "price": float(product.get("price", 0)),
            "image_url": product.get("image_url"),
            "score": round(score, 1),
            "reason": reason,
        })

    candidates.sort(key=lambda x: x["score"], reverse=True)
    return candidates[:5]


def generate_vector_recommendations(
    similar_products: List[dict],
    profile: dict,
    top_n: int = 5,
) -> List[dict]:
    import json as _json
    results = []
    seen = set()

    for product in similar_products:
        product_id = str(product["id"])
        if product_id in seen:
            continue
        seen.add(product_id)

        attrs = product.get("attributes", {})
        if isinstance(attrs, str):
            attrs = _json.loads(attrs)
        attrs["category"] = product.get("category", "")
        attrs["price"] = product.get("price", 0)
        attrs["name"] = product.get("name", "")

        exclusion_reason = _has_allergy_conflict(attrs, profile)
        if exclusion_reason:
            continue

        similarity = float(product.get("similarity", 0))
        vector_score = round(similarity * 100, 1)

        _, rule_reason = _score_product(attrs, profile)
        combined_score = vector_score

        results.append({
            "product_id": product_id,
            "name": product["name"],
            "brand": product.get("brand", ""),
            "category": product.get("category", ""),
            "price": float(product.get("price", 0)),
            "image_url": product.get("image_url"),
            "score": round(combined_score, 1),
            "reason": rule_reason if vector_score < 50 else f"Strong match ({vector_score:.0f}% similarity)",
        })

    results.sort(key=lambda x: x["score"], reverse=True)
    return results[:top_n]
