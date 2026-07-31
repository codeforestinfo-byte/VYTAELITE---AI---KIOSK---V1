import os
import asyncpg
from typing import Optional, List

pool: Optional[asyncpg.Pool] = None


async def get_pool() -> asyncpg.Pool:
    global pool
    if pool is None:
        database_url = os.getenv("DATABASE_URL", "postgresql+asyncpg://postgres.rsswpklnuehwshmrrikr:tt_GwFEe8Q2tJ7B@aws-1-ap-south-1.pooler.supabase.com:6543/postgres")
        pool = await asyncpg.create_pool(
            database_url.replace("+asyncpg", ""),
            min_size=2,
            max_size=10,
            command_timeout=30,
            statement_cache_size=0,
        )
    return pool


async def close_pool():
    global pool
    if pool:
        await pool.close()
        pool = None


async def update_product_embedding(product_id: str, embedding_str: str):
    pool = await get_pool()
    async with pool.acquire() as conn:
        await conn.execute(
            "UPDATE products SET embedding = $1::vector WHERE id = $2",
            embedding_str, product_id,
        )


async def update_profile_embedding(user_id: str, embedding_str: str):
    pool = await get_pool()
    async with pool.acquire() as conn:
        await conn.execute(
            "UPDATE wellness_profiles SET profile_embedding = $1::vector WHERE user_id = $2",
            embedding_str, user_id,
        )


async def find_similar_products(
    profile_embedding_str: str,
    limit: int = 10,
) -> List[asyncpg.Record]:
    pool = await get_pool()
    async with pool.acquire() as conn:
        rows = await conn.fetch(
            """
            SELECT id, name, description, category, brand, price, image_url, attributes,
                   1 - (embedding <=> $1::vector) AS similarity
            FROM products
            WHERE embedding IS NOT NULL
            ORDER BY embedding <=> $1::vector
            LIMIT $2
            """,
            profile_embedding_str, limit,
        )
    return rows


async def update_all_product_embeddings(embeddings: List[dict]):
    pool = await get_pool()
    async with pool.acquire() as conn:
        for item in embeddings:
            await conn.execute(
                "UPDATE products SET embedding = $1::vector WHERE id = $2",
                item["embedding_str"], item["product_id"],
            )


async def get_products_without_embeddings() -> List[asyncpg.Record]:
    pool = await get_pool()
    async with pool.acquire() as conn:
        rows = await conn.fetch(
            "SELECT id, name, description, category, brand, price, image_url, attributes FROM products WHERE embedding IS NULL"
        )
    return rows


async def get_product_count() -> int:
    pool = await get_pool()
    async with pool.acquire() as conn:
        return await conn.fetchval("SELECT COUNT(*) FROM products")
