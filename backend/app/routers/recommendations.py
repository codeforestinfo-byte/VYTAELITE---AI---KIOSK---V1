import json
from fastapi import APIRouter, Depends, HTTPException
from ..models import (
    RecommendationResponse, RecommendationItem,
    RecommendationHistoryItem,
)
from ..database import (
    get_pool,
    find_similar_products,
    update_profile_embedding,
    get_products_without_embeddings,
    update_all_product_embeddings,
)
from ..auth import get_current_user
from ..engine import generate_vector_recommendations, generate_recommendations
from ..embeddings import embed_profile, embed_product, format_vector_for_pgvector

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

    profile_vec = embed_profile(profile)
    profile_embedding_str = format_vector_for_pgvector(profile_vec)
    await update_profile_embedding(user_id, profile_embedding_str)

    missing = await get_products_without_embeddings()
    if missing:
        embeddings = []
        for row in missing:
            prod = dict(row)
            if isinstance(prod.get("attributes"), str):
                prod["attributes"] = json.loads(prod["attributes"])
            vec = embed_product(prod)
            embeddings.append({
                "product_id": str(prod["id"]),
                "embedding_str": format_vector_for_pgvector(vec),
            })
        await update_all_product_embeddings(embeddings)

    similar_products = await find_similar_products(profile_embedding_str, limit=10)
    similar_dicts = [dict(row) for row in similar_products]

    recommendations = generate_vector_recommendations(similar_dicts, profile)

    if not recommendations:
        async with pool.acquire() as conn:
            product_rows = await conn.fetch("SELECT * FROM products ORDER BY name")
            products = [dict(row) for row in product_rows]
        recommendations = generate_recommendations(profile, products)

    profile_summary_parts = []
    if profile.get("goals"):
        goals = [g.get("name", "").replace("_", " ") for g in profile["goals"]]
        profile_summary_parts.append(f"Goals: {', '.join(goals)}")
    if profile.get("monthly_budget"):
        profile_summary_parts.append(f"Budget: ${profile['monthly_budget']:.2f}/mo")

    profile_summary = " | ".join(profile_summary_parts) if profile_summary_parts else None

    pool = await get_pool()
    async with pool.acquire() as conn:
        await conn.execute(
            """INSERT INTO recommendation_history (user_id, recommendations, profile_summary)
               VALUES ($1, $2, $3)""",
            user_id, json.dumps(recommendations), profile_summary,
        )

    return RecommendationResponse(
        recommendations=[RecommendationItem(**r) for r in recommendations],
        profile_summary=profile_summary,
    )


@router.get("/history", response_model=list[RecommendationHistoryItem])
async def get_history(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        rows = await conn.fetch(
            """SELECT id, recommendations, profile_summary, created_at
               FROM recommendation_history
               WHERE user_id = $1
               ORDER BY created_at DESC
               LIMIT 50""",
            user_id,
        )

    results = []
    for row in rows:
        recs_raw = row["recommendations"]
        if isinstance(recs_raw, str):
            recs_raw = json.loads(recs_raw)
        recs = [RecommendationItem(**r) for r in recs_raw]
        results.append(RecommendationHistoryItem(
            id=str(row["id"]),
            recommendations=recs,
            profile_summary=row["profile_summary"],
            created_at=row["created_at"].isoformat() if row.get("created_at") else "",
        ))

    return results


@router.get("/history/{session_id}", response_model=RecommendationHistoryItem)
async def get_session_detail(session_id: str, user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        row = await conn.fetchrow(
            """SELECT id, recommendations, profile_summary, created_at
               FROM recommendation_history
               WHERE id = $1 AND user_id = $2""",
            session_id, user_id,
        )

    if not row:
        raise HTTPException(status_code=404, detail="Session not found")

    recs_raw = row["recommendations"]
    if isinstance(recs_raw, str):
        recs_raw = json.loads(recs_raw)
    recs = [RecommendationItem(**r) for r in recs_raw]

    return RecommendationHistoryItem(
        id=str(row["id"]),
        recommendations=recs,
        profile_summary=row["profile_summary"],
        created_at=row["created_at"].isoformat() if row.get("created_at") else "",
    )
