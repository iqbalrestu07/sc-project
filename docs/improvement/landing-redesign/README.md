# Improvement Initiative: Landing Page Redesign, Skin Quiz & Online Booking

Folder ini berisi spesifikasi teknis, rencana implementasi, prototipe UI, dan daftar task terstruktur untuk pembaruan Landing Page Shasi Beauty Care.

## Struktur Folder

```text
docs/improvement/landing-redesign/
├── README.md                  # Index inisiatif ini
├── TSD-1.md                   # Technical Specification Document (sudah disesuaikan ke sc-project)
├── PLAN.md                    # Rencana implementasi & rekonsiliasi arsitektur
├── prototype/
│   └── shasi_beauty_care_redesign_landing_page.html   # Referensi UI/UX & 3D emblem
└── tasks/
    ├── 01-database-migrations.md
    ├── 02-backend-api.md
    ├── 03-frontend-redesign.md
    ├── 04-frontend-quiz-booking.md
    ├── 05-admin-cms-dashboard.md
    └── 06-qa-and-docs.md
```

## Prinsip Utama yang Disepakati

1. **Tanpa Harga di Landing Page:** Kartu layanan, hasil Skin Quiz, dan form booking di landing page tidak menampilkan harga (`base_price` tetap ada di DB untuk kebutuhan POS internal).
2. **Booking Masuk ke `appointments`:** Online booking membuat/mencocokkan pasien di `patients` dan menyimpan jadwal langsung ke `appointments` (`source = 'online_booking'`).
3. **Chat via WhatsApp Tetap Ada:** Fitur/CTA Chat via WhatsApp tidak dihilangkan (tetap tersedia di landing page maupun pada layar konfirmasi booking).
4. **JWT Khusus Admin:** Endpoint publik tidak memerlukan JWT; validasi JWT + RBAC tetap di `protectedAPI` untuk staff/admin.
