# Task Fase 4: Skin Quiz Engine & Online Booking Modal

**Target Direktori:** `shasi/src/`  
**Referensi:** [TSD-1.md §2 & §4](../TSD-1.md#2-arsitektur-frontend-shasi)

---

## Checklist Task

- [ ] **4.1 API Endpoints & Types**
  - Tambah konstanta endpoint baru di `shasi/src/integrations/api/endpoints.ts` (`PUBLIC.LANDING_OVERVIEW`, `PUBLIC.SKIN_QUIZ_CONFIG`, `PUBLIC.SKIN_QUIZ_EVALUATE`, `PUBLIC.AVAILABLE_SLOTS`, `PUBLIC.BOOKINGS`).
  - Buat `shasi/src/types/landing.ts` untuk seluruh payload & response types.
  - Buat `shasi/src/hooks/usePublicLanding.ts` berisi hooks TanStack Query (`usePublicLandingOverview`, `useSkinQuizConfig`, `useEvaluateSkinQuiz`, `useAvailableSlots`, `useCreatePublicBooking`) yang otomatis mengirim `?org=<orgSlug>` bila berada di route `/:orgSlug`.

- [ ] **4.2 `SkinQuizSection.tsx` (`#analisis-kulit`)**
  - Bangun komponen state machine dinamis berdasarkan response `useSkinQuizConfig()` (tidak hardcode 2 langkah; mengikuti `step_order` dari DB).
  - Simpan `session_token` (UUID client-side per sesi) dan kumpulkan `tag_key` dari setiap jawaban.
  - Pada langkah terakhir, panggil `useEvaluateSkinQuiz()` dan tampilkan:
    - `custom_headline` & `custom_reason`
    - Nama layanan rekomendasi & durasi (**tanpa harga**)
    - Kode promo (bila rule menyertakan `promo_code`)
    - Tombol `"Reservasi Paket Ini →"` (buka `BookingModal` dengan `service_id`, `quiz_submission_id`, `promo_code`, dan catatan pre-filled)
    - Tombol `"Konsultasi via WhatsApp"` (opsional tetap pertahankan akses WA dengan pesan hasil quiz).

- [ ] **4.3 `BookingModal.tsx` & State Management**
  - Buat `BookingModal.tsx` + state opener di `LandingPage.tsx` (atau `BookingModalContext`) agar bisa dipicu dari Header, Hero, Services, Quiz, Promo, dan CTA section.
  - Field form:
    - Pilih Layanan (`service_id` — **tanpa tampilan harga** di opsi dropdown)
    - Tanggal Kunjungan (`preferred_date`)
    - Sesi Waktu (`preferred_time` — fetch live via `useAvailableSlots()`, tandai slot yang sudah penuh)
    - Nama Lengkap (`patient_name`)
    - Nomor WhatsApp (`patient_phone`, validasi format)
    - Kode Promo (`promo_code`, opsional, auto uppercase)
    - Catatan / Hasil Quiz (`notes`)
  - Saat submit ke `POST /api/public/appointments`:
    - Handle loading, validation error, dan `409 Conflict` (slot sudah terisi → refresh slot).
    - Pada sukses, tampilkan layar konfirmasi dengan `booking_code` dari server, ringkasan layanan + jadwal + voucher, dan tombol **"Kirim Konfirmasi ke WhatsApp"** (`wa.me/...` pre-filled dengan `booking_code`).
