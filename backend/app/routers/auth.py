from fastapi import APIRouter, HTTPException, status
from ..models import UserRegister, UserLogin, TokenResponse
from ..database import get_pool
from ..auth import hash_password, verify_password, create_access_token

router = APIRouter(prefix="/api/v1/auth", tags=["auth"])


@router.post("/register", response_model=TokenResponse)
async def register(data: UserRegister):
    pool = await get_pool()
    async with pool.acquire() as conn:
        existing = await conn.fetchval("SELECT id FROM users WHERE email = $1", data.email)
        if existing:
            raise HTTPException(status_code=400, detail="Email already registered")

        hashed = hash_password(data.password)
        user_id = await conn.fetchval(
            "INSERT INTO users (email, hashed_password) VALUES ($1, $2) RETURNING id",
            data.email, hashed,
        )
        token = create_access_token(str(user_id), data.email)
        return TokenResponse(access_token=token)


@router.post("/login", response_model=TokenResponse)
async def login(data: UserLogin):
    pool = await get_pool()
    async with pool.acquire() as conn:
        row = await conn.fetchrow(
            "SELECT id, hashed_password FROM users WHERE email = $1", data.email
        )
        if not row or not verify_password(data.password, row["hashed_password"]):
            raise HTTPException(status_code=401, detail="Invalid credentials")

        token = create_access_token(str(row["id"]), data.email)
        return TokenResponse(access_token=token)
