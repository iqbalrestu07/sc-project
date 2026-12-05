# Task Fase 2: Backend API, Cache & Public Booking

**Target Direktori:** `sc-pos-be/internal/`  
**Referensi:** [TSD-1.md §4 & §5](../TSD-1.md#4-kontrak-api-sc-pos-be)

---

## Checklist Task

- [ ] **2.1 Shared Public Org Resolver & In-Memory Cache**
  - Ekstrak helper resolusi `organization_id` dari `?org=<slug>` atau `DEFAULT_PUBLIC_ORG_SLUG` (mengacu pola `settings.PublicClinicInfo`) agar bisa dipakai bersama oleh `cms`, `promotion`, `skin_quiz`, dan `appointment` publik.
  - Buat `sc-pos-be/internal/cache/` berisi interface `Cache` + implementasi in-memory TTL cache (`sync.RWMutex`) + method `InvalidateOrg(orgID)` (siap diganti ke Redis di masa depan).

- [ ] **2.2 Rate Limiter Middleware untuk Endpoint Publik**
  - Buat IP-based rate limiter ringan (`sc-pos-be/internal/middleware/ratelimit.go`) untuk melindungi `POST /api/public/skin-quiz/evaluate` dan `POST /api/public/appointments`.
  - **Catatan JWT:** Pastikan endpoint publik tetap di `api` group (tanpa `AuthMiddleware`), sedangkan endpoint admin tetap di `protectedAPI` group (validasi JWT + `OrgMiddleware` + `RequirePermission`).

- [ ] **2.3 Update Module `service`** (`sc-pos-be/internal/modules/service/`)
  - Update repository & service agar mendukung field baru (`slug`, `subtitle`, `landing_category`, `icon_key`, `is_featured`, `show_on_landing`, `sort_order`).
  - Tambah method `ListPublicLanding(orgID)` yang mengembalikan layanan aktif dengan `show_on_landing = true` **tanpa field `base_price`**.
  - Panggil cache invalidation setiap kali layanan di-create/update/delete.

- [ ] **2.4 Module Baru `promotion`** (`sc-pos-be/internal/modules/promotion/`)
  - Buat `handler.go`, `service.go`, `repository.go`, `routes.go` dengan constructor `NewModule()`.
  - Admin routes (`protectedAPI`, permission `cms:write`):
    - `GET /api/promotions`
    - `POST /api/promotions`
    - `PUT /api/promotions/:id`
    - `DELETE /api/promotions/:id`
  - Service helpers untuk public: `ListActive(orgID)` dan `ValidatePromoCode(orgID, code)`.
  - Daftarkan di `sc-pos-be/internal/routes/routes.go`.
  - *(Opsional)* Sediakan fallback/migrasi satu kali bila ada promo lama di `cms_pages` (`page_id = 'promotions'`).

- [ ] **2.5 Module Baru `skin_quiz`** (`sc-pos-be/internal/modules/skin_quiz/`)
  - Buat `handler.go`, `service.go`, `repository.go`, `routes.go` (`NewModule()`).
  - Public routes (`api` group):
    - `GET /api/public/skin-quiz/config` (cached per `orgID`)
    - `POST /api/public/skin-quiz/evaluate` (rate limited): hitung match count `selected_tags` vs `required_tags`, tie-breaker `priority`, fallback `is_fallback = true`, simpan `quiz_submissions`, return `submission_id` + rekomendasi (**tanpa harga**).
  - Admin routes (`protectedAPI`, permission `cms:write`):
    - `GET/POST/PUT/DELETE /api/skin-quiz/questions`
    - `POST/PUT/DELETE /api/skin-quiz/options`
    - `GET/POST/PUT/DELETE /api/skin-quiz/rules`
    - `GET /api/skin-quiz/analytics`
  - Daftarkan di `sc-pos-be/internal/routes/routes.go`.

- [ ] **2.6 Public Landing Overview & Online Booking (`appointment` module)**
  - Implementasi `GET /api/public/landing-overview`: gabungkan `services` publik (**tanpa harga**), `promotions` aktif, dan daftar slot jam operasional klinik (cached per `orgID`).
  - Implementasi `GET /api/public/appointments/available-slots`: ganti stub `AvailableSlots` di `appointment/handler.go` dengan perhitungan real slot tersedia per `preferred_date` (Asia/Jakarta TZ) melawan jadwal aktif `appointments`.
  - Implementasi `POST /api/public/appointments` (rate limited):
    - Validasi `service_id` aktif milik `org_id`.
    - Validasi `promo_code` (jika diisi).
    - Validasi slot jam belum penuh/bentrok (return `409 Conflict` jika bentrok).
    - Auto-match `patient` by normalized phone di `org_id`, atau buat `patient` baru.
    - Generate `booking_code` unik (`SBC-XXXXXX`).
    - Insert ke tabel `appointments` dengan `source = 'online_booking'`, `status = 'scheduled'`, `quiz_submission_id`, `promo_code`.
    - Return payload tiket konfirmasi ke frontend.
