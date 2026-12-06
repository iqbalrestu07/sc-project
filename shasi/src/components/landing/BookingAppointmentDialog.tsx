import { useState } from "react";
import { useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { format } from "date-fns";
import { Calendar, Clock, CheckCircle2, Loader2 } from "lucide-react";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { apiClient, API_ENDPOINTS } from "@/integrations/api";
import { toast } from "sonner";

interface PublicService {
  id: string;
  name: string;
  base_price: number;
  duration_minutes?: number | null;
}

interface BookingAppointmentDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function BookingAppointmentDialog({
  open,
  onOpenChange,
}: BookingAppointmentDialogProps) {
  const { orgSlug } = useParams<{ orgSlug?: string }>();
  const todayStr = format(new Date(), "yyyy-MM-dd");

  const [fullName, setFullName] = useState("");
  const [phone, setPhone] = useState("");
  const [serviceId, setServiceId] = useState("");
  const [scheduledDate, setScheduledDate] = useState(todayStr);
  const [scheduledTime, setScheduledTime] = useState("10:00");
  const [notes, setNotes] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [submitted, setSubmitted] = useState(false);

  const { data: services = [], isLoading: servicesLoading } = useQuery({
    queryKey: ["public-services", orgSlug ?? "default"],
    queryFn: async () => {
      const resp = await apiClient.get<{ data: PublicService[] }>(
        API_ENDPOINTS.APPOINTMENTS.PUBLIC_SERVICES,
        orgSlug ? { org: orgSlug } : undefined
      );
      return resp.data ?? [];
    },
    enabled: open,
  });

  const handleClose = (nextOpen: boolean) => {
    onOpenChange(nextOpen);
    if (!nextOpen) {
      setSubmitted(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!fullName.trim() || !phone.trim() || !serviceId || !scheduledDate || !scheduledTime) {
      toast.error("Mohon lengkapi nama, nomor HP/WhatsApp, layanan, tanggal, dan jam.");
      return;
    }

    setSubmitting(true);
    try {
      const url = orgSlug
        ? `${API_ENDPOINTS.APPOINTMENTS.PUBLIC_CREATE}?org=${encodeURIComponent(orgSlug)}`
        : API_ENDPOINTS.APPOINTMENTS.PUBLIC_CREATE;

      await apiClient.post(url, {
        full_name: fullName.trim(),
        phone: phone.trim(),
        service_id: serviceId,
        scheduled_date: scheduledDate,
        scheduled_time: scheduledTime,
        notes: notes.trim(),
      });

      setSubmitted(true);
      toast.success("Janji perawatan berhasil dibuat!");
    } catch (err: any) {
      toast.error(err?.message || "Gagal membuat janji perawatan.");
    } finally {
      setSubmitting(false);
    }
  };

  const resetForm = () => {
    setFullName("");
    setPhone("");
    setServiceId("");
    setScheduledDate(todayStr);
    setScheduledTime("10:00");
    setNotes("");
    setSubmitted(false);
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Calendar className="h-5 w-5 text-primary" />
            Buat Janji Perawatan
          </DialogTitle>
          <DialogDescription>
            Pilih layanan dan tanggal kunjungan Anda. Tim kami akan menyiapkan jadwal Anda.
          </DialogDescription>
        </DialogHeader>

        {submitted ? (
          <div className="py-6 text-center space-y-4">
            <CheckCircle2 className="h-12 w-12 text-green-600 mx-auto" />
            <div className="space-y-1">
              <h3 className="font-semibold text-lg">Janji Terjadwal!</h3>
              <p className="text-sm text-muted-foreground">
                Terima kasih, <strong>{fullName}</strong>. Janji Anda pada{" "}
                <strong>{scheduledDate}</strong> pukul <strong>{scheduledTime} WIB</strong> telah tercatat.
              </p>
            </div>
            <Button onClick={resetForm} className="w-full">
              Tutup
            </Button>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="booking-name">Nama Lengkap *</Label>
              <Input
                id="booking-name"
                placeholder="Nama lengkap Anda"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="booking-phone">No. HP / WhatsApp *</Label>
              <Input
                id="booking-phone"
                placeholder="08xxxxxxxxxx"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>Layanan Perawatan *</Label>
              <Select value={serviceId} onValueChange={setServiceId} disabled={servicesLoading}>
                <SelectTrigger>
                  <SelectValue placeholder={servicesLoading ? "Memuat layanan..." : "Pilih layanan"} />
                </SelectTrigger>
                <SelectContent>
                  {services.map((svc) => (
                    <SelectItem key={svc.id} value={svc.id}>
                      {svc.name} — Rp {Number(svc.base_price).toLocaleString("id-ID")}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label htmlFor="booking-date">Tanggal *</Label>
                <Input
                  id="booking-date"
                  type="date"
                  min={todayStr}
                  value={scheduledDate}
                  onChange={(e) => setScheduledDate(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="booking-time" className="flex items-center gap-1">
                  <Clock className="h-3.5 w-3.5" />
                  Jam *
                </Label>
                <Input
                  id="booking-time"
                  type="time"
                  value={scheduledTime}
                  onChange={(e) => setScheduledTime(e.target.value)}
                  required
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="booking-notes">Catatan (Opsional)</Label>
              <Textarea
                id="booking-notes"
                placeholder="Keluhan atau permintaan khusus..."
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                rows={2}
              />
            </div>

            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? (
                <>
                  <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  Mengirim...
                </>
              ) : (
                "Konfirmasi Janji"
              )}
            </Button>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
