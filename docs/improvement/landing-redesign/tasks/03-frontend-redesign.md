# Task Fase 3: Frontend Design System & Redesign Landing Page

**Target Direktori:** `shasi/`  
**Referensi Visual:** [shasi_beauty_care_redesign_landing_page.html](../prototype/shasi_beauty_care_redesign_landing_page.html)

---

## Checklist Task

- [ ] **3.1 Tipografi & Design Token**
  - Tambah Google Fonts `Cormorant Garamond` dan `Plus Jakarta Sans` di `shasi/index.html`.
  - Extend `fontFamily.serif` (`Cormorant Garamond`) & token warna landing (`burgundy`, `cream`, `gold`) di `shasi/tailwind.config.ts` tanpa mengubah token warna halaman admin/POS.

- [ ] **3.2 Global UX Components**
  - Buat `shasi/src/components/landing/ScrollProgressBar.tsx` dan pasang di `LandingPage.tsx`.
  - Buat `shasi/src/components/landing/MagneticCursorOverlay.tsx` menggunakan `useMagneticCursor.ts` (aktif hanya pada `@media (hover: hover) and (pointer: fine)` dan non-reduced-motion).

- [ ] **3.3 `LandingHeader.tsx` & `LandingFooter.tsx`**
  - Redesign header sticky glassmorphic dengan menu `#tentang`, `#layanan`, `#analisis-kulit` (badge `"Interaktif"`), `#promo`, `#testimoni`, `#kontak`.
  - Tambah tombol `"Portal Staff"` mengarah ke `/admin/login` (atau `getDashboardUrl()` bila di domain public).
  - Tombol `"Buat Janji"` membuka `BookingModal`; pastikan akses **Chat via WhatsApp** tetap tersedia (di mobile menu / secondary CTA / footer / kontak).
  - Update `LandingFooter.tsx` mengikuti layout 3-kolom dengan data `usePublicClinicInfo()` & `useCmsContact()`.

- [ ] **3.4 `ShasiLogo3D.tsx` & `HeroSection.tsx`**
  - Buat `shasi/src/components/landing/ShasiLogo3D.tsx` memakai `@react-three/fiber` + `three`:
    - Procedural interlocking double `"S"` ribbons (`CatmullRomCurve3` + beveled ribbon geometry).
    - Daun Ginkgo biloba (`ExtrudeGeometry` dengan curvature organik) + tangkai + 7 urat daun emas.
    - Orbital halo `TorusGeometry` + 150 `Points` particles.
    - Kontrol: drag-to-rotate, mouse parallax damping, scroll interpolation, serta 3 material preset (`brand`, `royal`, `crystal`).
  - Integrasikan secara `React.lazy` ke `Hero3DScene.tsx` (tetap patuhi `useDeviceCapability` dan `VITE_LANDING_MODE`: `2d` / `hero3d` / `full3d`).
  - Redesign `HeroSection.tsx`: 2-kolom layout, badge, headline serif, CTA `"Buat Janji Sekarang"`, CTA `"Cek Kebutuhan Kulit (30 Detik)"`, CTA/link **Chat via WhatsApp** (tetap dipertahankan), **Trust Metrics Bar** (dari CMS Hero dengan fallback), dan switcher 3 preset 3D.

- [ ] **3.5 `BeforeAfterSlider.tsx`, `AboutSection.tsx` & `GallerySection.tsx`**
  - Buat komponen reusable `shasi/src/components/landing/BeforeAfterSlider.tsx` (support mouse drag + touch swipe, `clip-path: inset(...)`).
  - Redesign `AboutSection.tsx`: story + 4 kartu pilar (`01`–`04`) + Visi/Misi ringkas di kiri, dan featured `BeforeAfterSlider` (menggunakan data pertama `useCmsGallery()`, dengan fallback visual) di kanan.
  - Upgrade `GallerySection.tsx` agar tiap kartu Before/After CMS menggunakan `BeforeAfterSlider` interaktif.

- [ ] **3.6 `ServicesSection.tsx` (Tanpa Harga)**
  - Ambil data layanan dari `usePublicLandingOverview()` (fallback ke `useCmsServicesOverview()`).
  - Tambah Category Filter Tabs (`Semua`, `Perawatan Wajah`, `Laser & Anti-Aging`, `Body Contouring`).
  - Tampilkan subtitle, judul, deskripsi, durasi (`⏱ X Menit`), efek `TiltCard`, dan tombol `"Pilih Layanan →"` ke `BookingModal`.
  - **Pastikan harga TIDAK ditampilkan** di kartu layanan.

- [ ] **3.7 `PromotionsSection.tsx`, `TestimonialsSection.tsx` & `CtaSection.tsx`**
  - Redesign `PromotionsSection.tsx`: featured promo + list promo aktif dari backend, badge diskon, **live countdown timer** per detik, tombol salin `promo_code` (`navigator.clipboard.writeText` + fallback + Sonner toast), dan `"Klaim & Buat Janji"` yang pre-fill kode promo di `BookingModal`.
  - Update `TestimonialsSection.tsx`: tambah Google Review Summary Badge + label kategori/lokasi.
  - Pastikan `CtaSection.tsx` tetap memiliki dua tombol utama: **Buat Janji** (buka `BookingModal`) dan **Chat via WhatsApp** (link `whatsappUrl`).
