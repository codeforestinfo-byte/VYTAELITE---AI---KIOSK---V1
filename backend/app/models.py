from pydantic import BaseModel, EmailStr
from typing import Optional, List
from datetime import datetime


class UserRegister(BaseModel):
    email: str
    password: str
    full_name: Optional[str] = None


class UserLogin(BaseModel):
    email: str
    password: str


class GoogleSignInRequest(BaseModel):
    id_token: str


class FirebaseLoginRequest(BaseModel):
    id_token: str


class TokenResponse(BaseModel):
    access_token: str
    token_type: str = "bearer"


class GoalItem(BaseModel):
    name: str
    priority: str = "medium"


class WellnessProfile(BaseModel):
    age: Optional[int] = None
    gender: Optional[str] = None
    height_cm: Optional[float] = None
    weight_kg: Optional[float] = None
    activity_level: Optional[str] = None
    monthly_budget: Optional[float] = None
    dietary_preferences: List[str] = []
    allergies: List[str] = []
    sensitivities: List[str] = []
    digestive_concerns: List[str] = []
    lifestyle_factors: List[str] = []
    goals: List[GoalItem] = []


class WellnessProfileResponse(BaseModel):
    id: str
    user_id: str
    age: Optional[int] = None
    gender: Optional[str] = None
    height_cm: Optional[float] = None
    weight_kg: Optional[float] = None
    activity_level: Optional[str] = None
    monthly_budget: Optional[float] = None
    dietary_preferences: List[str] = []
    allergies: List[str] = []
    sensitivities: List[str] = []
    digestive_concerns: List[str] = []
    lifestyle_factors: List[str] = []
    goals: List[GoalItem] = []
    created_at: Optional[str] = None
    updated_at: Optional[str] = None


class RecommendationItem(BaseModel):
    product_id: str
    name: str
    brand: str
    category: str
    price: float
    image_url: Optional[str] = None
    score: float
    reason: str


class RecommendationResponse(BaseModel):
    recommendations: List[RecommendationItem]
    profile_summary: Optional[str] = None


class ProductResponse(BaseModel):
    id: str
    name: str
    description: Optional[str] = None
    category: str
    brand: Optional[str] = None
    price: float
    image_url: Optional[str] = None
    attributes: dict = {}


# --- Kiosk / Mobile App Models ---

class SetPinRequest(BaseModel):
    pin: str


class LoginPinRequest(BaseModel):
    email: str
    pin: str


class QrTokenResponse(BaseModel):
    token: str
    expires_at: str


class PermanentQrResponse(BaseModel):
    token: str
    created_at: str


class QrVerifyRequest(BaseModel):
    token: str


class QrVerifyResponse(BaseModel):
    access_token: str
    user_id: str
    email: str
    requires_pin: bool = False


class MyQrResponse(BaseModel):
    exists: bool
    token: Optional[str] = None
    created_at: Optional[str] = None
    scan_count: int = 0
    last_scanned_at: Optional[str] = None


class RecommendationHistoryItem(BaseModel):
    id: str
    recommendations: List[RecommendationItem]
    profile_summary: Optional[str] = None
    created_at: str


class UserProfileResponse(BaseModel):
    id: str
    email: str
    full_name: Optional[str] = None
    is_active: bool = True
    has_profile: bool = False
    has_pin: bool = False
