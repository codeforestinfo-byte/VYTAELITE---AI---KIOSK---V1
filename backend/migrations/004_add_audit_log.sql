-- Migration 004: Add QR scan audit log table
-- Run this AFTER 003_add_permanent_qr.sql

-- Audit log for tracking QR scan attempts
CREATE TABLE IF NOT EXISTS qr_scan_audit (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    qr_type VARCHAR(20) NOT NULL CHECK (qr_type IN ('dynamic', 'permanent')),
    token_used VARCHAR(255) NOT NULL,
    scanned_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    kiosk_ip VARCHAR(45),
    success BOOLEAN DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_qr_scan_audit_user_id ON qr_scan_audit(user_id);
CREATE INDEX IF NOT EXISTS idx_qr_scan_audit_scanned_at ON qr_scan_audit(scanned_at);
