from fastapi import APIRouter, Depends, HTTPException, Query
from typing import Optional
import json
from ..models import ProductResponse
from ..database import get_pool
from ..auth import get_current_user

router = APIRouter(prefix="/api/v1/products", tags=["products"])


def _parse_attributes(attrs):
    if not attrs:
        return {}
    if isinstance(attrs, str):
        return json.loads(attrs)
    return dict(attrs)


@router.get("", response_model=list[ProductResponse])
async def list_products(
    search: Optional[str] = Query(None, description="Search by name or brand"),
    user: dict = Depends(get_current_user),
):
    pool = await get_pool()
    async with pool.acquire() as conn:
        if search:
            rows = await conn.fetch(
                "SELECT * FROM products WHERE name ILIKE $1 OR brand ILIKE $1 OR category ILIKE $1 ORDER BY name",
                f"%{search}%",
            )
        else:
            rows = await conn.fetch("SELECT * FROM products ORDER BY name")

    return [
        ProductResponse(
            id=str(row["id"]),
            name=row["name"],
            description=row["description"],
            category=row["category"],
            brand=row["brand"],
            price=float(row["price"]),
            image_url=row["image_url"],
            attributes=_parse_attributes(row["attributes"]),
        )
        for row in rows
    ]


@router.get("/{product_id}", response_model=ProductResponse)
async def get_product(product_id: str, user: dict = Depends(get_current_user)):
    pool = await get_pool()
    async with pool.acquire() as conn:
        row = await conn.fetchrow("SELECT * FROM products WHERE id = $1", product_id)
        if not row:
            raise HTTPException(status_code=404, detail="Product not found")

    return ProductResponse(
        id=str(row["id"]),
        name=row["name"],
        description=row["description"],
        category=row["category"],
        brand=row["brand"],
        price=float(row["price"]),
        image_url=row["image_url"],
        attributes=_parse_attributes(row["attributes"]),
    )
