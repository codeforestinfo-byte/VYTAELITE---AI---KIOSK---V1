export interface GoalItem {
  name: string;
  priority: string;
}

export interface WellnessProfile {
  age?: number | null;
  gender?: string | null;
  height_cm?: number | null;
  weight_kg?: number | null;
  activity_level?: string | null;
  monthly_budget?: number | null;
  dietary_preferences: string[];
  allergies: string[];
  sensitivities: string[];
  digestive_concerns: string[];
  lifestyle_factors: string[];
  goals: GoalItem[];
}

export interface Product {
  id: string;
  name: string;
  description?: string;
  category: string;
  brand?: string;
  price: number;
  image_url?: string;
  attributes: Record<string, any>;
}

export interface Recommendation {
  product_id: string;
  name: string;
  brand: string;
  category: string;
  price: number;
  image_url?: string;
  score: number;
  reason: string;
}

export interface RecommendationResponse {
  recommendations: Recommendation[];
  profile_summary?: string;
}

export interface AuthResponse {
  access_token: string;
  token_type: string;
}
