import json
from fastapi import APIRouter, Depends, HTTPException
from ..models import WellnessProfile, WellnessProfileResponse, GoalItem
from ..database import get_pool
from ..auth import get_current_user

router = APIRouter(prefix="/api/v1/profile", tags=["profile"])


def _parse_json_field(value):
    if value is None:
        return []
    if isinstance(value, str):
        return json.loads(value)
    return list(value)


@router.get("", response_model=WellnessProfileResponse)
async def get_profile(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        row = await conn.fetchrow(
            "SELECT * FROM wellness_profiles WHERE user_id = $1", user_id
        )

    if not row:
        raise HTTPException(status_code=404, detail="Profile not found")

    goals_raw = _parse_json_field(row["goals"])
    goals = [GoalItem(**g) if isinstance(g, dict) else GoalItem(name=str(g)) for g in goals_raw]

    return WellnessProfileResponse(
        id=str(row["id"]),
        user_id=str(row["user_id"]),
        age=row["age"],
        gender=row["gender"],
        height_cm=float(row["height_cm"]) if row["height_cm"] else None,
        weight_kg=float(row["weight_kg"]) if row["weight_kg"] else None,
        activity_level=row["activity_level"],
        monthly_budget=float(row["monthly_budget"]) if row["monthly_budget"] else None,
        dietary_preferences=_parse_json_field(row["dietary_preferences"]),
        allergies=_parse_json_field(row["allergies"]),
        sensitivities=_parse_json_field(row["sensitivities"]),
        digestive_concerns=_parse_json_field(row["digestive_concerns"]),
        lifestyle_factors=_parse_json_field(row["lifestyle_factors"]),
        goals=goals,
        created_at=row["created_at"].isoformat() if row.get("created_at") else None,
        updated_at=row["updated_at"].isoformat() if row.get("updated_at") else None,
    )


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
