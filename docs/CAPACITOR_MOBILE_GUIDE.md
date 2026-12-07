# Panduan Build & Penggunaan Shasi POS Android Tablet (Capacitor)

> **File ini adalah panduan lengkap** untuk membuild, mengelola source control (Git), dan mengoperasikan aplikasi Android tablet **Shasi POS** dengan integrasi printer thermal Bluetooth ESC/POS.

---

## 1. Arsitektur & Gambaran Umum

Aplikasi Android dibangun menggunakan **Capacitor 6** sebagai native wrapper di atas codebase React SPA (`shasi/`).

- **Application ID / Package:** `com.shasi.pos`
- **Application Name:** `Shasi POS`
- **Target Perangkat:** Tablet Android (dioptimalkan untuk mode Landscape)
- **Fitur Hardware Native:**
  - Koneksi Bluetooth Serial (`@fmesasc/capacitor-bluetooth-serial`)
  - ESC/POS thermal receipt formatting (`esc-pos-encoder`)
  - Screen orientation lock (`@capacitor/screen-orientation`)

---

## 2. Manajemen Git: Apa yang Perlu di-Push vs di-Ignore?

### ✅ Yang WAJIB di-Push ke Git

Berbeda dengan tools hybrid lama (seperti Cordova/PhoneGap), di Capacitor folder native `shasi/android/` adalah **first-class source code**. Folder ini **HARUS di-commit dan di-push ke Git**.

File/folder yang wajib masuk Git:
1. `shasi/android/app/src/main/AndroidManifest.xml` — memuat perizinan native (Bluetooth scan/connect, lokasi, internet).
2. `shasi/android/app/src/main/res/` — memuat logo aplikasi (`mipmap-*`), splash screen (`drawable*`), warna latar (`values/`), dan strings (`values/strings.xml`).
3. `shasi/android/build.gradle`, `app/build.gradle`, `variables.gradle`, `gradle.properties` — konfigurasi build Android SDK & plugins.
4. `shasi/android/gradle/` dan `gradlew` / `gradlew.bat` — Gradle wrapper agar build konsisten di komputer mana pun tanpa install Gradle manual.
5. `shasi/capacitor.config.ts` — konfigurasi inti Capacitor.
6. `shasi/src/lib/printer/` & `shasi/src/components/pos/BluetoothPrinterDialog.tsx` — logic ESC/POS printer service & UI dialog.

### 🚫 Yang DI-IGNORE (Jangan di-Push)

Semua file build hasil kompilasi dan konfigurasi lokal mesin **sudah otomatis di-ignore** oleh `shasi/android/.gitignore` dan root `.gitignore`:

| File / Folder Di-ignore | Alasan |
| ----------------------- | ------ |
| `shasi/android/.gradle/` | Cache internal Gradle |
| `shasi/android/app/build/` & `build/` | Output kompilasi Java/Kotlin & file `.class` |
| `shasi/android/local.properties` | Berisi path Android SDK lokal di laptop developer (berbeda tiap laptop) |
| `*.apk` & `*.aab` | File installer binary yang dihasilkan |
| `shasi/android/app/src/main/assets/public/` | File web dist sementara yang disinkronkan saat `cap sync` |
| `shasi/android/app/src/main/assets/capacitor.config.json` | Konfigurasi runtime auto-generated dari `capacitor.config.ts` |
| `.idea/` & `*.iml` | Konfigurasi workspace Android Studio / IntelliJ |

> **Kesimpulan:** Cukup jalankan `git add shasi/` seperti biasa. Git secara otomatis hanya akan menyertakan source code dan mengabaikan file binary / cache.

---

## 3. Prasyarat Lingkungan Build

Untuk mengompilasi APK dari source code, laptop membutuhkan:

1. **Node.js:** Versi 18 LTS atau lebih baru.
2. **Java Development Kit (JDK):** JDK 17 atau JDK 21 (misal via Homebrew: `brew install openjdk@17` atau Temurin/Zulu).
3. **Android Studio:** Sangat disarankan karena otomatis menyertakan Android SDK, Build-Tools (API 34/35), dan emulator tablet.

---

## 4. Cara Build APK

### Metode 1: Menggunakan Android Studio (Paling Direkomendasikan)

1. **Build asset web React:**
   ```bash
   cd shasi
   npm run build
   ```

2. **Sinkronkan ke native Android:**
   ```bash
   npx cap sync android
   ```

3. **Buka project di Android Studio:**
   ```bash
   npx cap open android
   # Atau buka folder `shasi/android` secara manual dari Android Studio
   ```

4. **Generate APK Debug:**
   - Tunggu Android Studio selesai melakukan Gradle Sync.
   - Pada menu bar atas, pilih: **Build** > **Build Bundle(s) / APK(s)** > **Build APK(s)**.
   - Setelah selesai, klik notifikasi **locate** di kanan bawah.
   - File APK berada di:  
     `shasi/android/app/build/outputs/apk/debug/app-debug.apk`

5. **Kirim dan install APK ke tablet Android:**
   - Copy file `app-debug.apk` via kabel data USB, Google Drive, WhatsApp, atau kirim langsung ke tablet.
   - Buka file APK di tablet Android dan pilih **Install**. (Jika ada peringatan keamanan, izinkan *Install Unknown Apps*).

---

### Metode 2: Menggunakan Terminal / CLI

Jika JDK dan Android SDK sudah dikonfigurasi di environment variable (`JAVA_HOME` dan `ANDROID_HOME`):

```bash
# 1. Masuk ke folder frontend dan build
cd shasi
npm run build
npx cap sync android

# 2. Build APK via Gradle Wrapper
cd android
./gradlew assembleDebug

# Lokasi APK hasil build:
# shasi/android/app/build/outputs/apk/debug/app-debug.apk
```

---

### Metode 3: Build Release (Signed APK untuk Produksi)

Untuk mendistribusikan APK rilis resmi tanpa mode debug:

1. Buat keystore tanda tangan (hanya sekali):
   ```bash
   keytool -genkey -v -keystore shasi-release.keystore -alias shasi -keyalg RSA -keysize 2048 -validity 10000
   ```
2. Di Android Studio, pilih: **Build** > **Generate Signed Bundle / APK**.
3. Pilih **APK** > Masukkan file keystore yang dibuat > Pilih build type **Release**.
4. APK release siap dipasang di tablet seluruh cabang klinik.

---

## 5. Logo & Splash Screen Aplikasi

Logo aplikasi menggunakan asset resmi klinik dari `shasi/public/logo.png` (256x256 RGBA):

- **Launcher Icons (`res/mipmap-*/`):**
  - Menggunakan format **Android Adaptive Icons** (Android 8.0+ / API 26+) dengan background putih (`#FFFFFF`) dan foreground logo klinik Shasi Beauty yang diposisikan di safe-zone (tidak akan terpotong pada launcher lingkaran, squircle, maupun kotak).
  - Menyediakan fallback legacy icon (`ic_launcher.png` dan `ic_launcher_round.png`) untuk kompatibilitas versi Android lama:
    - `mdpi`: 48x48 (fg: 108x108)
    - `hdpi`: 72x72 (fg: 162x162)
    - `xhdpi`: 96x96 (fg: 216x216)
    - `xxhdpi`: 144x144 (fg: 324x324)
    - `xxxhdpi`: 192x192 (fg: 432x432)
- **Splash Screen (`res/drawable*/splash.png`):**
  - Menggantikan splash Capacitor default dengan logo Shasi Beauty elegan di tengah layar berlatar belakang putih bersih untuk orientasi Landscape dan Portrait tablet.

> Jika di masa mendatang logo klinik diganti, cukup replace `shasi/public/logo.png` lalu jalankan kembali skrip update icon sebelum menjalankan `npx cap sync android`.

---

## 6. Panduan Penggunaan Printer Thermal Bluetooth di POS Tablet

Aplikasi Shasi POS mendukung cetak struk kasir secara **langsung tanpa dialog print browser** menggunakan printer thermal Bluetooth (ESC/POS 58mm atau 80mm).

### Langkah 1: Pairing Printer di Pengaturan Tablet Android

1. Nyalakan printer thermal Bluetooth Anda.
2. Buka menu **Pengaturan (Settings)** pada tablet Android > pilih **Bluetooth**.
3. Cari perangkat baru (Scan). Nama printer biasanya berupa: `RPP02N`, `MP-58`, `POS-58`, `Bluetooth Printer`, `EP58`, dll.
4. Klik untuk pairing / memasangkan. Masukkan PIN pairing (PIN default pabrik umumnya `0000` atau `1234`).
5. Pastikan printer sudah berstatus **Paired / Tersambung**.

### Langkah 2: Konfigurasi Printer di Aplikasi Shasi POS

1. Buka aplikasi **Shasi POS** di tablet.
2. Masuk ke halaman **Kasir (POS)** (`/pos`).
3. Pada header panel keranjang belanja sebelah kanan, klik tombol **Printer Bluetooth** (ikon printer).
4. Jika muncul dialog perizinan Android (*Allow Shasi POS to find, connect to and determine the relative position of nearby devices?*), pilih **Izinkan (Allow)**.
5. Pada modal konfigurasi printer:
   - Pilih perangkat printer Anda dari daftar perangkat yang terpasang (*Paired Devices*).
   - Pilih lebar kertas: **58mm (Standar Portabel)** atau **80mm (Desktop Kasir)**.
   - Klik **Hubungkan & Test Print**.
   - Printer akan mencetak struk pengujian koneksi bertuliskan *"TEST PRINT SUKSES - Shasi POS Thermal Printer OK"*.
6. Pengaturan printer akan otomatis tersimpan di memori tablet, sehingga kasir tidak perlu mengatur ulang setiap kali membuka aplikasi.

### Langkah 3: Cetak Struk Transaksi

1. Proses transaksi kasir seperti biasa: pilih produk/layanan, pilih pasien, pilih metode pembayaran, dan klik **Bayar**.
2. Pada dialog sukses pembayaran atau pada detail riwayat transaksi:
   - Klik tombol **Cetak Struk Thermal (Bluetooth)**.
   - Struk transaksi akan langsung tercetak seketika dalam hitungan detik.
   - Format struk mencakup: Nama & alamat klinik, tanggal/jam transaksi, nama kasir, nama pasien, daftar item & harga, diskon, total pembayaran, serta ucapan terima kasih.

---

## 7. Troubleshooting & Tanya Jawab (FAQ)

### Q: Tombol Printer Bluetooth tidak memunculkan printer saya?
1. Pastikan Bluetooth tablet dalam kondisi **Aktif**.
2. Pastikan printer thermal sudah di-pairing terlebih dahulu di menu Bluetooth bawaan tablet Android (OS level). Plugin membaca daftar *Paired Devices*.
3. Pastikan izin Bluetooth (*Nearby Devices Permission*) sudah diizinkan untuk aplikasi Shasi POS. Buka *Pengaturan Tablet > Aplikasi > Shasi POS > Izin > Perangkat di Sekitar > Izinkan*.

### Q: Teks struk terpotong atau terlalu kecil di pinggir?
Buka kembali modal pengaturan printer di POS, lalu ubah pilihan lebar kertas antara **58mm** (lebar 32 karakter) dan **80mm** (lebar 48 karakter) sesuai spesifikasi kertas fisik printer Anda.

### Q: Apakah aplikasi tetap bisa digunakan di browser laptop kasir?
**Bisa.** Service printer Bluetooth dirancang dengan fitur *graceful fallback*:
- Jika dibuka di tablet Android (Capacitor native), tombol printer Bluetooth aktif dan langsung mencetak via Bluetooth.
- Jika dibuka di browser laptop/PC biasa, sistem mendeteksi lingkungan Web dan mengarahkan ke dialog cetak browser standard (`window.print()`).

### Q: Mengapa saat pertama kali dibuka aplikasi meminta login kembali?
Aplikasi tablet terhubung ke backend API produksi (`https://api.shasi-beauty.com/api` atau `http://localhost:8080/api` tergantung konfigurasi `.env`). Kasir cukup login satu kali, dan token autentikasi akan tersimpan aman di `localStorage` tablet.

### Q: Error `Gradle 8.14.3 is incompatible with the Gradle JVM version 25` saat Gradle Sync?
Android Studio secara default kadang memakai JDK 25 yang belum didukung Gradle 8.14.3:
1. Tekan **`Ctrl + Alt + S`** di Android Studio untuk membuka **Settings**.
2. Masuk ke **Build, Execution, Deployment > Build Tools > Gradle**.
3. Ubah **Gradle JDK** menjadi **JDK 17** atau **JDK 21** (`jbr-17` / `jbr-21`).
4. Klik **Apply > OK**, lalu klik **Try Again / Sync Project with Gradle Files**.

### Q: Setelah ubah kode React (`shasi/src/`), kenapa tampilan di APK/Emulator tidak berubah?
`npx cap sync android` hanya menyalin folder `dist/` ke `shasi/android/`, belum meng-compile ulang APK:
1. Jalankan `cd shasi && npm run build && npx cap sync android`.
2. Di Android Studio, klik **Run (▶)** untuk emulator atau **Build > Generate App Bundles or APKs > Generate APKs** untuk file APK.
3. Jika masih muncul cache lama di perangkat/emulator, **uninstall** aplikasi Shasi POS terlebih dahulu lalu install ulang.

### Q: Apakah APK otomatis membuka Dashboard (bukan Landing Page)?
**Ya.** Fungsi `isDashboardDomain()` di `shasi/src/lib/domain.ts` otomatis mendeteksi `Capacitor.isNativePlatform()`, sehingga aplikasi Android langsung mengarah ke `/admin/login` → Dashboard.

---

_Dokumentasi dibuat: 2026-11-03 | Diperbarui: 2026-12-07_

