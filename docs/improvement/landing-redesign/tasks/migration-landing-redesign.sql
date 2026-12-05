-- ============================================================================
-- Migration 17: Landing Page Redesign, Promotions & Skin Quiz
-- Idempotent SQL (aman dijalankan langsung di Supabase SQL Editor / psql).
-- Tetap sinkron dengan sc-pos-be/internal/database/migrations.go.
-- ============================================================================

BEGIN;

-- 1. Extend tabel services (metadata katalog landing page; harga tetap internal)
ALTER TABLE services ADD COLUMN IF NOT EXISTS slug VARCHAR(120);
ALTER TABLE services ADD COLUMN IF NOT EXISTS subtitle VARCHAR(255);
ALTER TABLE services ADD COLUMN IF NOT EXISTS landing_category VARCHAR(60);
ALTER TABLE services ADD COLUMN IF NOT EXISTS icon_key VARCHAR(120);
ALTER TABLE services ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE services ADD COLUMN IF NOT EXISTS show_on_landing BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE services ADD COLUMN IF NOT EXISTS sort_order INTEGER NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX IF NOT EXISTS idx_services_org_slug_unique
    ON services (organization_id, slug)
    WHERE slug IS NOT NULL AND deleted_at IS NULL;

-- 2. Extend tabel appointments (mendukung source = 'online_booking')
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS booking_code VARCHAR(32);
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS promo_code VARCHAR(40);
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS quiz_submission_id UUID;

CREATE UNIQUE INDEX IF NOT EXISTS idx_appointments_booking_code_unique
    ON appointments (booking_code)
    WHERE booking_code IS NOT NULL AND deleted_at IS NULL;

-- 3. Tabel promotions terstruktur
CREATE TABLE IF NOT EXISTS promotions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            VARCHAR(160) NOT NULL,
    subtitle         VARCHAR(255),
    description      TEXT,
    banner_image_url TEXT,
    terms_conditions TEXT,
    promo_code       VARCHAR(40) NOT NULL,
    discount_type    VARCHAR(20) NOT NULL DEFAULT 'percentage',
    discount_value   DECIMAL(15,2) NOT NULL DEFAULT 0,
    starts_at        TIMESTAMP NOT NULL,
    ends_at          TIMESTAMP NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id  UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by       UUID REFERENCES users(id),
    updated_by       UUID REFERENCES users(id),
    deleted_at       TIMESTAMP,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_promotions_org_code_unique
    ON promotions(organization_id, UPPER(promo_code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_promotions_window
    ON promotions(organization_id, is_active, starts_at, ends_at)
    WHERE deleted_at IS NULL;

-- 4. Tabel Skin Quiz (questions, options, rules, submissions)
CREATE TABLE IF NOT EXISTS quiz_questions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    step_order      INTEGER NOT NULL,
    question_text   VARCHAR(255) NOT NULL,
    subtitle        VARCHAR(255),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by      UUID REFERENCES users(id),
    updated_by      UUID REFERENCES users(id),
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_questions_org_order
    ON quiz_questions(organization_id, is_active, step_order)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_options (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
    label       VARCHAR(120) NOT NULL,
    description VARCHAR(255),
    icon_name   VARCHAR(50),
    tag_key     VARCHAR(60) NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_options_question_sort
    ON quiz_options(question_id, sort_order);

CREATE TABLE IF NOT EXISTS quiz_recommendation_rules (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                   VARCHAR(120) NOT NULL,
    priority               INTEGER NOT NULL DEFAULT 100,
    required_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    recommended_service_id UUID NOT NULL REFERENCES services(id) ON DELETE RESTRICT,
    custom_headline        VARCHAR(200) NOT NULL,
    custom_reason          TEXT NOT NULL,
    promo_code             VARCHAR(40),
    is_fallback            BOOLEAN NOT NULL DEFAULT FALSE,
    is_active              BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id        UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by             UUID REFERENCES users(id),
    updated_by             UUID REFERENCES users(id),
    deleted_at             TIMESTAMP,
    created_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_rules_org_active
    ON quiz_recommendation_rules(organization_id, is_active, priority)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_submissions (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_token          VARCHAR(120),
    selected_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    matched_rule_id        UUID REFERENCES quiz_recommendation_rules(id) ON DELETE SET NULL,
    recommended_service_id UUID REFERENCES services(id) ON DELETE SET NULL,
    organization_id        UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_submissions_org_created
    ON quiz_submissions(organization_id, created_at DESC);

COMMIT;
