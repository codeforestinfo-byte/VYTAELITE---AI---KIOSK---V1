import json
from fastapi import APIRouter, Depends, HTTPException
from ..models import RecommendationResponse
from ..database import get_pool
from ..auth import get_current_user
from ..engine import generate_recommendations

router = APIRouter(prefix="/api/v1/recommendations", tags=["recommendations"])


@router.post("/generate", response_model=RecommendationResponse)
async def generate(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        profile_row = await conn.fetchrow(
            "SELECT * FROM wellness_profiles WHERE user_id = $1", user_id
        )
        if not profile_row:
            raise HTTPException(status_code=404, detail="Please complete your wellness profile first")

        profile = {
            "age": profile_row["age"],
            "gender": profile_row["gender"],
            "height_cm": float(profile_row["height_cm"]) if profile_row["height_cm"] else None,
            "weight_kg": float(profile_row["weight_kg"]) if profile_row["weight_kg"] else None,
            "activity_level": profile_row["activity_level"],
            "monthly_budget": float(profile_row["monthly_budget"]) if profile_row["monthly_budget"] else None,
            "dietary_preferences": json.loads(profile_row["dietary_preferences"]) if profile_row["dietary_preferences"] else [],
            "allergies": json.loads(profile_row["allergies"]) if profile_row["allergies"] else [],
            "sensitivities": json.loads(profile_row["sensitivities"]) if profile_row["sensitivities"] else [],
            "digestive_concerns": json.loads(profile_row["digestive_concerns"]) if profile_row["digestive_concerns"] else [],
            "lifestyle_factors": json.loads(profile_row["lifestyle_factors"]) if profile_row["lifestyle_factors"] else [],
            "goals": json.loads(profile_row["goals"]) if profile_row["goals"] else [],
        }

        product_rows = await conn.fetch("SELECT * FROM products ORDER BY name")
        products = [dict(row) for row in product_rows]

    recommendations = generate_recommendations(profile, products)

    profile_summary_parts = []
    if profile.get("goals"):
        goals = [g.get("name", "").replace("_", " ") for g in profile["goals"]]
        profile_summary_parts.append(f"Goals: {', '.join(goals)}")
    if profile.get("monthly_budget"):
        profile_summary_parts.append(f"Budget: ${profile['monthly_budget']:.2f}/mo")

    return RecommendationResponse(
        recommendations=recommendations,
        profile_summary=" | ".join(profile_summary_parts) if profile_summary_parts else None,
    )
