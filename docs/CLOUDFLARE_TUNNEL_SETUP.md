# Panduan Konfigurasi Domain & Cloudflare Tunnel

> _Last updated: 2026-12-06_

Dokumen ini menjelaskan arsitektur domain, konfigurasi **Cloudflare Pages** (Frontend), **Cloudflare Tunnel** (Backend API), DNS, dan alur deploy untuk **SC Project**.

---

## 1. Arsitektur Domain & Hosting (Aktif Saat Ini)

SC Project menggunakan **arsitektur hybrid**:
- **Frontend (React / Vite)** di-host gratis di **Cloudflare Pages** (`sc-project-fe`) agar aset statis disajikan langsung dari Edge CDN terdekat (Jakarta/Singapura).
- **Backend (Go + `whatsmeow`)** berjalan di **VM GCP (`e2-micro`)** dan diekspos aman lewat **Cloudflare Tunnel** (`tunnel-shasi`), tanpa container frontend di GCP.

| Domain                         | Tujuan                                  | Tempat Hosting / Target                            | Perilaku Routing                                                                                                                                           |
| ------------------------------ | --------------------------------------- | -------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`shasi-beauty.com`**         | Halaman publik / Marketing Landing Page | **Cloudflare Pages** (`sc-project-fe.pages.dev`)   | - Menampilkan landing page.<br>- Akses rute admin (`/admin/login`, `/dashboard`, dll) otomatis dialihkan ke `dashboard.shasi-beauty.com`.<br>- Tautan portal admin di header & footer sudah dihilangkan. |
| **`www.shasi-beauty.com`**     | Alias domain publik                     | **Cloudflare Pages** (`sc-project-fe.pages.dev`)   | - Terdaftar sebagai Custom Domain di Cloudflare Pages.                                                                                                     |
| **`dashboard.shasi-beauty.com`** | Portal internal staf / admin          | **Cloudflare Pages** (`sc-project-fe.pages.dev`)   | - Root (`/`) otomatis redirect ke `/admin/login` (jika belum login) atau `/dashboard` (jika sudah login).<br>- Menjalankan antrian, POS, rekam medis, CMS, dll. |
| **`api.shasi-beauty.com`**     | Backend REST API & WebSocket (`wss://`) | **Cloudflare Tunnel** (`tunnel-shasi` → `http://backend:8080`) | - Menangani `/health`, `/api/*`, dan `/api/omni/ws`.<br>- Tidak ada di Cloudflare Pages; seluruhnya lewat Tunnel ke container `sc_backend` di GCP. |

---

## 2. Status Konfigurasi Cloudflare Saat Ini

### A. Cloudflare Pages (Frontend)
- **Project Name:** `sc-project-fe`
- **Root Directory:** `shasi` | **Build Command:** `npm run build` | **Output:** `dist`
- **SPA Routing & Cache:** diatur melalui `shasi/public/_redirects` dan `shasi/public/_headers`
- **Environment Variables:**
  - `VITE_API_BASE_URL` = `https://api.shasi-beauty.com/api`
  - `VITE_GTM_ID` = `GTM-WM6XJ42S`
  - `VITE_LANDING_MODE` = `""` (default ke `2d`)
- **Custom Domains (`sc-project-fe` → tab *Custom domains*):**
  - `shasi-beauty.com` (Active)
  - `www.shasi-beauty.com` (Active)
  - `dashboard.shasi-beauty.com` (Active)

### B. Informasi Tunnel (Backend API)
- **Nama Tunnel:** `tunnel-shasi`
- **Tunnel ID:** `e5ea14bf-69d6-4fde-af48-221f4740a4b2`
- **Status Connector:** Healthy (terhubung dari container `sc_cloudflared` di VM GCP)
- **Ingress Rules (Tunnel Configuration):** hanya melayani backend API karena frontend sudah pindah ke Cloudflare Pages:
```json
[
  {
    "hostname": "api.shasi-beauty.com",
    "service": "http://backend:8080"
  },
  {
    "service": "http_status:404"
  }
]
```

### C. DNS Record (`shasi-beauty.com`)
- `shasi-beauty.com` → CNAME `sc-project-fe.pages.dev` (Proxied)
- `www.shasi-beauty.com` → CNAME `sc-project-fe.pages.dev` (Proxied)
- `dashboard.shasi-beauty.com` → CNAME `sc-project-fe.pages.dev` (Proxied)
- `api.shasi-beauty.com` → CNAME `e5ea14bf-69d6-4fde-af48-221f4740a4b2.cfargotunnel.com` (Proxied)
- **WebSockets:** `ON` (di menu **Network** domain `shasi-beauty.com`, wajib untuk `/api/omni/ws`).

---

## 3. Konfigurasi di Sisi Frontend (`shasi`)

1. **Pembersihan Tautan Admin di Landing Page:**
   - File: `shasi/src/components/landing/LandingHeader.tsx` dan `LandingFooter.tsx`
   - Tautan ke `/admin/login` (Portal Staff/Admin) sudah dihapus agar pengunjung publik tidak melihat akses portal internal.

2. **Deteksi Domain & Subdomain:**
   - File: `shasi/src/lib/domain.ts`
   - Fungsi `isDashboardDomain()` dan `isPublicDomain()` mendeteksi apakah aplikasi dibuka via `dashboard.shasi-beauty.com` atau `shasi-beauty.com`.

3. **Routing Aplikasi & SPA Fallback:**
   - File: `shasi/src/App.tsx` & `shasi/src/components/auth/ProtectedRoute.tsx`:
     - Di `dashboard.shasi-beauty.com`, rute `/` langsung mengarahkan ke `/admin/login` atau `/dashboard`.
     - Di `shasi-beauty.com`, percobaan akses ke rute internal diarahkan ke `https://dashboard.shasi-beauty.com/...`.
   - File `shasi/public/_redirects` (`/* /index.html 200`) mencegah error `404` saat refresh halaman SPA di Cloudflare Pages.

---

## 4. Letak Menu Pengaturan di Cloudflare Dashboard (Panduan Cepat)

> **Catatan penting:** Subdomain frontend (`shasi-beauty.com`, `dashboard.shasi-beauty.com`, `www`) **memang tidak ada di menu Tunnel**, karena tidak melewati server VM GCP melainkan langsung di-host di Cloudflare Pages.

1. **Melihat / Mengubah Domain Frontend & Env Variable (`Pages`):**
   - Buka **[dash.cloudflare.com](https://dash.cloudflare.com/)** → menu kiri **Build → Compute → Workers & Pages** → klik **`sc-project-fe`**.
   - Tab **Deployments**: lihat riwayat build otomatis dari branch `main`.
   - Tab **Custom domains**: tempat melihat/menambah domain frontend (`shasi-beauty.com`, `dashboard.shasi-beauty.com`, `www.shasi-beauty.com`).
   - Tab **Settings → Variables and Secrets**: tempat mengatur `VITE_API_BASE_URL`, `VITE_GTM_ID`, dll. *(Setelah mengubah variable, lakukan deployment baru agar ter-bake ke build Vite).*

2. **Melihat / Mengubah DNS (`DNS Records`):**
   - Buka **[dash.cloudflare.com](https://dash.cloudflare.com/)** → pilih domain **`shasi-beauty.com`** → **DNS → Records**.
   - Di sini terlihat gabungan semua record: domain frontend mengarah ke `sc-project-fe.pages.dev`, sedangkan `api` mengarah ke `...cfargotunnel.com`.

3. **Melihat / Mengubah Tunnel Backend (`Zero Trust`):**
   - Buka **[Cloudflare Zero Trust](https://one.dash.cloudflare.com/)** → **Networks → Tunnels** → klik **`tunnel-shasi`** → **Configure** → tab **Published application routes / Public Hostnames**.
   - Di sini hanya ada `api.shasi-beauty.com` → `http://backend:8080`.

---

## 5. Perintah CLI yang Berguna (`cloudflared`)

Jika mengelola lewat terminal di laptop yang sudah login `cloudflared`:

```bash
# Melihat daftar tunnel aktif
cloudflared tunnel list

# Melihat status koneksi tunnel
cloudflared tunnel info tunnel-shasi

# Menambahkan rute DNS CNAME otomatis untuk subdomain baru
cloudflared tunnel route dns tunnel-shasi <subdomain.domain.com>
```

---

## 6. (Opsional) Cloudflare Edge Redirect Rule

Meskipun aplikasi frontend sudah menangani redirect dari `shasi-beauty.com/admin/login` ke `dashboard.shasi-beauty.com/admin/login`, Anda juga dapat menambahkan aturan redirect instan di level Cloudflare Edge (sebelum request menyentuh server):

1. Masuk ke **Cloudflare Dashboard** → pilih domain `shasi-beauty.com`.
2. Buka menu **Rules** → **Redirect Rules** → **Create rule**.
3. Masukkan:
   - **Rule name:** `Redirect Admin Login to Dashboard Subdomain`
   - **If incoming requests match:**
     - Field: `Hostname` **equals** `shasi-beauty.com`
     - **AND** `URI Path` **starts with** `/admin`
   - **Then:**
     - Type: `Dynamic` atau `Static`
     - Target URL: `https://dashboard.shasi-beauty.com/admin/login`
     - Status code: `301` (Permanent)
4. Klik **Deploy**.

---

## 7. Ringkasan Deploy CI/CD (Backend GCP + Frontend Cloudflare Pages)

- **Frontend (`shasi/`):** Otomatis di-build dan di-deploy oleh **Cloudflare Pages (`sc-project-fe`)** setiap ada push ke branch `main`.
- **Backend (`sc-pos-be/`):** Otomatis di-build oleh **GitHub Actions** (`.github/workflows/deploy.yml`) lalu di-pull & dijalankan di VM GCP via `docker compose --profile cloudflare up -d --remove-orphans` (hanya menjalankan `sc_backend` dan `sc_cloudflared`; nilai `BACKEND_BASE_URL` otomatis disinkronkan dari GitHub Secret/Variable `BACKEND_BASE_URL` dengan default `https://api.shasi-beauty.com`).
- **Self-Host Docker Lokal (Opsional):** Jika ingin menyalakan container Nginx frontend lokal di Docker, jalankan `docker compose --profile with-local-frontend up -d`.

