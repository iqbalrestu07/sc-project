# Technical Specification Document (TSD-1)
**Proyek:** Shasi Beauty Care Platform — Redesign Landing Page Interaktif, Skin Quiz & Online Booking  
**Domain Target:** `shasi-beauty.com` (Public) & `dashboard.shasi-beauty.com` (Admin/Staff Portal)  
**Arsitektur Stack:** React 18 + Vite + TypeScript + Tailwind CSS + Three.js (`@react-three/fiber` / `@react-three/drei`) + Golang (Gin) + PostgreSQL + In-Memory TTL Cache (Redis-ready interface)

> **Status Revisi:** Disesuaikan dengan arsitektur monorepo `sc-project` (`sc-pos-be` + `shasi`), multi-tenant (`organization_id`), tanpa tampilan harga di landing page, integrasi booking ke `appointments`, tetap mempertahankan fitur **Chat via WhatsApp**, serta validasi JWT khusus endpoint admin/protected.

---

## 1. Gambaran Arsitektur Sistem

Sistem terdiri dari tiga komponen terintegrasi dalam monorepo `sc-project`:

1. **Public Landing Page (`shasi/` — `shasi-beauty.com` & `/:orgSlug`):**
   * **Hero 3D Canvas (`ShasiLogo3D`):** Three.js / `@react-three/fiber` procedural emblem monogram `"S"` ganda bertautan + daun Ginkgo biloba + urat daun, dengan *pointer drag-to-rotate*, *hover parallax*, *scroll progress*, dan 3 *material preset* (`brand`, `royal`, `crystal`). Tetap mendukung mode `VITE_LANDING_MODE` (`2d` / `hero3d` / `full3d`) dan auto-fallback via `useDeviceCapability`.
   * **Interactive Before/After Slider:** Komponen *draggable comparison slider* menggunakan foto asli dari CMS `gallery` (beserta fallback visual bila belum ada data).
   * **Katalog Layanan Tanpa Harga:** Menampilkan daftar layanan aktif berdasarkan kategori, deskripsi singkat, dan estimasi durasi — **harga tidak ditampilkan** di Landing Page (maupun di hasil Skin Quiz).
   * **Dynamic Skin Quiz Engine (`#analisis-kulit`):** Mengambil pertanyaan & opsi dari backend, mengirim tag pilihan untuk dievaluasi oleh rule engine, menampilkan rekomendasi treatment (tanpa harga), lalu meneruskan `quiz_submission_id` & `service_id` ke Booking Modal.
   * **Promo Bulanan & Voucher:** Menampilkan promo aktif (`NOW() BETWEEN starts_at AND ends_at`), badge diskon, *live countdown*, tombol salin kode voucher, dan tombol `"Klaim & Buat Janji"`.
   * **Interactive Booking Modal + Chat via WhatsApp:** Form reservasi online yang mengirim booking langsung ke modul `appointment` backend **sekaligus mempertahankan fitur Chat via WhatsApp** (CTA Hero, CTA Section, Section Kontak, Footer, dan tombol `"Kirim Konfirmasi ke WhatsApp"` pada tiket reservasi).

2. **CMS & Clinic Operations Dashboard (`shasi/` — `dashboard.shasi-beauty.com` / `/admin/login`):**
   * Manajemen Layanan (`Services.tsx`): Mengelola master layanan klinik termasuk flag tampil di landing (`show_on_landing`, `landing_category`, `subtitle`, `sort_order`).
   * Manajemen Promo (`CmsManagement.tsx`): CRUD promo terstruktur (`promo_code`, tipe & nilai diskon, masa berlaku).
   * *Skin Quiz Builder* (`CmsManagement.tsx`): Manajemen pertanyaan, opsi & `tag_key`, aturan rekomendasi, serta analitik konversi quiz → appointment.
   * Manajemen Kalender & Antrian (`Appointments.tsx` & `Queue.tsx`): Menerima reservasi online dengan `source = 'online_booking'` dan menautkannya ke data pasien & POS.

3. **Backend API & Data Layer (`sc-pos-be/` — Go + Gin + PostgreSQL):**
   * **Public API Group (`/api/public/*` & `/api/cms/*`):** Tanpa JWT (memanfaatkan resolusi `?org=<slug>` atau `DEFAULT_PUBLIC_ORG_SLUG`), menggunakan *In-Memory TTL Cache* untuk `landing-overview` dan `skin-quiz/config`, serta *IP Rate Limiter* pada endpoint `POST` publik.
   * **Protected Admin API Group (`/api/*`):** Sudah diamankan oleh `AuthMiddleware()` (validasi JWT + verifikasi user di DB), `OrgMiddleware()` (`X-Organization-ID` + keanggotaan aktif), dan `RequirePermission(...)` RBAC.

---

## 2. Arsitektur Frontend (`shasi/`)

### 2.1 Struktur Modul Utama
* `src/pages/LandingPage.tsx`: Halaman utama publik (`/` dan `/:orgSlug`), membungkus `ScrollProgressBar`, `MagneticCursorOverlay`, `LandingHeader`, section landing, `LandingFooter`, dan `BookingModal`.
* `src/components/landing/ShasiLogo3D.tsx`: Komponen 3D R3F *lazy-loaded* untuk monogram `"S"` ganda + daun Ginkgo biloba, *material preset* (`brand`, `royal`, `crystal`), *drag-to-rotate*, *mouse damping*, dan *scroll interpolation*.
* `src/components/landing/BeforeAfterSlider.tsx`: Komponen *draggable comparison slider* (mouse & touch) untuk `AboutSection` dan `GallerySection`.
* `src/components/landing/ServicesSection.tsx`: Katalog layanan dengan *category tabs* dan `TiltCard` (**tanpa menampilkan harga**).
* `src/components/landing/SkinQuizSection.tsx`: *State machine* kuis dinamis dari `GET /api/public/skin-quiz/config`, evaluasi ke `POST /api/public/skin-quiz/evaluate`, lalu memicu `BookingModal` (atau opsi konsultasi WhatsApp).
* `src/components/landing/BookingModal.tsx`: Form reservasi (layanan, tanggal, slot jam dinamis dari backend, nama, nomor WhatsApp, kode promo, catatan, `quiz_submission_id`), menampilkan tiket `booking_code` + tombol **Kirim Konfirmasi ke WhatsApp**.
* `src/pages/CmsManagement.tsx`, `src/pages/Services.tsx`, `src/pages/Appointments.tsx`: Pembaruan dashboard operasional & CMS.

### 2.2 Aturan UI & Performa
* Canvas 3D dimuat secara `React.lazy` agar *First Contentful Paint (FCP)* tetap cepat dan bundle admin/POS tidak terbebani Three.js.
* Menghormati `useDeviceCapability` (`supports3D`) dan `prefers-reduced-motion`; *custom cursor* dan *3D tilt spotlight* hanya aktif pada `@media (hover: hover) and (pointer: fine)`.
* **Chat via WhatsApp** tetap tersedia di `LandingHeader`/mobile menu (opsional), `HeroSection`/`CtaSection` (secondary CTA), `ContactSection`, `LandingFooter`, dan layar konfirmasi `BookingModal`.
* **Harga Layanan (`base_price`)** tidak boleh dirender di UI publik Landing Page maupun output kartu rekomendasi Skin Quiz.

---

## 3. Skema Database (PostgreSQL — Multi-Tenant)

Semua perubahan dilakukan secara idempotent di `sc-pos-be/internal/database/migrations.go` menggunakan UUID PK (`utils.NewUUID()`), `organization_id`, dan soft delete (`deleted_at`) sesuai konvensi proyek.

### 3.1 Ekstensi Tabel Existing

```sql
-- 1. Extend tabel `services` (menggunakan master services yang sudah ada untuk POS & Appointment)
ALTER TABLE services ADD COLUMN IF NOT EXISTS slug VARCHAR(120);
ALTER TABLE services ADD COLUMN IF NOT EXISTS subtitle VARCHAR(255);
ALTER TABLE services ADD COLUMN IF NOT EXISTS landing_category VARCHAR(60); -- 'wajah_kulit' | 'laser_anti_aging' | 'pembentukan_tubuh'
ALTER TABLE services ADD COLUMN IF NOT EXISTS icon_key VARCHAR(120);
ALTER TABLE services ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE services ADD COLUMN IF NOT EXISTS show_on_landing BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE services ADD COLUMN IF NOT EXISTS sort_order INTEGER NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX IF NOT EXISTS idx_services_org_slug_unique
  ON services(organization_id, slug)
  WHERE slug IS NOT NULL AND deleted_at IS NULL;

-- 2. Extend tabel `appointments` (menampung reservasi dari Landing Page secara langsung)
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS booking_code VARCHAR(32);
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS promo_code VARCHAR(40);
ALTER TABLE appointments ADD COLUMN IF NOT EXISTS quiz_submission_id UUID;

CREATE UNIQUE INDEX IF NOT EXISTS idx_appointments_booking_code_unique
  ON appointments(booking_code)
  WHERE booking_code IS NOT NULL AND deleted_at IS NULL;
-- Catatan: `appointments.source` mendukung 'appointment' | 'walk_in' | 'online_booking'
```

### 3.2 Tabel Baru

```sql
-- 3. Promo Bulanan Terstruktur (untuk validasi kode promo & countdown)
CREATE TABLE IF NOT EXISTS promotions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            VARCHAR(160) NOT NULL,
    subtitle         VARCHAR(255),
    description      TEXT,
    banner_image_url TEXT,
    terms_conditions TEXT,
    promo_code       VARCHAR(40) NOT NULL,
    discount_type    VARCHAR(20) NOT NULL DEFAULT 'percentage', -- 'percentage' | 'fixed_amount'
    discount_value   DECIMAL(15,2) NOT NULL DEFAULT 0,
    starts_at        TIMESTAMP NOT NULL,
    ends_at          TIMESTAMP NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id  UUID NOT NULL REFERENCES organizations(id),
    created_by       UUID,
    updated_by       UUID,
    deleted_at       TIMESTAMP,
    created_at       TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_promotions_org_code_unique
  ON promotions(organization_id, promo_code)
  WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_promotions_window
  ON promotions(organization_id, is_active, starts_at, ends_at)
  WHERE deleted_at IS NULL;

-- 4. Pertanyaan Skin Quiz
CREATE TABLE IF NOT EXISTS quiz_questions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    step_order      INTEGER NOT NULL,
    question_text   VARCHAR(255) NOT NULL,
    subtitle        VARCHAR(255),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_by      UUID,
    updated_by      UUID,
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quiz_questions_org_order
  ON quiz_questions(organization_id, is_active, step_order)
  WHERE deleted_at IS NULL;

-- 5. Opsi Jawaban & Tag Kondisi
CREATE TABLE IF NOT EXISTS quiz_options (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
    label       VARCHAR(120) NOT NULL,
    description VARCHAR(255),
    icon_name   VARCHAR(50),
    tag_key     VARCHAR(60) NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

-- 6. Aturan Rekomendasi Layanan (CMS Rule Engine)
CREATE TABLE IF NOT EXISTS quiz_recommendation_rules (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                   VARCHAR(120) NOT NULL,
    priority               INTEGER NOT NULL DEFAULT 100, -- lebih kecil = prioritas lebih tinggi
    required_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    recommended_service_id UUID NOT NULL REFERENCES services(id) ON DELETE RESTRICT,
    custom_headline        VARCHAR(200) NOT NULL,
    custom_reason          TEXT NOT NULL,
    promo_code             VARCHAR(40),
    is_fallback            BOOLEAN NOT NULL DEFAULT FALSE,
    is_active              BOOLEAN NOT NULL DEFAULT TRUE,
    organization_id        UUID NOT NULL REFERENCES organizations(id),
    created_by             UUID,
    updated_by             UUID,
    deleted_at             TIMESTAMP,
    created_at             TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quiz_rules_org_active
  ON quiz_recommendation_rules(organization_id, is_active, priority)
  WHERE deleted_at IS NULL;

-- 7. Riwayat Submit Skin Quiz
CREATE TABLE IF NOT EXISTS quiz_submissions (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_token          VARCHAR(120),
    selected_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
    matched_rule_id        UUID REFERENCES quiz_recommendation_rules(id) ON DELETE SET NULL,
    recommended_service_id UUID REFERENCES services(id) ON DELETE SET NULL,
    organization_id        UUID NOT NULL REFERENCES organizations(id),
    created_at             TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quiz_submissions_org_created
  ON quiz_submissions(organization_id, created_at DESC);
```

---

## 4. Kontrak API (`sc-pos-be/`)

### 4.1 Endpoint Publik (Tanpa JWT — `?org=<slug>` atau fallback `DEFAULT_PUBLIC_ORG_SLUG`)

* `GET /api/public/landing-overview`  
  Mengembalikan daftar `services` publik aktif (`show_on_landing = true`, **tanpa field harga**), daftar `promotions` aktif (`NOW() BETWEEN starts_at AND ends_at`), serta konfigurasi jam operasional / slot klinik.
* `GET /api/public/skin-quiz/config`  
  Mengembalikan seluruh `quiz_questions` aktif beserta `quiz_options` terurut berdasarkan `step_order` dan `sort_order`.
* `POST /api/public/skin-quiz/evaluate` *(Rate Limited)*  
  * **Request:** `{"session_token": "...", "selected_tags": ["CONCERN_PIGMENT", "SKIN_SENSITIVE"]}`
  * **Logic:** Menghitung jumlah irisan `selected_tags` terhadap `required_tags` pada aturan aktif milik `organization_id`, mengurutkan berdasarkan *match count* tertinggi lalu `priority` terkecil; jika tidak ada yang cocok, memakai aturan `is_fallback = true`. Menyimpan baris ke `quiz_submissions` dan mengembalikan `submission_id` serta detail layanan rekomendasi (**tanpa field harga**).
* `GET /api/public/appointments/available-slots?date=YYYY-MM-DD&service_id=...`  
  Menghitung slot jam yang masih tersedia pada tanggal tersebut (timezone `Asia/Jakarta`) berdasarkan jadwal `appointments` aktif.
* `POST /api/public/appointments` *(Rate Limited)*  
  * **Request:** `{"service_id": "...", "quiz_submission_id": "...", "promo_code": "...", "patient_name": "...", "patient_phone": "...", "preferred_date": "2026-12-10", "preferred_time": "14:00", "notes": "..."}`
  * **Logic:** Validasi `service_id` aktif milik org, verifikasi `promo_code` (jika diisi) pada tabel `promotions`, periksa ketersediaan slot `preferred_date` + `preferred_time`, cari/buat `patient` berdasarkan nomor HP di `organization_id`, generate `booking_code` unik (`SBC-XXXXXX`), dan simpan langsung ke tabel `appointments` dengan `source = 'online_booking'` dan `status = 'scheduled'`.

### 4.2 Endpoint Admin / Protected (JWT + `OrgMiddleware` + `RequirePermission`)

Seluruh validasi JWT & RBAC tetap khusus di `protectedAPI` group:
* `GET / POST / PUT / DELETE /api/promotions` (`cms:write` untuk mutasi)
* `GET / POST / PUT / DELETE /api/skin-quiz/questions` (`cms:write`)
* `POST / PUT / DELETE /api/skin-quiz/options` (`cms:write`)
* `GET / POST / PUT / DELETE /api/skin-quiz/rules` (`cms:write`)
* `GET /api/skin-quiz/analytics` (`cms:write` / `reports:read`)
* Existing `/api/services` & `/api/appointments` diperkaya untuk menangani kolom baru (`show_on_landing`, `booking_code`, `promo_code`, `quiz_submission_id`).

---

## 5. Keamanan, Caching & Observabilitas

1. **JWT Scope:** Validasi token JWT (`AuthMiddleware`) + validasi keanggotaan organisasi (`OrgMiddleware`) + permission check (`RequirePermission`) hanya diterapkan pada endpoint admin/klinik (`protectedAPI`). Endpoint publik (`api` group) tidak memerlukan JWT.
2. **Caching:** In-Memory TTL Cache di Go untuk `GET /api/public/landing-overview` dan `GET /api/public/skin-quiz/config` dengan invalidasi otomatis per `organization_id` saat admin mengubah layanan, promo, atau konfigurasi quiz. Didesain di balik interface `Cache` agar mudah di-upgrade ke Redis bila diperlukan.
3. **Rate Limiting & Validasi:** Terapkan IP rate limiter pada `POST /api/public/skin-quiz/evaluate` dan `POST /api/public/appointments` + validasi format nomor HP & tanggal untuk mencegah spam booking.
4. **Payload Encryption (Opsional / Fase Terpisah):** Mengingat frontend berjalan sebagai SPA di browser dan komunikasi produksi sudah dienkripsi oleh HTTPS/TLS, middleware `X-Payload-Encrypted` (AES-256-GCM) bersifat opsional dan dapat ditambahkan pada fase terpisah jika ada kebutuhan kepatuhan khusus.
