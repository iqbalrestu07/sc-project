# Implementation Plan: Redesign Landing Page, Skin Quiz & Online Booking

> **Referensi Teknis:** [TSD-1.md](./TSD-1.md)  
> **Prototipe Visual:** [shasi_beauty_care_redesign_landing_page.html](./prototype/shasi_beauty_care_redesign_landing_page.html)  
> **Terakhir Diperbarui:** 2026-12-05

---

## 1. Tujuan & Ruang Lingkup

Mengimplementasikan redesign landing page Shasi Beauty Care beserta fitur interaktif baru (3D Shasi Emblem, Before/After Slider, Skin Quiz Engine, Promo Countdown & Voucher, serta Online Booking) dengan tetap menjaga:
1. **Arsitektur Multi-Tenant & Domain Split** (`shasi-beauty.com` / `/:orgSlug` vs `dashboard.shasi-beauty.com`).
2. **Tanpa Harga di Landing Page** — kartu layanan dan hasil rekomendasi Skin Quiz hanya menampilkan nama, kategori/subtitle, deskripsi, dan durasi (harga tetap tersimpan di DB untuk POS/internal).
3. **Booking Terintegrasi ke `appointments` + `patients`** — bukan tabel terpisah, sehingga reservasi langsung muncul di Kalender `/appointments` dan siap di-checkout ke POS.
4. **Fitur Chat via WhatsApp Tetap Tersedia** — tidak dihapus; tetap hadir di Hero/CTA, Kontak, Footer, serta opsi kirim konfirmasi ke WhatsApp setelah submit booking.
5. **JWT Khusus Admin/Protected Routes** — `sc-pos-be` sudah memisahkan `api` (public) dan `protectedAPI` (JWT + `OrgMiddleware` + RBAC); endpoint publik baru dilindungi validasi & IP rate limiting.

---

## 2. Roadmap Fase & Task Files

| Fase | Fokus Utama | Dokumen Task | Estimasi Urutan |
| :--- | :--- | :--- | :--- |
| **Fase 1** | Database Schema & Migrations (`services`, `appointments`, `promotions`, `quiz_*`) | [01-database-migrations.md](./tasks/01-database-migrations.md) | 1 |
| **Fase 2** | Backend API, Cache In-Memory, Rate Limiter, Public & Admin Endpoints | [02-backend-api.md](./tasks/02-backend-api.md) | 2 |
| **Fase 3** | Frontend Design System, 3D Shasi Emblem, Before/After Slider & Redesign Section | [03-frontend-redesign.md](./tasks/03-frontend-redesign.md) | 3 |
| **Fase 4** | Skin Quiz Engine & Online Booking Modal + Integrasi WhatsApp | [04-frontend-quiz-booking.md](./tasks/04-frontend-quiz-booking.md) | 4 |
| **Fase 5** | Admin CMS & Operasional Dashboard (`Services`, `CmsManagement`, `Appointments`) | [05-admin-cms-dashboard.md](./tasks/05-admin-cms-dashboard.md) | 5 |
| **Fase 6** | QA End-to-End, Build Check & Update Dokumentasi Wajib (`AGENTS.md` + `docs/`) | [06-qa-and-docs.md](./tasks/06-qa-and-docs.md) | 6 |

---

## 3. Catatan Penting Saat Membaca Prototipe HTML

Prototipe [shasi_beauty_care_redesign_landing_page.html](./prototype/shasi_beauty_care_redesign_landing_page.html) dipakai sebagai **referensi visual dan interaksi**, namun beberapa detail di prototipe sengaja **diubah** saat implementasi React:
- Prototipe masih menampilkan teks harga (`Mulai Rp 350.000`, dll.) pada kartu layanan, hasil quiz, dan dropdown booking → **diimplementasi asli TIDAK ditampilkan** sesuai arahan pemilik proyek.
- Prototipe memakai Vanilla JS DOM & Three.js CDN global → **diimplementasi asli** memakai React 18, `@react-three/fiber` (`ShasiLogo3D.tsx`), dan hooks TanStack Query.
- Prototipe memakai Before/After SVG statis & dummy payload → **diimplementasi asli** mengambil foto CMS `gallery` dan menyimpan booking nyata ke API `sc-pos-be`.
- Prototipe hanya punya tombol `"Buat Janji"` di hero/header → **diimplementasi asli** tetap mempertahankan tombol **Chat via WhatsApp** di CTA/Kontak/Footer serta konfirmasi WhatsApp pasca-booking.
