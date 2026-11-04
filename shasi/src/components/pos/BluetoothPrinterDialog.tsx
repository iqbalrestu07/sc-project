import { useState, useEffect } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Printer, RefreshCw, Check, AlertCircle } from "lucide-react";
import { ThermalPrinterService, BluetoothDevice } from "@/lib/printer/bluetoothPrinter";
import { toast } from "sonner";

interface BluetoothPrinterDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function BluetoothPrinterDialog({
  open,
  onOpenChange,
}: BluetoothPrinterDialogProps) {
  const [devices, setDevices] = useState<BluetoothDevice[]>([]);
  const [selectedDevice, setSelectedDevice] = useState<BluetoothDevice | null>(null);
  const [loading, setLoading] = useState(false);
  const [testing, setTesting] = useState(false);
  const isNative = ThermalPrinterService.isNative();

  const loadDevices = async () => {
    setLoading(true);
    try {
      const paired = await ThermalPrinterService.getPairedDevices();
      setDevices(paired);
      const def = ThermalPrinterService.getDefaultPrinter();
      if (def) {
        setSelectedDevice(def);
      } else if (paired.length > 0) {
        setSelectedDevice(paired[0]);
      }
    } catch (e: any) {
      toast.error("Gagal membaca daftar perangkat Bluetooth: " + (e.message || ""));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (open) {
      loadDevices();
    }
  }, [open]);

  const handleSelect = (device: BluetoothDevice) => {
    setSelectedDevice(device);
    ThermalPrinterService.setDefaultPrinter(device);
    toast.success(`Printer default diubah ke ${device.name}`);
  };

  const handleTestPrint = async () => {
    if (!selectedDevice) {
      toast.error("Pilih printer terlebih dahulu!");
      return;
    }
    setTesting(true);
    try {
      await ThermalPrinterService.testPrint(selectedDevice.address);
      toast.success("Test print berhasil! Periksa struk yang keluar dari printer.");
    } catch (err: any) {
      toast.error("Gagal mencetak: " + (err.message || "Pastikan printer menyala dan terhubung"));
    } finally {
      setTesting(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Printer className="h-5 w-5 text-primary" />
            <span>Pengaturan Printer Kasir (Bluetooth)</span>
          </DialogTitle>
          <DialogDescription>
            Hubungkan printer thermal kasir 58mm atau 80mm via Bluetooth untuk cetak struk instan.
          </DialogDescription>
        </DialogHeader>

        {!isNative ? (
          <div className="p-3 bg-muted/50 rounded-lg border text-xs text-muted-foreground space-y-1">
            <div className="flex items-center gap-1.5 font-medium text-foreground">
              <AlertCircle className="h-4 w-4 text-amber-500" />
              <span>Mode Browser Web Terdeteksi</span>
            </div>
            <p>
              Fitur Bluetooth direct print aktif saat aplikasi dijalankan sebagai APK native di Tablet Kasir Android. Di browser web biasa, pencetakan struk menggunakan dialog cetak bawaan browser.
            </p>
          </div>
        ) : (
          <div className="space-y-4 py-2">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
                Daftar Perangkat Paired
              </span>
              <Button
                variant="ghost"
                size="sm"
                className="h-7 text-xs gap-1"
                onClick={loadDevices}
                disabled={loading}
              >
                <RefreshCw className={`h-3 w-3 ${loading ? "animate-spin" : ""}`} />
                Pindai Ulang
              </Button>
            </div>

            {loading ? (
              <div className="py-6 text-center text-xs text-muted-foreground">
                Memuat daftar printer...
              </div>
            ) : devices.length === 0 ? (
              <div className="p-4 rounded-lg border border-dashed text-center text-xs text-muted-foreground space-y-1">
                <p className="font-medium text-foreground">Tidak ada printer Bluetooth yang terpasang</p>
                <p>
                  Silakan pasangkan (*pair*) printer kasir Anda terlebih dahulu di menu <strong>Pengaturan Bluetooth Tablet Android</strong>, lalu tekan tombol "Pindai Ulang".
                </p>
              </div>
            ) : (
              <div className="space-y-2 max-h-[220px] overflow-y-auto">
                {devices.map((device) => {
                  const isSelected = selectedDevice?.address === device.address;
                  return (
                    <div
                      key={device.address}
                      onClick={() => handleSelect(device)}
                      className={`p-3 rounded-lg border cursor-pointer transition-colors flex items-center justify-between ${
                        isSelected
                          ? "border-primary bg-primary/5 ring-1 ring-primary"
                          : "hover:border-primary/50"
                      }`}
                    >
                      <div>
                        <div className="font-medium text-sm flex items-center gap-2">
                          <span>{device.name}</span>
                          {isSelected && (
                            <Badge className="text-[10px] h-4 px-1.5 bg-primary text-primary-foreground">
                              Aktif
                            </Badge>
                          )}
                        </div>
                        <div className="text-xs text-muted-foreground font-mono mt-0.5">
                          {device.address}
                        </div>
                      </div>
                      {isSelected ? (
                        <Check className="h-4 w-4 text-primary" />
                      ) : (
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-7 text-xs"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleSelect(device);
                          }}
                        >
                          Pilih
                        </Button>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        )}

        <DialogFooter className="gap-2 sm:gap-0">
          {isNative && selectedDevice && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleTestPrint}
              disabled={testing}
              className="gap-1.5"
            >
              <Printer className="h-3.5 w-3.5" />
              {testing ? "Mencetak..." : "Test Print Struk"}
            </Button>
          )}
          <Button
            type="button"
            onClick={() => onOpenChange(false)}
            size="sm"
          >
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

