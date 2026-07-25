from pydantic import BaseModel, EmailStr
from typing import Optional, List
from datetime import datetime


class UserRegister(BaseModel):
    email: str
    password: str


class UserLogin(BaseModel):
    email: str
    password: str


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
