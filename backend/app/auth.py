import os
import time
import logging
from datetime import datetime, timezone
from fastapi import Depends, HTTPException, status
from fastapi.security import HTTPBearer, HTTPAuthorizationCredentials
from jose import jwt, JWTError

logger = logging.getLogger(__name__)

security = HTTPBearer()

JWT_SECRET = os.environ.get("JWT_SECRET", "")
JWT_ALGORITHM = "HS256"
JWT_AUDIENCE = "authenticated"


def create_access_token(user_id: str, email: str) -> str:
    now = int(time.time())
    payload = {
        "sub": user_id,
        "email": email,
        "aud": JWT_AUDIENCE,
        "role": "authenticated",
        "iat": now,
        "exp": now + 3600,
    }
    return jwt.encode(payload, JWT_SECRET, algorithm=JWT_ALGORITHM)


def _decode_token_hs256(token: str) -> dict:
    payload = jwt.decode(
        token,
        JWT_SECRET,
        algorithms=[JWT_ALGORITHM],
        audience=JWT_AUDIENCE,
    )
    return payload


def _decode_token_supabase(token: str) -> dict:
    from .supabase_client import get_supabase
    supabase = get_supabase()
    response = supabase.auth.get_user(token)
    user = response.user
    if not user:
        raise ValueError("No user found")
    return {"sub": user.id, "email": user.email}


async def get_current_user(
    credentials: HTTPAuthorizationCredentials = Depends(security),
) -> dict:
    token = credentials.credentials

    # Method 1: Try HS256 (our self-signed tokens from verify-qr / login-pin)
    try:
        payload = _decode_token_hs256(token)
        user_id = payload.get("sub")
        email = payload.get("email")
        if user_id:
            return {"sub": user_id, "email": email}
    except JWTError:
        pass
    except Exception as e:
        logger.debug(f"HS256 decode failed: {e}")

    # Method 2: Try Supabase client (Supabase-issued tokens from login/register)
    try:
        payload = _decode_token_supabase(token)
        user_id = payload.get("sub")
        email = payload.get("email")
        if user_id:
            return {"sub": user_id, "email": email}
    except Exception as e:
        logger.debug(f"Supabase auth failed: {e}")

    raise HTTPException(
        status_code=status.HTTP_401_UNAUTHORIZED,
        detail="Invalid token",
    )
