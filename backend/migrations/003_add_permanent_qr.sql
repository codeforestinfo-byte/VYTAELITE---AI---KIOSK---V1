-- Migration 003: Add permanent QR code support
-- Run this AFTER 002_add_kiosk_tables.sql

-- Add permanent QR columns to qr_codes table
ALTER TABLE qr_codes ADD COLUMN IF NOT EXISTS is_permanent BOOLEAN DEFAULT FALSE;
ALTER TABLE qr_codes ADD COLUMN IF NOT EXISTS scan_count INTEGER DEFAULT 0;
ALTER TABLE qr_codes ADD COLUMN IF NOT EXISTS last_scanned_at TIMESTAMP WITH TIME ZONE;

-- Allow expires_at to be NULL for permanent tokens (they never expire)
ALTER TABLE qr_codes ALTER COLUMN expires_at DROP NOT NULL;

-- Create unique partial index: one permanent QR per user
-- Uses COALESCE to handle multiple rows (only one can be is_permanent=TRUE per user)
CREATE UNIQUE INDEX IF NOT EXISTS idx_qr_codes_one_permanent_per_user
    ON qr_codes (user_id)
    WHERE is_permanent = TRUE;

-- Index for quickly finding a user's permanent QR
CREATE INDEX IF NOT EXISTS idx_qr_codes_permanent_lookup
    ON qr_codes (user_id, token)
    WHERE is_permanent = TRUE;
