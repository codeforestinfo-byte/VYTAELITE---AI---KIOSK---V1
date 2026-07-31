-- Migration 002: Add kiosk support tables (PIN, QR, recommendation history)
-- Run this AFTER init.sql

-- User PINs for kiosk quick login
CREATE TABLE IF NOT EXISTS user_pins (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pin_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- QR codes for kiosk login (supports both dynamic and permanent tokens)
CREATE TABLE IF NOT EXISTS qr_codes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE,
    used BOOLEAN DEFAULT FALSE,
    is_permanent BOOLEAN DEFAULT FALSE,
    scan_count INTEGER DEFAULT 0,
    last_scanned_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_qr_codes_token ON qr_codes(token);
CREATE INDEX IF NOT EXISTS idx_qr_codes_user_id ON qr_codes(user_id);

-- One permanent QR per user (partial unique index)
CREATE UNIQUE INDEX IF NOT EXISTS idx_qr_codes_one_permanent_per_user
    ON qr_codes (user_id)
    WHERE is_permanent = TRUE;

-- Fast lookup for user's permanent QR
CREATE INDEX IF NOT EXISTS idx_qr_codes_permanent_lookup
    ON qr_codes (user_id, token)
    WHERE is_permanent = TRUE;

-- Recommendation history (stores past kiosk sessions)
CREATE TABLE IF NOT EXISTS recommendation_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recommendations JSONB NOT NULL DEFAULT '[]'::jsonb,
    profile_summary TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recommendation_history_user_id ON recommendation_history(user_id);

-- Add full_name column to users if not exists
ALTER TABLE users ADD COLUMN IF NOT EXISTS full_name VARCHAR(255);
