import { Capacitor } from '@capacitor/core';
import { BluetoothSerial } from '@fmesasc/capacitor-bluetooth-serial';
// @ts-ignore
import EscPosEncoder from 'esc-pos-encoder';

export interface BluetoothDevice {
  name: string;
  address: string;
}

export class ThermalPrinterService {
  private static SELECTED_PRINTER_KEY = 'pos_bt_printer_address';
  private static SELECTED_PRINTER_NAME_KEY = 'pos_bt_printer_name';

  /** Check if running inside native Android/iOS wrapper */
  static isNative(): boolean {
    return Capacitor.isNativePlatform();
  }

  /** Get list of paired Bluetooth devices */
  static async getPairedDevices(): Promise<BluetoothDevice[]> {
    if (!this.isNative()) return [];
    try {
      const state = await BluetoothSerial.isEnabled();
      if (!state.enabled) {
        await BluetoothSerial.enable();
      }
      const result = await BluetoothSerial.scan();
      return (result.devices || []).map((d) => ({
        name: d.name || 'Unknown Printer',
        address: d.address,
      }));
    } catch (err) {
      console.warn('Gagal membaca daftar perangkat Bluetooth:', err);
      return [];
    }
  }

  /** Set default printer */
  static setDefaultPrinter(device: BluetoothDevice) {
    localStorage.setItem(this.SELECTED_PRINTER_KEY, device.address);
    localStorage.setItem(this.SELECTED_PRINTER_NAME_KEY, device.name);
  }

  /** Get default printer address */
  static getDefaultPrinter(): { address: string; name: string } | null {
    const address = localStorage.getItem(this.SELECTED_PRINTER_KEY);
    const name = localStorage.getItem(this.SELECTED_PRINTER_NAME_KEY) || 'Printer Kasir';
    if (!address) return null;
    return { address, name };
  }

  /** Test print to verify Bluetooth connection */
  static async testPrint(targetAddress?: string): Promise<boolean> {
    const saved = this.getDefaultPrinter();
    const address = targetAddress || saved?.address;
    if (!address) {
      throw new Error('Alamat printer belum dipilih');
    }

    await BluetoothSerial.connect({ address });
    try {
      const encoder = new EscPosEncoder();
      const bytes = encoder
        .initialize()
        .align('center')
        .bold(true)
        .line('*** TEST PRINT BERHASIL ***')
        .bold(false)
        .line('Shasi Beauty Care POS')
        .line('Printer Bluetooth Terhubung!')
        .line(new Date().toLocaleString('id-ID'))
        .newline()
        .newline()
        .encode();

      await BluetoothSerial.write({
        address,
        value: Array.from(bytes),
      });
      return true;
    } finally {
      try {
        await BluetoothSerial.disconnect({ address });
      } catch {
        // ignore disconnect error
      }
    }
  }

  /** Print receipt directly to thermal printer via Bluetooth ESC/POS */
  static async printReceipt(
    transaction: any,
    settings: any,
    paperSize: 58 | 80 = 58
  ): Promise<boolean> {
    const defaultPrinter = this.getDefaultPrinter();
    if (!defaultPrinter?.address) {
      throw new Error(
        'Printer Bluetooth belum dipilih. Silakan atur printer di menu Pengaturan Kasir.'
      );
    }
    const address = defaultPrinter.address;

    await BluetoothSerial.connect({ address });

    try {
      const encoder = new EscPosEncoder();
      const clinicName =
        settings?.invoice_header_title ||
        settings?.clinic_name ||
        'Shasi Beauty Care';
      const clinicPhone = settings?.phone_number || '';
      const clinicAddress = settings?.address || '';
      const footerText =
        settings?.invoice_footer_text || 'Terima kasih atas kunjungan Anda!';

      const width = paperSize === 58 ? 32 : 42;

      let doc = encoder
        .initialize()
        .align('center')
        .bold(true)
        .line(clinicName)
        .bold(false);

      if (clinicAddress) {
        doc = doc.line(clinicAddress);
      }
      if (clinicPhone) {
        doc = doc.line(`Telp: ${clinicPhone}`);
      }

      doc = doc
        .line('-'.repeat(width))
        .align('left')
        .line(`No    : ${transaction.transaction_code || '-'}`)
        .line(
          `Tgl   : ${new Date(
            transaction.created_at || Date.now()
          ).toLocaleString('id-ID')}`
        )
        .line(`Kasir : ${transaction.creator?.full_name || '-'}`)
        .line(`Pasien: ${transaction.patient?.full_name || 'Umum'}`)
        .line('-'.repeat(width));

      // Line items
      const items = transaction.items || [];
      for (const item of items) {
        const itemName = (
          item.service?.name ||
          item.product?.name ||
          'Item'
        ).slice(0, width - 2);

        doc = doc.line(itemName);

        const qtyPrice = `${item.quantity} x ${Number(
          item.unit_price || 0
        ).toLocaleString('id-ID')}`;
        const itemTotal = `Rp ${Number(
          item.total_price || (item.unit_price || 0) * (item.quantity || 1)
        ).toLocaleString('id-ID')}`;

        const spaces = Math.max(1, width - qtyPrice.length - itemTotal.length);
        doc = doc.line(qtyPrice + ' '.repeat(spaces) + itemTotal);
      }

      doc = doc.line('-'.repeat(width));

      // Subtotal & Discounts
      const subtotalStr = `Rp ${Number(
        transaction.subtotal || transaction.total_amount || 0
      ).toLocaleString('id-ID')}`;
      const subtotalLine =
        'Subtotal:' +
        ' '.repeat(Math.max(1, width - 9 - subtotalStr.length)) +
        subtotalStr;
      doc = doc.line(subtotalLine);

      if (Number(transaction.discount_amount || 0) > 0) {
        const discStr = `-Rp ${Number(
          transaction.discount_amount
        ).toLocaleString('id-ID')}`;
        const discLine =
          'Diskon:' +
          ' '.repeat(Math.max(1, width - 7 - discStr.length)) +
          discStr;
        doc = doc.line(discLine);
      }

      // Total
      const totalStr = `Rp ${Number(
        transaction.total_amount || 0
      ).toLocaleString('id-ID')}`;
      doc = doc
        .line('-'.repeat(width))
        .bold(true)
        .line(
          'TOTAL:' +
            ' '.repeat(Math.max(1, width - 6 - totalStr.length)) +
            totalStr
        )
        .bold(false)
        .line(
          `Metode: ${(transaction.payment_method || 'CASH').toUpperCase()}`
        )
        .line('-'.repeat(width))
        .align('center')
        .line(footerText)
        .newline()
        .newline()
        .newline();

      const bytes = doc.encode();

      await BluetoothSerial.write({
        address,
        value: Array.from(bytes),
      });

      return true;
    } finally {
      try {
        await BluetoothSerial.disconnect({ address });
      } catch {
        // ignore disconnect error
      }
    }
  }
}

