import os
import uuid
import secrets
import hashlib
from datetime import datetime, timedelta, timezone
from fastapi import APIRouter, HTTPException, status, Depends, Request
from ..models import (
    UserRegister, UserLogin, TokenResponse,
    SetPinRequest, LoginPinRequest,
    QrTokenResponse, PermanentQrResponse,
    QrVerifyRequest, QrVerifyResponse, MyQrResponse,
    GoogleSignInRequest, FirebaseLoginRequest,
)
from ..supabase_client import get_supabase, get_supabase_admin
from ..database import get_pool
from ..auth import get_current_user, create_access_token

router = APIRouter(prefix="/api/v1/auth", tags=["auth"])


def _hash_pin(pin: str) -> str:
    return hashlib.sha256(pin.encode()).hexdigest()


@router.post("/register", response_model=TokenResponse)
async def register(data: UserRegister):
    supabase = get_supabase()
    try:
        response = supabase.auth.sign_up({
            "email": data.email,
            "password": data.password,
            "options": {"data": {"full_name": data.full_name}} if data.full_name else {},
        })
        if response.user:
            pool = await get_pool()
            async with pool.acquire() as conn:
                await conn.execute(
                    """INSERT INTO users (id, email, hashed_password, full_name)
                       VALUES ($1, $2, $3, $4)
                       ON CONFLICT (id) DO NOTHING""",
                    response.user.id, data.email, "supabase_auth_managed", data.full_name,
                )
            if response.session:
                return TokenResponse(access_token=response.session.access_token)
            login_response = supabase.auth.sign_in_with_password({
                "email": data.email,
                "password": data.password,
            })
            if login_response.session:
                return TokenResponse(access_token=login_response.session.access_token)
            raise HTTPException(status_code=400, detail="Registration failed. Please try logging in.")
        raise HTTPException(status_code=400, detail="Registration failed")
    except HTTPException:
        raise
    except Exception as e:
        if "already registered" in str(e).lower():
            raise HTTPException(status_code=400, detail="Email already registered")
        raise HTTPException(status_code=400, detail=str(e))


@router.post("/login", response_model=TokenResponse)
async def login(data: UserLogin):
    supabase = get_supabase()
    try:
        response = supabase.auth.sign_in_with_password({"email": data.email, "password": data.password})
        if response.session:
            return TokenResponse(access_token=response.session.access_token)
        raise HTTPException(status_code=401, detail="Invalid credentials")
    except Exception:
        raise HTTPException(status_code=401, detail="Invalid credentials")


@router.post("/google", response_model=TokenResponse)
async def google_login(data: GoogleSignInRequest):
    import httpx
    supabase_url = os.environ.get("SUPABASE_URL")
    supabase_key = os.environ.get("SUPABASE_KEY")
    try:
        async with httpx.AsyncClient() as client:
            resp = await client.post(
                f"{supabase_url}/auth/v1/token?grant_type=id_token",
                headers={
                    "apikey": supabase_key,
                    "Content-Type": "application/json",
                },
                json={
                    "id_token": data.id_token,
                    "provider": "google",
                },
            )
        result = resp.json()
        if resp.status_code != 200:
            detail = result.get("msg", result.get("error_description", "Google authentication failed"))
            raise HTTPException(status_code=401, detail=detail)
        access_token = result.get("access_token")
        if not access_token:
            raise HTTPException(status_code=401, detail="Google authentication failed")
        user_info = result.get("user", {})
        user_id = user_info.get("id", "")
        email = user_info.get("email", "")
        full_name = user_info.get("user_metadata", {}).get("full_name", "")
        pool = await get_pool()
        async with pool.acquire() as conn:
            await conn.execute(
                """INSERT INTO users (id, email, hashed_password, full_name)
                   VALUES ($1, $2, $3, $4)
                   ON CONFLICT (id) DO UPDATE SET full_name = COALESCE(EXCLUDED.full_name, users.full_name)""",
                user_id, email, "supabase_google_auth", full_name,
            )
        return TokenResponse(access_token=access_token)
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=401, detail=f"Google authentication failed: {str(e)}")


@router.post("/firebase-login", response_model=TokenResponse)
async def firebase_login(data: FirebaseLoginRequest):
    import httpx
    supabase_url = os.environ.get("SUPABASE_URL")
    supabase_key = os.environ.get("SUPABASE_KEY")
    try:
        async with httpx.AsyncClient() as client:
            resp = await client.post(
                f"{supabase_url}/auth/v1/token?grant_type=id_token",
                headers={
                    "apikey": supabase_key,
                    "Content-Type": "application/json",
                },
                json={
                    "id_token": data.id_token,
                    "provider": "firebase",
                },
            )
        result = resp.json()
        if resp.status_code != 200:
            detail = result.get("msg", result.get("error_description", "Firebase authentication failed"))
            raise HTTPException(status_code=401, detail=detail)
        access_token = result.get("access_token")
        if not access_token:
            raise HTTPException(status_code=401, detail="Firebase authentication failed")
        user_info = result.get("user", {})
        user_id = user_info.get("id", "")
        email = user_info.get("email", "")
        full_name = user_info.get("user_metadata", {}).get("full_name", "")
        if not full_name:
            full_name = user_info.get("user_metadata", {}).get("display_name", "")
        pool = await get_pool()
        async with pool.acquire() as conn:
            await conn.execute(
                """INSERT INTO users (id, email, hashed_password, full_name)
                   VALUES ($1, $2, $3, $4)
                   ON CONFLICT (id) DO UPDATE SET full_name = COALESCE(EXCLUDED.full_name, users.full_name)""",
                user_id, email, "firebase_auth_managed", full_name,
            )
        return TokenResponse(access_token=access_token)
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=401, detail=f"Firebase authentication failed: {str(e)}")


@router.post("/set-pin")
async def set_pin(data: SetPinRequest, user: dict = Depends(get_current_user)):
    if not data.pin or not data.pin.isdigit() or len(data.pin) < 4 or len(data.pin) > 6:
        raise HTTPException(status_code=400, detail="PIN must be 4-6 digits")

    pool = await get_pool()
    user_id = user["sub"]
    pin_hash = _hash_pin(data.pin)

    async with pool.acquire() as conn:
        existing = await conn.fetchrow(
            "SELECT id FROM user_pins WHERE user_id = $1", user_id
        )
        if existing:
            await conn.execute(
                "UPDATE user_pins SET pin_hash = $2, updated_at = NOW() WHERE user_id = $1",
                user_id, pin_hash,
            )
        else:
            await conn.execute(
                "INSERT INTO user_pins (user_id, pin_hash) VALUES ($1, $2)",
                user_id, pin_hash,
            )

    return {"message": "PIN set successfully"}


@router.post("/login-pin", response_model=TokenResponse)
async def login_pin(data: LoginPinRequest):
    pool = await get_pool()
    pin_hash = _hash_pin(data.pin)

    async with pool.acquire() as conn:
        pin_row = await conn.fetchrow(
            """SELECT up.user_id, u.email
               FROM user_pins up
               JOIN users u ON u.id = up.user_id
               WHERE up.user_id = (SELECT id FROM users WHERE email = $1)
               AND up.pin_hash = $2""",
            data.email, pin_hash,
        )

    if not pin_row:
        raise HTTPException(status_code=401, detail="Invalid email or PIN")

    token = create_access_token(str(pin_row["user_id"]), pin_row["email"])
    return TokenResponse(access_token=token)


@router.post("/generate-qr", response_model=QrTokenResponse)
async def generate_qr(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]
    token = secrets.token_urlsafe(32)
    expires_at = datetime.now(timezone.utc) + timedelta(seconds=60)

    async with pool.acquire() as conn:
        await conn.execute(
            "UPDATE qr_codes SET used = TRUE WHERE user_id = $1 AND used = FALSE",
            user_id,
        )
        await conn.execute(
            "INSERT INTO qr_codes (user_id, token, expires_at) VALUES ($1, $2, $3)",
            user_id, token, expires_at,
        )

    return QrTokenResponse(token=token, expires_at=expires_at.isoformat())


@router.post("/generate-permanent-qr", response_model=PermanentQrResponse)
async def generate_permanent_qr(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]
    token = secrets.token_urlsafe(32)

    async with pool.acquire() as conn:
        existing = await conn.fetchrow(
            "SELECT id FROM qr_codes WHERE user_id = $1 AND is_permanent = TRUE",
            user_id,
        )
        if existing:
            raise HTTPException(status_code=400, detail="Permanent QR already exists. Revoke it first.")

        await conn.execute(
            """INSERT INTO qr_codes (user_id, token, expires_at, is_permanent)
               VALUES ($1, $2, NULL, TRUE)""",
            user_id, token,
        )

    return PermanentQrResponse(token=token, created_at=datetime.now(timezone.utc).isoformat())


@router.post("/revoke-qr")
async def revoke_qr(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        result = await conn.execute(
            "DELETE FROM qr_codes WHERE user_id = $1 AND is_permanent = TRUE",
            user_id,
        )

    return {"message": "Permanent QR revoked successfully"}


@router.get("/my-qr", response_model=MyQrResponse)
async def get_my_qr(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        qr_row = await conn.fetchrow(
            """SELECT token, created_at, scan_count, last_scanned_at
               FROM qr_codes
               WHERE user_id = $1 AND is_permanent = TRUE""",
            user_id,
        )

    if not qr_row:
        return MyQrResponse(exists=False)

    return MyQrResponse(
        exists=True,
        token=qr_row["token"],
        created_at=qr_row["created_at"].isoformat() if qr_row["created_at"] else None,
        scan_count=qr_row["scan_count"] or 0,
        last_scanned_at=qr_row["last_scanned_at"].isoformat() if qr_row["last_scanned_at"] else None,
    )


@router.post("/verify-qr", response_model=QrVerifyResponse)
async def verify_qr(data: QrVerifyRequest, request: Request):
    pool = await get_pool()

    async with pool.acquire() as conn:
        qr_row = await conn.fetchrow(
            """SELECT qc.user_id, qc.expires_at, qc.is_permanent, u.email
               FROM qr_codes qc
               JOIN users u ON u.id = qc.user_id
               WHERE qc.token = $1 AND qc.used = FALSE""",
            data.token,
        )

    if not qr_row:
        raise HTTPException(status_code=401, detail="Invalid or expired QR token")

    is_permanent = qr_row["is_permanent"] or False

    if not is_permanent:
        expires_at = qr_row["expires_at"]
        if expires_at is None:
            raise HTTPException(status_code=401, detail="QR token expired")
        if expires_at.tzinfo is None:
            from datetime import timezone as tz
            expires_at = expires_at.replace(tzinfo=tz.utc)
        if expires_at < datetime.now(timezone.utc):
            raise HTTPException(status_code=401, detail="QR token expired")

    async with pool.acquire() as conn:
        if is_permanent:
            await conn.execute(
                """UPDATE qr_codes
                   SET scan_count = scan_count + 1, last_scanned_at = NOW()
                   WHERE token = $1""",
                data.token,
            )
        else:
            await conn.execute(
                "UPDATE qr_codes SET used = TRUE WHERE token = $1",
                data.token,
            )

    client_ip = request.headers.get("X-Forwarded-For", "").split(",")[0].strip() if request.headers.get("X-Forwarded-For") else (request.client.host if request.client else "unknown")
    try:
        async with pool.acquire() as conn:
            await conn.execute(
                """INSERT INTO qr_scan_audit (user_id, qr_type, token_used, kiosk_ip, success)
                   VALUES ($1, $2, $3, $4, TRUE)""",
                qr_row["user_id"],
                "permanent" if is_permanent else "dynamic",
                data.token[:16] + "...",
                client_ip,
            )
    except Exception:
        pass

    user_email = qr_row["email"]
    user_id = str(qr_row["user_id"])

    if is_permanent:
        return QrVerifyResponse(
            access_token="",
            user_id=user_id,
            email=user_email,
            requires_pin=True,
        )

    token = create_access_token(user_id, user_email)
    return QrVerifyResponse(
        access_token=token,
        user_id=user_id,
        email=user_email,
        requires_pin=False,
    )


@router.post("/forgot-password")
async def forgot_password(data: dict):
    email = data.get("email")
    if not email:
        raise HTTPException(status_code=400, detail="Email is required")
    supabase = get_supabase()
    try:
        supabase.auth.reset_password_email(email)
    except Exception:
        pass
    return {"message": "If the email exists, a reset link has been sent"}


@router.get("/me")
async def get_current_user_info(user: dict = Depends(get_current_user)):
    pool = await get_pool()
    user_id = user["sub"]

    async with pool.acquire() as conn:
        user_row = await conn.fetchrow(
            "SELECT id, email, full_name, is_active FROM users WHERE id = $1",
            user_id,
        )
        has_profile = await conn.fetchval(
            "SELECT EXISTS(SELECT 1 FROM wellness_profiles WHERE user_id = $1)",
            user_id,
        )
        has_pin = await conn.fetchval(
            "SELECT EXISTS(SELECT 1 FROM user_pins WHERE user_id = $1)",
            user_id,
        )

    if not user_row:
        raise HTTPException(status_code=404, detail="User not found")

    return {
        "id": str(user_row["id"]),
        "email": user_row["email"],
        "full_name": user_row["full_name"],
        "is_active": user_row["is_active"],
        "has_profile": has_profile,
        "has_pin": has_pin,
    }
