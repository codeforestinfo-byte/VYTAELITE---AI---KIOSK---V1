import os
import asyncpg
from typing import Optional

pool: Optional[asyncpg.Pool] = None

async def get_pool() -> asyncpg.Pool:
    global pool
    if pool is None:
        database_url = os.getenv("DATABASE_URL", "postgresql+asyncpg://vyta:vyta_secret@localhost:5432/vyta")
        pool = await asyncpg.create_pool(database_url.replace("+asyncpg", ""), min_size=2, max_size=10)
    return pool

async def close_pool():
    global pool
    if pool:
        await pool.close()
        pool = None
