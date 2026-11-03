# Rencana & Arsitektur Pengembangan Mobile/Tablet Kasir (Capacitor Wrapper)

> _Last updated: 2026-11-03_

Dokumen ini adalah rencana arsitektur dan panduan teknis langkah demi langkah untuk membungkus (*wrap*) frontend web **Shasi Beauty Care** (`shasi`) menjadi aplikasi Android native (`.apk`) untuk tablet kasir dengan dukungan **Cetak Struk Thermal Bluetooth instan**.

---

## 1. Mengapa Solusi "Wrapper" (Capacitor), Bukan Flutter?

| Kriteria | **Capacitor Wrapper (Rekomendasi)** | **Flutter (Bikin Ulang dari Nol)** |
| :--- | :--- | :--- |
| **Codebase** | **1 Codebase** (React + TypeScript yang sudah ada). | **2 Codebase Terpisah** (React + Flutter/Dart). |
| **Logic & Validasi** | Langsung pakai logika auth, keranjang, diskon, komisi, dan stok yang sudah berjalan. | Harus menulis ulang ratusan fungsi bisnis di Dart. |
| **Waktu Pengerjaan** | **3 – 5 Hari Kerja**. | **1 – 2 Bulan**. |
| **Maintenance** | Update fitur web = update juga di tablet kasir. | Setiap ada perubahan harus dikerjakan 2 kali. |
| **Thermal Printer** | Didukung penuh via plugin Bluetooth Serial / ESC-POS native. | Didukung via plugin Flutter Bluetooth. |

---

## 2. Arsitektur Sistem

```
┌────────────────────────────────────────────────────────────────────────┐
│                   Tablet Kasir Android (Samsung / iPad)                │
│                                                                        │
│   ┌────────────────────────────────────────────────────────────────┐   │
│   │                 React Web App (shasi)                          │   │
│   │   - POSInterface.tsx                                           │   │
│   │   - TanStack Query + AuthContext + Tailwind CSS                │   │
│   │   - Deteksi platform: isNative = Capacitor.isNativePlatform()  │   │
│   └───────────────────────────────┬────────────────────────────────┘   │
│                                   │                                    │
│                     Capacitor JavaScript Bridge                        │
│                                   │                                    │
│   ┌───────────────────────────────▼────────────────────────────────┐   │
│   │                  Native Capacitor Plugins                      │   │
│   │   1. @pantrist/capacitor-bluetooth-serial                      │   │
│   │      (Koneksi SPP / RFCOMM Bluetooth ke Printer)               │   │
│   │   2. @capacitor/screen-orientation                             │   │
│   │      (Kunci orientasi tablet ke Landscape / Portrait)          │   │
│   │   3. @capacitor/status-bar                                     │   │
│   │      (Immersive Kiosk Mode — Full Screen tanpa URL bar)        │   │
│   └───────────────────────────────┬────────────────────────────────┘   │
└───────────────────────────────────┼────────────────────────────────────┘
                                    │ Bluetooth (ESC/POS raw bytes)
                                    ▼
                ┌───────────────────────────────────────┐
                │     Printer Thermal Bluetooth 58/80mm │
                │     (Contoh: Panda, RPP02, Iware,     │
                │      Epson, VSC, Zjiang)              │
                │     → Struk keluar otomatis dlm 1 dtk │
                └───────────────────────────────────────┘
```

---

## 3. Langkah-langkah Teknis Implementasi

### Tahap 1: Inisialisasi Capacitor di `shasi`

Jalankan perintah berikut di direktori `shasi/`:

```bash
cd shasi

# 1. Install Capacitor Core & CLI
npm install @capacitor/core @capacitor/cli @capacitor/android

# 2. Inisialisasi konfigurasi Capacitor
npx cap init "Shasi POS" "com.shasi.pos" --web-dir dist

# 3. Install plugin Bluetooth Serial & Screen Orientation
npm install @pantrist/capacitor-bluetooth-serial @capacitor/screen-orientation @capacitor/status-bar

# 4. Install ESC/POS Encoder (untuk format teks, tebal, garis struk thermal)
npm install esc-pos-encoder
```

### Tahap 2: Konfigurasi `capacitor.config.ts`

File konfigurasi utama di `shasi/capacitor.config.ts`:

```typescript
import { CapacitorConfig } from '@capacitor/cli';

const config: CapacitorConfig = {
  appId: 'com.shasi.pos',
  appName: 'Shasi POS',
  webDir: 'dist',
  server: {
    // Mode produksi: menggunakan aset lokal bundle dist/
    androidScheme: 'https',
    // Opsional untuk live-reload saat testing di tablet:
    // url: 'https://dashboard.shasi-beauty.com'
  },
  plugins: {
    CapacitorCookies: {
      enabled: true,
    },
  },
};

export default config;
```

### Tahap 3: Izin Android (`AndroidManifest.xml`)

Saat platform Android ditambahkan (`npx cap add android`), tambahkan izin Bluetooth di `shasi/android/app/src/main/AndroidManifest.xml`:

```xml
<!-- Izin Bluetooth untuk Printer Thermal Kasir -->
<uses-permission android:name="android.permission.BLUETOOTH" />
<uses-permission android:name="android.permission.BLUETOOTH_ADMIN" />
<uses-permission android:name="android.permission.BLUETOOTH_CONNECT" />
<uses-permission android:name="android.permission.BLUETOOTH_SCAN" />
<uses-permission android:name="android.permission.ACCESS_FINE_LOCATION" />
```

---

## 4. Implementasi Kode Cetak Bluetooth di React

Buat modul helper baru di frontend: `shasi/src/lib/printer/bluetoothPrinter.ts`

```typescript
import { BluetoothSerial } from '@pantrist/capacitor-bluetooth-serial';
import { Capacitor } from '@capacitor/core';
import EscPosEncoder from 'esc-pos-encoder';

export interface BluetoothDevice {
  name: string;
  address: string; // MAC Address printer
}

export class ThermalPrinterService {
  private static SELECTED_PRINTER_KEY = 'pos_bt_printer_address';

  /** Cek apakah aplikasi berjalan di tablet native (Android/iOS) */
  static isNative(): boolean {
    return Capacitor.isNativePlatform();
  }

  /** Scan daftar printer bluetooth yang sudah terpasang (paired) */
  static async getPairedDevices(): Promise<BluetoothDevice[]> {
    if (!this.isNative()) return [];
    try {
      const isEnabled = await BluetoothSerial.isEnabled();
      if (!isEnabled.enabled) {
        await BluetoothSerial.enable();
      }
      const response = await BluetoothSerial.list();
      return response.devices.map((d: any) => ({
        name: d.name || 'Unknown Printer',
        address: d.address,
      }));
    } catch (err) {
      console.error('Gagal membaca perangkat Bluetooth:', err);
      return [];
    }
  }

  /** Simpan printer default kasir */
  static setDefaultPrinter(address: string) {
    localStorage.setItem(this.SELECTED_PRINTER_KEY, address);
  }

  static getDefaultPrinter(): string | null {
    return localStorage.getItem(this.SELECTED_PRINTER_KEY);
  }

  /** Cetak struk transaksi langsung ke printer Bluetooth */
  static async printReceipt(transaction: any, settings: any, paperSize: 58 | 80 = 58): Promise<boolean> {
    const printerAddress = this.getDefaultPrinter();
    if (!printerAddress) {
      throw new Error('Printer Bluetooth belum dipilih. Silakan atur di menu Pengaturan Kasir.');
    }

    // 1. Hubungkan ke printer
    await BluetoothSerial.connect({ address: printerAddress });

    try {
      // 2. Format struk dengan ESC/POS encoder
      const encoder = new EscPosEncoder();
      const clinicName = settings.invoice_header_title || settings.clinic_name || 'Shasi Beauty Care';
      const clinicPhone = settings.phone_number || '';
      const clinicAddress = settings.address || '';

      const width = paperSize === 58 ? 32 : 48; // Lebar karakter struk thermal

      let result = encoder
        .initialize()
        .align('center')
        .bold(true)
        .line(clinicName)
        .bold(false)
        .line(clinicAddress)
        .line(clinicPhone)
        .line('-'.repeat(width))
        .align('left')
        .line(`No: ${transaction.transaction_code}`)
        .line(`Tgl: ${new Date(transaction.created_at).toLocaleString('id-ID')}`)
        .line(`Kasir: ${transaction.creator?.full_name || '-'}`)
        .line(`Pasien: ${transaction.patient?.full_name || 'Umum'}`)
        .line('-'.repeat(width));

      // Baris item produk/layanan
      for (const item of transaction.items || []) {
        const itemName = (item.service?.name || item.product?.name || 'Item').slice(0, width - 12);
        const itemQtyPrice = `${item.quantity}x Rp ${Number(item.unit_price).toLocaleString('id-ID')}`;
        const itemSubtotal = `Rp ${Number(item.total_price).toLocaleString('id-ID')}`;
        
        result = result
          .line(itemName)
          .align('right')
          .line(`${itemQtyPrice} = ${itemSubtotal}`)
          .align('left');
      }

      result = result
        .line('-'.repeat(width))
        .align('right')
        .bold(true)
        .line(`TOTAL: Rp ${Number(transaction.total_amount).toLocaleString('id-ID')}`)
        .bold(false)
        .line(`Metode: ${transaction.payment_method?.toUpperCase() || 'CASH'}`)
        .align('center')
        .line('-'.repeat(width))
        .line(settings.invoice_footer_text || 'Terima kasih atas kunjungan Anda!')
        .newline()
        .newline()
        .cut(); // Potong kertas (jika printer support auto-cutter)

      // 3. Kirim raw bytes ke printer Bluetooth
      const bytes = result.encode();
      await BluetoothSerial.write({ value: bytes });

      return true;
    } finally {
      // 4. Putuskan koneksi agar printer siap untuk transaksi berikutnya
      await BluetoothSerial.disconnect();
    }
  }
}
```

---

## 5. Integrasi ke Tombol "Cetak Struk" (`POSInterface.tsx`)

Di fungsi `handlePrintReceipt` pada `POSInterface.tsx`:

```typescript
const handlePrintReceipt = async () => {
  if (!completedTransaction) return;

  // Jika dijalankan di Tablet Android via Wrapper:
  if (ThermalPrinterService.isNative()) {
    try {
      toast.info('Mengirim struk ke printer Bluetooth...');
      await ThermalPrinterService.printReceipt(completedTransaction, settings);
      toast.success('Struk berhasil dicetak!');
      setShowPrintPrompt(false);
      return;
    } catch (err: any) {
      toast.error('Gagal cetak bluetooth: ' + err.message);
      // Fallback ke browser print jika bluetooth gagal
    }
  }

  // Jika dibuka di browser PC/Laptop biasa:
  printTransactionReceipt(completedTransaction, settings);
  setShowPrintPrompt(false);
};
```

---

## 6. Alur Build APK untuk Tablet Kasir

Setiap kali Anda selesai memperbarui kode di frontend:

```bash
# 1. Build aplikasi web React
npm run build

# 2. Sinkronkan file build ke proyek Android
npx cap sync android

# 3. Buka Android Studio untuk build APK
npx cap open android
# Atau langsung build via command line:
cd android && ./gradlew assembleDebug

# Output APK akan berada di:
# shasi/android/app/build/outputs/apk/debug/app-debug.apk
```

File `.apk` tersebut tinggal dipindahkan ke tablet kasir Android (bisa lewat WhatsApp Web, Google Drive, atau kabel USB) dan langsung di-install.

---

## 7. Rekomendasi Pengaturan di Tablet Kasir (Kiosk Mode)

Agar tablet kasir aman dan staf tidak membuka aplikasi lain:
1. **Screen Pinning (Kunci Layar):**
   - Di Android Tablet: Buka **Settings** → **Security** → **App Pinning / Kunci Aplikasi**.
   - Buka aplikasi **Shasi POS**, lalu tekan tombol *Pin*. Tablet akan terkunci hanya pada aplikasi kasir.
2. **Koneksi Bluetooth Printer:**
   - Cukup pasangkan (*pair*) printer bluetooth sekali di menu Bluetooth Android tablet dengan PIN default printer (biasanya `0000` atau `1234`).
   - Pilih printer tersebut di menu pengaturan kasir Shasi POS.

