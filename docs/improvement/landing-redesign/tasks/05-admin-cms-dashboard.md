# Task Fase 5: Admin CMS & Operasional Dashboard

**Target Direktori:** `shasi/src/pages/`  
**Referensi:** [TSD-1.md §1 & §4.2](../TSD-1.md#42-endpoint-admin--protected-jwt--orgmiddleware--requirepermission)

---

## Checklist Task

- [ ] **5.1 Update `shasi/src/pages/Services.tsx`**
  - Tambah section/field konfigurasi Landing Page di dialog Create/Edit Service:
    - Switch `show_on_landing` & `is_featured`
    - Select `landing_category` (`wajah_kulit`, `laser_anti_aging`, `pembentukan_tubuh`)
    - Input `subtitle`, `slug`, `sort_order`
  - Pastikan harga tetap wajib/valid di admin untuk kebutuhan POS.

- [ ] **5.2 Update `shasi/src/pages/CmsManagement.tsx`**
  - **Tab Promotions:** Integrasikan ke API tabel `promotions` (`/api/promotions`) dengan field `title`, `subtitle`, `description`, `promo_code`, `discount_type`, `discount_value`, `starts_at`, `ends_at`, `terms_conditions`, `banner_image_url`, `is_active`.
  - **Tab Hero & Testimonials:** Tambah konfigurasi Trust Metrics (Hero) dan Google Review Summary Badge (Testimonials) pada payload CMS JSONB.
  - **Tab / Modul Skin Quiz Builder:**
    - CRUD Pertanyaan (`step_order`, `question_text`, `subtitle`, `is_active`)
    - CRUD Opsi (`label`, `description`, `icon_name`, `tag_key`, `sort_order`)
    - CRUD Aturan Rekomendasi (`name`, `priority`, `required_tags`, `recommended_service_id`, `custom_headline`, `custom_reason`, `promo_code`, `is_fallback`, `is_active`)
    - Tampilkan **Analitik Skin Quiz** (total submit, tag teratas, dan rasio konversi ke appointment).

- [ ] **5.3 Update `shasi/src/pages/Appointments.tsx`**
  - Tampilkan badge sumber `"Online Booking"` untuk `source === 'online_booking'`.
  - Tampilkan `booking_code`, `promo_code`, dan indikator/catatan `quiz_submission_id` pada detail/kartu appointment agar resepsionis & dokter dapat langsung menindaklanjuti.
