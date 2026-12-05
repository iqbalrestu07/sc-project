# Task Fase 1: Database Schema & Migrations

**Target File:** `sc-pos-be/internal/database/migrations.go` (serta model Go di `sc-pos-be/internal/models/`)  
**Referensi:** [TSD-1.md §3](../TSD-1.md#3-skema-database-postgresql--multi-tenant)

---

## Checklist Task

- [ ] **1.1 Extend tabel `services`**
  - Tambah kolom idempotent via `ALTER TABLE services ADD COLUMN IF NOT EXISTS`:
    - `slug VARCHAR(120)`
    - `subtitle VARCHAR(255)`
    - `landing_category VARCHAR(60)`
    - `icon_key VARCHAR(120)`
    - `is_featured BOOLEAN NOT NULL DEFAULT FALSE`
    - `show_on_landing BOOLEAN NOT NULL DEFAULT FALSE`
    - `sort_order INTEGER NOT NULL DEFAULT 0`
  - Tambah partial unique index `idx_services_org_slug_unique` pada `(organization_id, slug) WHERE slug IS NOT NULL AND deleted_at IS NULL`.
  - Update struct `models.Service` di `sc-pos-be/internal/models/service.go`.

- [ ] **1.2 Extend tabel `appointments`**
  - Tambah kolom idempotent via `ALTER TABLE appointments ADD COLUMN IF NOT EXISTS`:
    - `booking_code VARCHAR(32)`
    - `promo_code VARCHAR(40)`
    - `quiz_submission_id UUID`
  - Tambah partial unique index `idx_appointments_booking_code_unique` pada `(booking_code) WHERE booking_code IS NOT NULL AND deleted_at IS NULL`.
  - Update struct `models.Appointment` di `sc-pos-be/internal/models/appointment.go`.

- [ ] **1.3 Buat tabel `promotions`**
  - Buat `CREATE TABLE IF NOT EXISTS promotions` (kolom: `id`, `title`, `subtitle`, `description`, `banner_image_url`, `terms_conditions`, `promo_code`, `discount_type`, `discount_value`, `starts_at`, `ends_at`, `is_active`, `organization_id`, `created_by`, `updated_by`, `deleted_at`, `created_at`, `updated_at`).
  - Tambah index `idx_promotions_org_code_unique` dan `idx_promotions_window`.
  - Buat model `sc-pos-be/internal/models/promotion.go`.

- [ ] **1.4 Buat tabel Skin Quiz (`quiz_*`)**
  - Buat `quiz_questions` + index `idx_quiz_questions_org_order`.
  - Buat `quiz_options` (`ON DELETE CASCADE` ke `quiz_questions`).
  - Buat `quiz_recommendation_rules` (FK ke `services(id)`, `required_tags JSONB`, `priority`, `is_fallback`) + index `idx_quiz_rules_org_active`.
  - Buat `quiz_submissions` (FK ke `quiz_recommendation_rules` & `services`) + index `idx_quiz_submissions_org_created`.
  - Buat model `sc-pos-be/internal/models/skin_quiz.go`.

- [ ] **1.5 Verifikasi Startup Migrasi**
  - Jalankan `go run main.go` (atau test migrasi) dan pastikan semua statement idempotent (`IF NOT EXISTS`) sukses tanpa error pada database existing maupun kosong.
