import hashlib
import struct
import math
from typing import List, Dict, Any, Optional


EMBEDDING_DIM = 384


def _hash_to_float(value: str) -> float:
    h = hashlib.sha256(value.encode("utf-8")).digest()
    raw_int = struct.unpack_from(">I", h)[0]
    return (raw_int / 0xFFFFFFFF) * 2 - 1


def _hash_to_index(value: str) -> int:
    h = hashlib.sha256(value.encode("utf-8")).digest()
    return struct.unpack_from(">I", h)[0] % EMBEDDING_DIM


def _build_sparse_embedding(tokens: List[str], dim: int = EMBEDDING_DIM) -> List[float]:
    vec = [0.0] * dim
    for token in tokens:
        idx = _hash_to_index(token)
        weight = _hash_to_float(token)
        vec[idx] += weight
    norm = sum(v * v for v in vec) ** 0.5
    if norm > 0:
        vec = [v / norm for v in vec]
    vec = [0.0 if math.isnan(v) or math.isinf(v) else v for v in vec]
    return vec


def embed_product(product: Dict[str, Any]) -> List[float]:
    tokens = []

    tokens.append(f"cat:{product.get('category', '').lower()}")
    tokens.append(f"brand:{product.get('brand', '').lower()}")

    attrs = product.get("attributes", {})

    for benefit in attrs.get("benefits", []):
        tokens.append(f"benefit:{benefit.lower()}")

    for label in attrs.get("dietary_labels", []):
        tokens.append(f"diet:{label.lower()}")

    for allergen in attrs.get("allergens", []):
        tokens.append(f"allergen:{allergen.lower()}")

    price = float(product.get("price", 0))
    if price < 20:
        tokens.append("price:low")
    elif price < 35:
        tokens.append("price:mid")
    elif price < 50:
        tokens.append("price:high")
    else:
        tokens.append("price:premium")

    if attrs.get("caffeine_mg", 0) > 200:
        tokens.append("caffeine:high")
    elif attrs.get("caffeine_mg", 0) > 50:
        tokens.append("caffeine:moderate")
    else:
        tokens.append("caffeine:none")

    if attrs.get("protein_g", 0) > 20:
        tokens.append("protein:high")
    elif attrs.get("protein_g", 0) > 10:
        tokens.append("protein:moderate")

    if attrs.get("contains_whey"):
        tokens.append("contains:whey")
    if attrs.get("contains_lactose"):
        tokens.append("contains:lactose")
    if attrs.get("contains_gluten"):
        tokens.append("contains:gluten")

    name_tokens = product.get("name", "").lower().split()
    for word in name_tokens:
        if len(word) > 2:
            tokens.append(f"name:{word}")

    return _build_sparse_embedding(tokens)


def embed_profile(profile: Dict[str, Any]) -> List[float]:
    tokens = []

    for goal in profile.get("goals", []):
        goal_name = goal.get("name", "") if isinstance(goal, dict) else str(goal)
        tokens.append(f"goal:{goal_name.lower()}")
        tokens.append(f"goal:{goal_name.lower().replace('_', ' ')}")

    for pref in profile.get("dietary_preferences", []):
        tokens.append(f"diet:{pref.lower()}")

    for allergy in profile.get("allergies", []):
        tokens.append(f"allergy:{allergy.lower()}")

    for sens in profile.get("sensitivities", []):
        tokens.append(f"sensitivity:{sens.lower()}")

    for concern in profile.get("digestive_concerns", []):
        tokens.append(f"digestive:{concern.lower()}")

    for factor in profile.get("lifestyle_factors", []):
        tokens.append(f"lifestyle:{factor.lower()}")

    activity = profile.get("activity_level", "")
    if activity:
        tokens.append(f"activity:{activity.lower()}")

    budget = float(profile.get("monthly_budget", 0) or 0)
    if budget > 0:
        if budget < 30:
            tokens.append("budget:low")
        elif budget < 60:
            tokens.append("budget:moderate")
        else:
            tokens.append("budget:high")

    age = profile.get("age")
    if age:
        age = int(age)
        if age < 25:
            tokens.append("age:young")
        elif age < 40:
            tokens.append("age:adult")
        elif age < 55:
            tokens.append("age:middle")
        else:
            tokens.append("age:mature")

    weight = float(profile.get("weight_kg", 0) or 0)
    if weight > 0:
        if weight < 60:
            tokens.append("weight:light")
        elif weight < 85:
            tokens.append("weight:medium")
        else:
            tokens.append("weight:heavy")

    return _build_sparse_embedding(tokens)


def cosine_similarity(a: List[float], b: List[float]) -> float:
    dot = sum(x * y for x, y in zip(a, b))
    norm_a = sum(x * x for x in a) ** 0.5
    norm_b = sum(x * x for x in b) ** 0.5
    if norm_a == 0 or norm_b == 0:
        return 0.0
    return dot / (norm_a * norm_b)


def format_vector_for_pgvector(vec: List[float]) -> str:
    return "[" + ",".join(f"{v:.6f}" for v in vec) + "]"
