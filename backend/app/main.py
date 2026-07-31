import os
import time
from collections import defaultdict
from contextlib import asynccontextmanager
from dotenv import load_dotenv
from fastapi import FastAPI, Request, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from starlette.middleware.base import BaseHTTPMiddleware
from .database import get_pool, close_pool, get_products_without_embeddings, update_all_product_embeddings
from .routers import auth, profile, recommendations, products
from .embeddings import embed_product, format_vector_for_pgvector

load_dotenv()


# --- Rate Limiter ---

class RateLimitMiddleware(BaseHTTPMiddleware):
    def __init__(self, app, max_requests: int = 10, window_seconds: int = 60):
        super().__init__(app)
        self.max_requests = max_requests
        self.window_seconds = window_seconds
        self._requests: dict[str, list[float]] = defaultdict(list)

    def _get_client_ip(self, request: Request) -> str:
        forwarded = request.headers.get("X-Forwarded-For")
        if forwarded:
            return forwarded.split(",")[0].strip()
        return request.client.host if request.client else "unknown"

    async def dispatch(self, request: Request, call_next):
        # Only rate-limit verify-qr endpoint
        if request.url.path == "/api/v1/auth/verify-qr" and request.method == "POST":
            client_ip = self._get_client_ip(request)
            now = time.time()
            cutoff = now - self.window_seconds

            # Clean old entries
            self._requests[client_ip] = [
                t for t in self._requests[client_ip] if t > cutoff
            ]

            if len(self._requests[client_ip]) >= self.max_requests:
                raise HTTPException(
                    status_code=429,
                    detail="Too many QR verification attempts. Please try again later.",
                )

            self._requests[client_ip].append(now)

        response = await call_next(request)
        return response


async def _backfill_embeddings():
    missing = await get_products_without_embeddings()
    if missing:
        embeddings = []
        for row in missing:
            prod = dict(row)
            if isinstance(prod.get("attributes"), str):
                import json
                prod["attributes"] = json.loads(prod["attributes"])
            vec = embed_product(prod)
            embeddings.append({
                "product_id": str(prod["id"]),
                "embedding_str": format_vector_for_pgvector(vec),
            })
        await update_all_product_embeddings(embeddings)


@asynccontextmanager
async def lifespan(app: FastAPI):
    await get_pool()
    await _backfill_embeddings()
    yield
    await close_pool()


app = FastAPI(title="VYTA API", version="1.0.0", lifespan=lifespan)

# --- CORS (restricted to kiosk/web domains) ---
allowed_origins = [
    origin.strip()
    for origin in os.getenv("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000").split(",")
    if origin.strip()
]
app.add_middleware(
    CORSMiddleware,
    allow_origins=allowed_origins,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# --- Rate Limiting ---
app.add_middleware(RateLimitMiddleware, max_requests=10, window_seconds=60)

app.include_router(auth.router)
app.include_router(profile.router)
app.include_router(recommendations.router)
app.include_router(products.router)


@app.get("/api/v1/health")
async def health():
    return {"status": "ok"}
