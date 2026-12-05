# Task Fase 6: QA, Build Verification & Update Dokumentasi

**Referensi Aturan:** [AGENTS.md](../../../../AGENTS.md)

---

## Checklist Task

- [ ] **6.1 Backend Verification (`sc-pos-be/`)**
  - Tulis unit test untuk:
    - Skin quiz rule matching engine (prioritas, tie-breaker, fallback).
    - Validasi promo code (expired, inactive, org isolation).
    - Public booking slot conflict check (`409`) & auto-create patient.
  - Jalankan `go test ./...` dan `go build ./...` serta pastikan semua lulus.

- [ ] **6.2 Frontend Verification (`shasi/`)**
  - Jalankan `npm run lint` dan `npm run build`.
  - Uji manual di browser (desktop & mobile viewport):
    - Verifikasi tidak ada harga tampil di Landing Page & Skin Quiz.
    - Verifikasi tombol Chat via WhatsApp berfungsi di Hero/CTA/Kontak/Footer & tiket booking.
    - Verifikasi 3 mode 3D (`2d`, `hero3d`, `full3d`) + fallback `prefers-reduced-motion`.
    - Verifikasi multi-tenant (`/:orgSlug`) & pemisahan domain (`Portal Staff`).
    - Uji end-to-end: `Skin Quiz → Pre-filled Booking Modal → Simpan ke Appointments → Tampil di Dashboard /appointments`.

- [ ] **6.3 Update Dokumentasi Project (Wajib sesuai `AGENTS.md`)**
  - [ ] `AGENTS.md` (route table, schema table list, module list, frontend list)
  - [ ] `docs/API_REFERENCE.md` (endpoint publik & admin baru)
  - [ ] `docs/DATABASE_SCHEMA.md` (ekstensi `services` & `appointments`, tabel `promotions` & `quiz_*`, index baru)
  - [ ] `docs/BACKEND_STRUCTURE.md` (module `promotion`, `skin_quiz`, package `cache`, rate limiter)
  - [ ] `docs/FRONTEND_STRUCTURE.md` (komponen landing baru, hooks, update `CmsManagement`, `Services`, `Appointments`)
  - [ ] `docs/FEATURES_AND_PROCESSES.md` (business flow Online Booking & Skin Quiz → Appointment → POS)
  - [ ] `docs/3D_LANDING_PAGE.md` (dokumentasi `ShasiLogo3D` procedural & preset material)
