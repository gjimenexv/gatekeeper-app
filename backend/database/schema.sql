-- Gatekeeper Application Database Schema
-- PostgreSQL Database Schema
-- Created: 2025-10-07

-- Enable UUID extension for generating unique identifiers
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create custom ENUM types
CREATE TYPE user_role AS ENUM ('landlord', 'security', 'guest');
CREATE TYPE request_status AS ENUM ('pending', 'approved', 'denied', 'revoked');
CREATE TYPE entry_type AS ENUM ('single', 'date_range', 'recurring');
CREATE TYPE validation_result AS ENUM ('success', 'failed', 'expired', 'revoked', 'already_used');

-- =====================================================
-- Users Table
-- =====================================================
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    role user_role NOT NULL DEFAULT 'landlord',
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    verification_token VARCHAR(255),
    reset_token VARCHAR(255),
    reset_token_expiry TIMESTAMP WITH TIME ZONE,
    properties JSONB, -- Store property/unit identifiers as JSON array
    notification_prefs JSONB, -- Store notification settings as JSON object
    CONSTRAINT users_email_check CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

-- Create index for soft deletes and email lookups
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role ON users(role) WHERE deleted_at IS NULL;

-- =====================================================
-- Entry Requests Table
-- =====================================================
CREATE TABLE entry_requests (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    landlord_id INTEGER NOT NULL,
    guest_name VARCHAR(255) NOT NULL,
    guest_email VARCHAR(255) NOT NULL,
    guest_phone VARCHAR(50),
    purpose TEXT,
    status request_status NOT NULL DEFAULT 'pending',
    entry_type entry_type NOT NULL DEFAULT 'single',
    valid_from TIMESTAMP WITH TIME ZONE NOT NULL,
    valid_until TIMESTAMP WITH TIME ZONE NOT NULL,
    comments TEXT,
    approval_comment TEXT,
    CONSTRAINT fk_landlord FOREIGN KEY (landlord_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT entry_requests_dates_check CHECK (valid_until > valid_from)
);

-- Create indexes for performance
CREATE INDEX idx_entry_requests_deleted_at ON entry_requests(deleted_at);
CREATE INDEX idx_entry_requests_landlord_id ON entry_requests(landlord_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_requests_status ON entry_requests(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_requests_guest_email ON entry_requests(guest_email) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_requests_valid_dates ON entry_requests(valid_from, valid_until) WHERE deleted_at IS NULL;

-- =====================================================
-- QR Codes Table
-- =====================================================
CREATE TABLE qr_codes (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    entry_request_id INTEGER NOT NULL UNIQUE,
    code VARCHAR(255) NOT NULL UNIQUE,
    signature VARCHAR(512) NOT NULL,
    image_data BYTEA,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    used_count INTEGER NOT NULL DEFAULT 0,
    last_used_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_entry_request FOREIGN KEY (entry_request_id) REFERENCES entry_requests(id) ON DELETE CASCADE
);

-- Create indexes for QR code lookups
CREATE INDEX idx_qr_codes_deleted_at ON qr_codes(deleted_at);
CREATE UNIQUE INDEX idx_qr_codes_code ON qr_codes(code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_qr_codes_entry_request_id ON qr_codes(entry_request_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_qr_codes_is_active ON qr_codes(is_active) WHERE deleted_at IS NULL;

-- =====================================================
-- Entry Logs Table
-- =====================================================
CREATE TABLE entry_logs (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    entry_request_id INTEGER NOT NULL,
    security_user_id INTEGER,
    validation_time TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    result validation_result NOT NULL,
    guest_name VARCHAR(255),
    landlord_name VARCHAR(255),
    notes TEXT,
    manual_override BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT fk_entry_log_entry_request FOREIGN KEY (entry_request_id) REFERENCES entry_requests(id) ON DELETE CASCADE,
    CONSTRAINT fk_entry_log_security_user FOREIGN KEY (security_user_id) REFERENCES users(id) ON DELETE SET NULL
);

-- Create indexes for logging and reporting
CREATE INDEX idx_entry_logs_deleted_at ON entry_logs(deleted_at);
CREATE INDEX idx_entry_logs_entry_request_id ON entry_logs(entry_request_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_logs_security_user_id ON entry_logs(security_user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_logs_validation_time ON entry_logs(validation_time DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_entry_logs_result ON entry_logs(result) WHERE deleted_at IS NULL;

-- =====================================================
-- Trigger Functions for Updated At Timestamp
-- =====================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply triggers to all tables
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_entry_requests_updated_at
    BEFORE UPDATE ON entry_requests
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_qr_codes_updated_at
    BEFORE UPDATE ON qr_codes
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_entry_logs_updated_at
    BEFORE UPDATE ON entry_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- Views for Common Queries
-- =====================================================

-- Active Entry Requests with QR Codes
CREATE VIEW active_entries AS
SELECT
    er.id,
    er.landlord_id,
    u.name AS landlord_name,
    u.email AS landlord_email,
    er.guest_name,
    er.guest_email,
    er.guest_phone,
    er.purpose,
    er.status,
    er.entry_type,
    er.valid_from,
    er.valid_until,
    qr.code AS qr_code,
    qr.is_active AS qr_active,
    qr.used_count
FROM entry_requests er
JOIN users u ON er.landlord_id = u.id
LEFT JOIN qr_codes qr ON er.id = qr.entry_request_id
WHERE er.deleted_at IS NULL
  AND u.deleted_at IS NULL
  AND er.status = 'approved'
  AND er.valid_until > CURRENT_TIMESTAMP;

-- Entry Statistics by Landlord
CREATE VIEW landlord_entry_stats AS
SELECT
    u.id AS landlord_id,
    u.name AS landlord_name,
    u.email AS landlord_email,
    COUNT(DISTINCT er.id) AS total_requests,
    COUNT(DISTINCT CASE WHEN er.status = 'pending' THEN er.id END) AS pending_requests,
    COUNT(DISTINCT CASE WHEN er.status = 'approved' THEN er.id END) AS approved_requests,
    COUNT(DISTINCT CASE WHEN er.status = 'denied' THEN er.id END) AS denied_requests,
    COUNT(DISTINCT el.id) AS total_validations,
    COUNT(DISTINCT CASE WHEN el.result = 'success' THEN el.id END) AS successful_entries
FROM users u
LEFT JOIN entry_requests er ON u.id = er.landlord_id AND er.deleted_at IS NULL
LEFT JOIN entry_logs el ON er.id = el.entry_request_id AND el.deleted_at IS NULL
WHERE u.deleted_at IS NULL AND u.role = 'landlord'
GROUP BY u.id, u.name, u.email;

-- Recent Entry Log Activity
CREATE VIEW recent_entry_activity AS
SELECT
    el.id,
    el.validation_time,
    el.result,
    el.guest_name,
    el.landlord_name,
    er.purpose,
    er.entry_type,
    su.name AS security_user_name,
    el.manual_override,
    el.notes
FROM entry_logs el
JOIN entry_requests er ON el.entry_request_id = er.id
LEFT JOIN users su ON el.security_user_id = su.id
WHERE el.deleted_at IS NULL
ORDER BY el.validation_time DESC;

-- =====================================================
-- Functions for Business Logic
-- =====================================================

-- Function to check if a QR code is valid
CREATE OR REPLACE FUNCTION is_qr_code_valid(qr_code_value VARCHAR)
RETURNS TABLE (
    is_valid BOOLEAN,
    reason VARCHAR,
    entry_request_id INTEGER,
    guest_name VARCHAR,
    landlord_name VARCHAR,
    entry_type entry_type,
    used_count INTEGER,
    can_enter BOOLEAN
) AS $$
DECLARE
    v_qr_record RECORD;
    v_entry_record RECORD;
BEGIN
    -- Find QR code
    SELECT * INTO v_qr_record
    FROM qr_codes qr
    WHERE qr.code = qr_code_value
      AND qr.deleted_at IS NULL;

    -- Check if QR code exists
    IF NOT FOUND THEN
        RETURN QUERY SELECT FALSE, 'QR code not found'::VARCHAR, NULL::INTEGER, NULL::VARCHAR, NULL::VARCHAR, NULL::entry_type, NULL::INTEGER, FALSE;
        RETURN;
    END IF;

    -- Check if QR code is active
    IF v_qr_record.is_active = FALSE THEN
        RETURN QUERY SELECT FALSE, 'QR code is inactive'::VARCHAR, v_qr_record.entry_request_id, NULL::VARCHAR, NULL::VARCHAR, NULL::entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    -- Get entry request details
    SELECT er.*, u.name AS landlord_name
    INTO v_entry_record
    FROM entry_requests er
    JOIN users u ON er.landlord_id = u.id
    WHERE er.id = v_qr_record.entry_request_id
      AND er.deleted_at IS NULL;

    -- Check if entry request exists
    IF NOT FOUND THEN
        RETURN QUERY SELECT FALSE, 'Entry request not found'::VARCHAR, v_qr_record.entry_request_id, NULL::VARCHAR, NULL::VARCHAR, NULL::entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    -- Check status
    IF v_entry_record.status = 'revoked' THEN
        RETURN QUERY SELECT FALSE, 'Entry request revoked'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    IF v_entry_record.status != 'approved' THEN
        RETURN QUERY SELECT FALSE, 'Entry request not approved'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    -- Check validity period
    IF CURRENT_TIMESTAMP < v_entry_record.valid_from THEN
        RETURN QUERY SELECT FALSE, 'Entry request not yet valid'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    IF CURRENT_TIMESTAMP > v_entry_record.valid_until THEN
        RETURN QUERY SELECT FALSE, 'Entry request expired'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    -- Check single-use restriction
    IF v_entry_record.entry_type = 'single' AND v_qr_record.used_count > 0 THEN
        RETURN QUERY SELECT FALSE, 'Single-use QR code already used'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, FALSE;
        RETURN;
    END IF;

    -- All checks passed
    RETURN QUERY SELECT TRUE, 'Valid'::VARCHAR, v_entry_record.id, v_entry_record.guest_name, v_entry_record.landlord_name, v_entry_record.entry_type, v_qr_record.used_count, TRUE;
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- Seed Data (Optional - for development/testing)
-- =====================================================

-- Insert default security user
-- Password: SecurePass123! (should be changed in production)
-- INSERT INTO users (email, password, name, role, email_verified)
-- VALUES
--     ('security@gatekeeper.com', '$2a$10$YourHashedPasswordHere', 'Security Guard', 'security', TRUE),
--     ('landlord@example.com', '$2a$10$YourHashedPasswordHere', 'John Landlord', 'landlord', TRUE);

-- =====================================================
-- Database Permissions (Recommended)
-- =====================================================

-- Create application user with limited permissions
-- CREATE USER gatekeeper_app WITH PASSWORD 'your_secure_password';
-- GRANT CONNECT ON DATABASE gatekeeper_db TO gatekeeper_app;
-- GRANT USAGE ON SCHEMA public TO gatekeeper_app;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO gatekeeper_app;
-- GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO gatekeeper_app;
-- ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO gatekeeper_app;
-- ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO gatekeeper_app;

-- =====================================================
-- Maintenance and Cleanup
-- =====================================================

-- Function to cleanup expired tokens
CREATE OR REPLACE FUNCTION cleanup_expired_tokens()
RETURNS void AS $$
BEGIN
    UPDATE users
    SET
        reset_token = NULL,
        reset_token_expiry = NULL
    WHERE reset_token_expiry < CURRENT_TIMESTAMP
      AND reset_token IS NOT NULL;
END;
$$ LANGUAGE plpgsql;

-- Schedule periodic cleanup (requires pg_cron extension)
-- SELECT cron.schedule('cleanup-tokens', '0 * * * *', 'SELECT cleanup_expired_tokens();');

-- =====================================================
-- Comments for Documentation
-- =====================================================

COMMENT ON TABLE users IS 'Stores all user accounts including landlords, security personnel, and guests';
COMMENT ON TABLE entry_requests IS 'Stores all entry requests created by landlords or submitted by guests';
COMMENT ON TABLE qr_codes IS 'Stores QR code data associated with approved entry requests';
COMMENT ON TABLE entry_logs IS 'Audit log of all entry validation attempts';

COMMENT ON COLUMN users.properties IS 'JSON array of property/unit identifiers that the landlord manages';
COMMENT ON COLUMN users.notification_prefs IS 'JSON object containing user notification preferences';
COMMENT ON COLUMN qr_codes.signature IS 'Cryptographic signature to prevent QR code forgery';
COMMENT ON COLUMN qr_codes.image_data IS 'Binary data of the QR code image in PNG format';
COMMENT ON COLUMN entry_logs.manual_override IS 'Indicates if entry was manually approved by security despite validation failure';
