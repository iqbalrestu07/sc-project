# Panduan Konfigurasi Domain & Cloudflare Tunnel

> _Last updated: 2026-11-03_

Dokumen ini menjelaskan arsitektur domain, konfigurasi Cloudflare Tunnel, dan pengaturan routing untuk **SC Project**.

---

## 1. Arsitektur Domain

| Domain                        | Tujuan                                   | Target Layanan     | Perilaku Routing                                                                                                                                           |
| ----------------------------- | ---------------------------------------- | ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`shasi-beauty.com`**        | Halaman publik / Marketing Landing Page  | `http://frontend:80` | - Menampilkan landing page klinik.<br>- Akses ke rute admin (`/admin/login`, `/dashboard`, dll) otomatis dialihkan (redirect) ke `dashboard.shasi-beauty.com`.<br>- Tautan ke portal admin di footer sudah dihilangkan. |
| **`dashboard.shasi-beauty.com`** | Portal internal staf / admin             | `http://frontend:80` | - Root (`/`) otomatis redirect ke `/admin/login` (jika belum login) atau `/dashboard` (jika sudah login).<br>- Menjalankan antrian, POS, rekam medis, dsb. |

---

## 2. Status Konfigurasi Cloudflare Saat Ini

Konfigurasi berikut **telah aktif** di akun Cloudflare Anda:

### A. Informasi Tunnel
- **Nama Tunnel:** `tunnel-shasi`
- **Tunnel ID:** `e5ea14bf-69d6-4fde-af48-221f4740a4b2`
- **Status Connector:** Aktif terhubung ke edge Cloudflare

### B. DNS Record
- `shasi-beauty.com` → A/CNAME ke tunnel Cloudflare (Proxied)
- `dashboard.shasi-beauty.com` → CNAME ke `e5ea14bf-69d6-4fde-af48-221f4740a4b2.cfargotunnel.com` (Proxied)

### C. Ingress Rules (Tunnel Configuration)
Trafik yang masuk ke tunnel dipetakan sebagai berikut:
```json
[
  {
    "hostname": "dashboard.shasi-beauty.com",
    "service": "http://frontend:80"
  },
  {
    "hostname": "shasi-beauty.com",
    "service": "http://frontend:80"
  },
  {
    "service": "http_status:404"
  }
]
```

---

## 3. Konfigurasi di Sisi Frontend (`shasi`)

1. **Pembersihan Footer Landing Page:**
   - File: `shasi/src/components/landing/LandingFooter.tsx`
   - Tautan `<Link to="/admin/login">Portal Admin</Link>` telah dihapus agar pengunjung publik tidak melihat tautan login admin.

2. **Deteksi Domain & Subdomain:**
   - File: `shasi/src/lib/domain.ts`
   - Fungsi `isDashboardDomain()` dan `isPublicDomain()` digunakan untuk mendeteksi apakah aplikasi sedang dibuka via `dashboard.shasi-beauty.com` atau `shasi-beauty.com`.

3. **Routing Aplikasi:**
   - File: `shasi/src/App.tsx`
   - Di `dashboard.shasi-beauty.com`, rute `/` tidak lagi me-render landing page, melainkan mengarahkan user langsung ke portal login atau dashboard.
   - Di `shasi-beauty.com`, percobaan akses ke `/admin/login` langsung dialihkan ke `https://dashboard.shasi-beauty.com/admin/login`.
   - File: `shasi/src/components/auth/ProtectedRoute.tsx` memastikan seluruh rute admin internal yang diakses dari domain utama diarahkan ke domain dashboard.

---

## 4. Pengelolaan via Cloudflare Dashboard (GUI)

Jika di masa mendatang ingin mengelola atau menambah subdomain lewat web dashboard:

1. Buka **[Cloudflare Zero Trust](https://one.dash.cloudflare.com/)**.
2. Masuk ke **Networks** → **Tunnels**.
3. Klik tunnel **`tunnel-shasi`** lalu pilih **Configure**.
4. Di tab **Public Hostnames**, Anda dapat melihat daftar hostname yang aktif:
   - `shasi-beauty.com` → `http://frontend:80`
   - `dashboard.shasi-beauty.com` → `http://frontend:80`
5. Untuk menambah hostname baru, klik **Add a public hostname**.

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

## 7. Migrasi Frontend React ke Cloudflare Pages

Arsitektur hybrid yang disarankan untuk VM Free Tier (`e2-micro` Americas):
- **Frontend (`shasi-beauty.com`, `dashboard.shasi-beauty.com`)** → **Cloudflare Pages** (Edge CDN Jakarta/SG, gratis, bandwidth unlimited)
- **Backend (`api.shasi-beauty.com`)** → **VM GCP** via **`tunnel-shasi`** (`backend` + `cloudflared`)

### Langkah Setup

1. **Tambah Subdomain API di Cloudflare Tunnel (`tunnel-shasi`)**:
   - Buka **Cloudflare Zero Trust → Networks → Tunnels → `tunnel-shasi` → Public Hostnames**.
   - Klik **Add a public hostname**:
     - Subdomain: `api`, Domain: `shasi-beauty.com`
     - Service: `HTTP` → `backend:8080`
   - Di **Cloudflare Dashboard → Network**, pastikan **WebSockets** aktif (`ON`) agar `/api/omni/ws` berjalan lancar.
2. **Deploy Frontend ke Cloudflare Pages**:
   - Buka **Cloudflare Dashboard → Workers & Pages → Create → Pages → Connect to Git**.
   - Pilih repository `sc-project`, lalu isi konfigurasi build:
     - **Production branch**: `main`
     - **Root directory**: `shasi`
     - **Build command**: `npm run build`
     - **Build output directory**: `dist`
   - Tambahkan **Environment variables** (Production & Preview):
     - `VITE_API_BASE_URL` = `https://api.shasi-beauty.com/api`
     - `VITE_GTM_ID` = `GTM-WM6XJ42S`
     - `VITE_LANDING_MODE` = `2d` (atau `hero3d`)
   - Pastikan `shasi/public/_redirects` (`/* /index.html 200`) sudah ter-push ke GitHub.
   - Klik **Save and Deploy**, lalu uji dulu lewat URL `*.pages.dev` sebelum memindahkan domain utama.
3. **Pindahkan Custom Domain ke Cloudflare Pages**:
   - Di project Cloudflare Pages → tab **Custom domains**, tambahkan:
     - `shasi-beauty.com`
     - `www.shasi-beauty.com` (opsional)
     - `dashboard.shasi-beauty.com`
   - Hapus `shasi-beauty.com` dan `dashboard.shasi-beauty.com` dari **Public Hostnames** di `tunnel-shasi` (sisakan `api.shasi-beauty.com` saja).
   - Pastikan DNS CNAME untuk `shasi-beauty.com` & `dashboard.shasi-beauty.com` mengarah ke `<nama-project>.pages.dev` (Proxied).
4. **Hemat RAM GCP setelah Cutover Berhasil**:
   - Di `sc-pos-be/.env` pada VM GCP, set `BASE_URL=https://api.shasi-beauty.com`.
   - Matikan container `frontend` di VM GCP (`sudo docker compose --profile cloudflare up -d backend cloudflared && sudo docker compose rm -s -f frontend`) dan opsional hapus job build `frontend` di `.github/workflows/deploy.yml`.

