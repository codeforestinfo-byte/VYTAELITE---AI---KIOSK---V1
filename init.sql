CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "vector";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    hashed_password VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) DEFAULT '',
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE password_reset_tokens (
    id SERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_password_reset_tokens_token ON password_reset_tokens(token);
CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens(user_id);

CREATE TABLE wellness_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    age INTEGER,
    gender VARCHAR(50),
    height_cm DECIMAL(5,1),
    weight_kg DECIMAL(5,1),
    activity_level VARCHAR(50),
    monthly_budget DECIMAL(10,2),
    dietary_preferences JSONB DEFAULT '[]'::jsonb,
    allergies JSONB DEFAULT '[]'::jsonb,
    sensitivities JSONB DEFAULT '[]'::jsonb,
    digestive_concerns JSONB DEFAULT '[]'::jsonb,
    lifestyle_factors JSONB DEFAULT '[]'::jsonb,
    goals JSONB DEFAULT '[]'::jsonb,
    profile_embedding vector(384),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    brand VARCHAR(100),
    price DECIMAL(10,2) NOT NULL,
    image_url VARCHAR(500),
    attributes JSONB DEFAULT '{}'::jsonb,
    embedding vector(384),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX ON products USING ivfflat (embedding vector_cosine_ops) WITH (lists = 10);
CREATE INDEX ON wellness_profiles USING ivfflat (profile_embedding vector_cosine_ops) WITH (lists = 10);

INSERT INTO products (name, description, category, brand, price, image_url, attributes) VALUES
('Plant Protein Isolate', 'Organic pea and rice protein blend for clean muscle building. 25g protein per serving.', 'protein', 'VegaSport', 49.99, '/images/plant-protein.jpg', '{"dietary_labels": ["vegan", "gluten_free", "soy_free"], "allergens": [], "benefits": ["muscle_building", "recovery", "weight_management"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "protein_g": 25, "servings": 30}'),
('Whey Protein Isolate', 'Pure whey isolate with 27g protein per serving. Low carb, low fat formula for lean muscle.', 'protein', 'OptimumNutrition', 54.99, '/images/whey-isolate.jpg', '{"dietary_labels": ["gluten_free"], "allergens": ["milk"], "benefits": ["muscle_building", "recovery"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": true, "contains_gluten": false, "protein_g": 27, "servings": 30}'),
('Whey Concentrate Protein', 'Classic whey concentrate with 24g protein. Great value for everyday protein supplementation.', 'protein', 'MyProtein', 34.99, '/images/whey-concentrate.jpg', '{"dietary_labels": [], "allergens": ["milk"], "benefits": ["muscle_building", "recovery"], "caffeine_mg": 0, "contains_lactose": true, "contains_whey": true, "contains_gluten": false, "protein_g": 24, "servings": 40}'),
('Electrolyte Hydration Mix', 'Zero-sugar electrolyte blend with sodium, potassium, and magnesium for optimal hydration.', 'electrolytes', 'LiquidIV', 24.99, '/images/electrolytes.jpg', '{"dietary_labels": ["vegan", "gluten_free", "sugar_free"], "allergens": [], "benefits": ["hydration", "energy", "recovery", "endurance"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 16}'),
('Creatine Monohydrate', 'Micronized creatine monohydrate for strength and power. 5g per serving, unflavored.', 'creatine', 'BulkSupplements', 19.99, '/images/creatine.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["muscle_building", "strength", "performance"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Magnesium Glycinate', 'Highly absorbable magnesium glycinate for muscle relaxation, sleep, and recovery. 400mg elemental magnesium.', 'magnesium', 'NaturalCalm', 22.99, '/images/magnesium.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["sleep", "recovery", "muscle_relaxation", "stress_relief"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Sleep Support Formula', 'Natural blend of melatonin, L-theanine, chamomile, and valerian root for restful sleep.', 'sleep_support', 'ZzzQuil', 18.99, '/images/sleep-support.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["sleep", "relaxation", "stress_relief"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('High Stim Pre-Workout', 'Maximum energy formula with 350mg caffeine, beta-alanine, and citrulline for intense workouts.', 'pre_workout', 'C4Original', 29.99, '/images/high-stim.jpg', '{"dietary_labels": [], "allergens": ["milk"], "benefits": ["energy", "performance", "focus"], "caffeine_mg": 350, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Low Stim Pre-Workout', 'Moderate energy with 100mg natural caffeine from green tea, plus focus-enhancing nootropics.', 'pre_workout', 'Alphamine', 32.99, '/images/low-stim.jpg', '{"dietary_labels": ["gluten_free"], "allergens": [], "benefits": ["energy", "focus"], "caffeine_mg": 100, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Stim-Free Pre-Workout', 'Caffeine-free pump and endurance formula with citrulline, beta-alanine, and beetroot.', 'pre_workout', 'PumpMode', 27.99, '/images/stim-free.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["performance", "endurance", "muscle_pump"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Daily Multivitamin', 'Complete daily multivitamin with 25 essential vitamins and minerals for overall health.', 'multivitamin', 'Centrum', 15.99, '/images/multivitamin.jpg', '{"dietary_labels": ["gluten_free"], "allergens": [], "benefits": ["overall_health", "immunity", "energy"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 90}'),
('Omega-3 Fish Oil', 'Triple strength fish oil with 900mg EPA/DHA for heart, brain, and joint health.', 'omega3', 'Nordic Naturals', 28.99, '/images/fish-oil.jpg', '{"dietary_labels": ["gluten_free"], "allergens": ["fish"], "benefits": ["heart_health", "brain_health", "joint_health", "inflammation"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Vitamin D3 + K2', 'Synergistic D3 and K2 formula for bone health, immunity, and calcium absorption. 5000 IU D3.', 'vitamin', 'SportsResearch', 16.99, '/images/vitamind.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["bone_health", "immunity", "mood"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('BCAA Recovery Powder', 'Branch chain amino acids 2:1:1 ratio for muscle recovery and reduced soreness.', 'amino_acids', 'Xtend', 26.99, '/images/bcaa.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["recovery", "muscle_building", "endurance"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Ashwagandha KSM-66', 'Clinically studied ashwagandha root extract for stress, cortisol, and recovery.', 'adaptogen', 'JarrowFormulas', 19.99, '/images/ashwagandha.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["stress_relief", "sleep", "recovery", "energy"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Probiotic 50 Billion CFU', 'Multi-strain probiotic with 50 billion CFUs for digestive health and gut balance.', 'probiotic', 'GardenOfLife', 34.99, '/images/probiotic.jpg', '{"dietary_labels": ["vegan", "gluten_free", "dairy_free"], "allergens": [], "benefits": ["digestive_health", "immunity", "gut_health"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Collagen Peptides', 'Hydrolyzed collagen peptides for skin, hair, nails, and joint support. Unflavored.', 'collagen', 'VitalProteins', 27.99, '/images/collagen.jpg', '{"dietary_labels": ["gluten_free"], "allergens": [], "benefits": ["skin_health", "joint_health", "hair_nails"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 28}'),
('Green Superfood Powder', 'Organic greens blend with spirulina, chlorella, and 20+ nutrient-dense ingredients.', 'greens', 'AthleticGreens', 59.99, '/images/greens.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": ["soy"], "benefits": ["overall_health", "immunity", "energy", "digestive_health"], "caffeine_mg": 30, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Lions Mane Mushroom', 'Organic lions mane extract for cognitive function, focus, and nerve health.', 'nootropic', 'RealMushrooms', 29.99, '/images/lionsmane.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["focus", "cognitive_function", "nerve_health"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Coconut Water Powder', 'Natural coconut water powder with electrolytes. Great for hydration and recovery.', 'electrolytes', 'Tocos', 14.99, '/images/coconut-water.jpg', '{"dietary_labels": ["vegan", "gluten_free", "raw"], "allergens": [], "benefits": ["hydration", "recovery"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 20}'),
('Zinc + Vitamin C', 'Immune support combo with 30mg zinc and 1000mg vitamin C for year-round wellness.', 'vitamin', 'NOWFoods', 11.99, '/images/zinc-vitc.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["immunity", "overall_health"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Beta-Alanine', 'Pure beta-alanine for muscular endurance and buffering lactic acid during training.', 'performance', 'Nutricost', 18.99, '/images/beta-alanine.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["endurance", "performance", "muscle_building"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 60}'),
('Turkesterone Extract', 'Premium turkesterone for muscle protein synthesis and natural anabolic support.', 'adaptogen', 'Hi-Tech', 44.99, '/images/turkesterone.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["muscle_building", "recovery", "performance"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}'),
('Prebiotic Fiber', 'Organic acacia and fructooligosaccharides for gut health and feeding beneficial bacteria.', 'fiber', 'PhysiciansChoice', 21.99, '/images/prebiotic.jpg', '{"dietary_labels": ["vegan", "gluten_free"], "allergens": [], "benefits": ["digestive_health", "gut_health"], "caffeine_mg": 0, "contains_lactose": false, "contains_whey": false, "contains_gluten": false, "servings": 30}');
