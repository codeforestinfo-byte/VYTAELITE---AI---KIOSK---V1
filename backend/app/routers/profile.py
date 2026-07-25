import json
from fastapi import APIRouter, Depends, HTTPException
from ..models import WellnessProfile
from ..database import get_pool
from ..auth import get_current_user

router = APIRouter(prefix="/api/v1/profile", tags=["profile"])


@router.put("")
async def upsert_profile(data: WellnessProfile, user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        profile = await conn.fetchrow(
            "SELECT id FROM wellness_profiles WHERE user_id = $1",
            user_id,
        )

        goals_json = json.dumps([g.model_dump() for g in data.goals])

        if profile:
            await conn.execute("""
                UPDATE wellness_profiles SET
                    age = $2, gender = $3, height_cm = $4, weight_kg = $5,
                    activity_level = $6, monthly_budget = $7,
                    dietary_preferences = $8, allergies = $9, sensitivities = $10,
                    digestive_concerns = $11, lifestyle_factors = $12, goals = $13,
                    updated_at = NOW()
                WHERE user_id = $1
            """,
                user_id, data.age, data.gender, data.height_cm, data.weight_kg,
                data.activity_level, data.monthly_budget,
                json.dumps(data.dietary_preferences), json.dumps(data.allergies),
                json.dumps(data.sensitivities), json.dumps(data.digestive_concerns),
                json.dumps(data.lifestyle_factors), goals_json,
            )
        else:
            await conn.execute("""
                INSERT INTO wellness_profiles (
                    user_id, age, gender, height_cm, weight_kg, activity_level,
                    monthly_budget, dietary_preferences, allergies, sensitivities,
                    digestive_concerns, lifestyle_factors, goals
                ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
            """,
                user_id, data.age, data.gender, data.height_cm, data.weight_kg,
                data.activity_level, data.monthly_budget,
                json.dumps(data.dietary_preferences), json.dumps(data.allergies),
                json.dumps(data.sensitivities), json.dumps(data.digestive_concerns),
                json.dumps(data.lifestyle_factors), goals_json,
            )

    return {"message": "Profile saved successfully"}
