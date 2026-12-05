import { useEffect, useMemo, useState } from "react";
import { Check, Loader2, MessageCircle, X } from "lucide-react";
import { useCmsContact } from "@/hooks/useCmsData";
import {
  useAvailableSlots,
  useCreatePublicBooking,
  usePublicLandingOverview,
} from "@/hooks/usePublicLanding";
import { resolveWhatsAppNumber } from "@/lib/whatsapp";
import { trackEvent } from "@/lib/analytics";
import type { BookingModalPrefill, PublicBookingTicket } from "@/types/landing";

interface BookingModalProps {
  open: boolean;
  prefill?: BookingModalPrefill;
  onBookingSuccess?: (bookingCode: string, serviceName: string) => void;
  onClose: () => void;
}

function getDefaultTomorrowDate(): string {
  const d = new Date();
  d.setDate(d.getDate() + 1);
  return d.toISOString().split("T")[0];
}

export function BookingModal({ open, prefill, onBookingSuccess, onClose }: BookingModalProps) {
  const { data: overview } = usePublicLandingOverview();
  const { data: contact } = useCmsContact();
  const services = useMemo(() => overview?.services ?? [], [overview?.services]);

  const [serviceId, setServiceId] = useState("");
  const [preferredDate, setPreferredDate] = useState(getDefaultTomorrowDate);
  const [preferredTime, setPreferredTime] = useState("10:00");
  const [patientName, setPatientName] = useState("");
  const [patientPhone, setPatientPhone] = useState("");
  const [promoCode, setPromoCode] = useState("");
  const [notes, setNotes] = useState("");
  const [quizSubmissionId, setQuizSubmissionId] = useState<string | undefined>(undefined);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [ticket, setTicket] = useState<PublicBookingTicket | null>(null);

  const { data: slots, isLoading: slotsLoading } = useAvailableSlots(
    preferredDate,
    serviceId,
    open && Boolean(preferredDate)
  );
  const bookingMutation = useCreatePublicBooking();

  useEffect(() => {
    if (!open) return;
    setErrorMessage(null);
    setTicket(null);
    setPreferredDate(getDefaultTomorrowDate());

    if (prefill?.serviceId && services.some((s) => s.id === prefill.serviceId)) {
      setServiceId(prefill.serviceId);
    } else if (services.length > 0) {
      setServiceId((prev) => prev || services[0].id);
    }
    if (prefill?.promoCode !== undefined) {
      setPromoCode(prefill.promoCode);
    }
    if (prefill?.notes !== undefined) {
      setNotes(prefill.notes);
    }
    setQuizSubmissionId(prefill?.quizSubmissionId);
  }, [open, prefill, services]);

  useEffect(() => {
    if (!slots || slots.length === 0) return;
    const currentStillAvailable = slots.find((s) => s.time === preferredTime && s.available);
    if (!currentStillAvailable) {
      const firstOpen = slots.find((s) => s.available);
      if (firstOpen) setPreferredTime(firstOpen.time);
    }
  }, [slots, preferredTime]);

  if (!open) return null;

  const whatsappNumber = resolveWhatsAppNumber(contact?.whatsapp_number);
  const todayStr = new Date().toISOString().split("T")[0];

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);

    if (!serviceId) {
      setErrorMessage("Silakan pilih layanan perawatan terlebih dahulu.");
      return;
    }
    if (!preferredDate || !preferredTime || !patientName.trim() || !patientPhone.trim()) {
      setErrorMessage("Mohon lengkapi Tanggal, Sesi Waktu, Nama Lengkap, dan Nomor WhatsApp.");
      return;
    }

    try {
      const created = await bookingMutation.mutateAsync({
        service_id: serviceId,
        quiz_submission_id: quizSubmissionId || null,
        promo_code: promoCode.trim() ? promoCode.trim().toUpperCase() : null,
        patient_name: patientName.trim(),
        patient_phone: patientPhone.trim(),
        preferred_date: preferredDate,
        preferred_time: preferredTime,
        notes: notes.trim() || null,
      });
      setTicket(created);
      onBookingSuccess?.(created.booking_code, created.service_name);
    } catch (err: unknown) {
      const apiErr = err as { response?: { data?: { message?: string } }; message?: string };
      const msg =
        apiErr?.response?.data?.message ||
        apiErr?.message ||
        "Gagal membuat reservasi. Silakan periksa kembali data Anda.";
      setErrorMessage(msg);
    }
  };

  const resetAndClose = () => {
    setPatientName("");
    setPatientPhone("");
    setNotes("");
    setPromoCode("");
    setTicket(null);
    setErrorMessage(null);
    onClose();
  };

  const buildTicketWaUrl = (t: PublicBookingTicket) => {
    const text =
      `Halo Shasi Beauty Care, saya ingin konfirmasi reservasi online:\n` +
      `• Kode Booking: ${t.booking_code}\n` +
      `• Nama: ${t.patient_name}\n` +
      `• Layanan: ${t.service_name}\n` +
      `• Jadwal: ${t.preferred_date} pukul ${t.preferred_time} WIB\n` +
      (t.promo_code ? `• Kode Promo: ${t.promo_code}\n` : "") +
      (t.notes ? `• Catatan: ${t.notes}` : "");
    return `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(text)}`;
  };

  const fallbackWaUrl = `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(
    `Halo Shasi Beauty Care, saya ingin membuat janji perawatan:\n• Nama: ${
      patientName || "-"
    }\n• Tanggal: ${preferredDate} pukul ${preferredTime} WIB\n${
      notes ? `• Catatan: ${notes}` : ""
    }`
  )}`;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-burgundy-950/80 backdrop-blur-sm">
      <div className="bg-cream-50 border border-gold-500/40 rounded-3xl w-full max-w-xl shadow-2xl overflow-hidden max-h-[92vh] flex flex-col">
        {/* Header */}
        <div className="bg-burgundy-900 text-cream-50 px-6 py-5 flex items-center justify-between border-b border-gold-500/30">
          <div>
            <span className="text-[11px] uppercase tracking-widest text-gold-400 font-semibold">
              Reservasi Online
            </span>
            <h3 className="font-serif text-2xl font-semibold">Buat Janji Perawatan</h3>
          </div>
          <button
            type="button"
            onClick={resetAndClose}
            aria-label="Tutup Modal"
            className="w-9 h-9 rounded-full bg-burgundy-800 hover:bg-burgundy-700 text-cream-100 flex items-center justify-center cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Body */}
        {ticket ? (
          <div className="p-6 sm:p-8 text-center space-y-5 overflow-y-auto">
            <div className="w-16 h-16 rounded-full bg-emerald-100 text-emerald-700 flex items-center justify-center mx-auto">
              <Check className="w-8 h-8" />
            </div>
            <div>
              <span className="text-xs font-bold uppercase tracking-widest text-gold-700">
                Reservasi Terjadwal
              </span>
              <h4 className="font-serif text-3xl font-semibold text-burgundy-900 mt-1">
                Terima Kasih, {ticket.patient_name}!
              </h4>
              <p className="text-sm text-burgundy-950/75 mt-1">
                Janji temu Anda telah masuk ke sistem jadwal klinik kami.
              </p>
            </div>

            <div className="bg-cream-100 border border-cream-300 rounded-2xl p-4 text-left text-xs space-y-2">
              <div className="flex justify-between">
                <span className="text-burgundy-800/70">Kode Booking:</span>
                <strong className="font-mono text-burgundy-950">{ticket.booking_code}</strong>
              </div>
              <div className="flex justify-between gap-4">
                <span className="text-burgundy-800/70">Layanan:</span>
                <strong className="text-burgundy-950 text-right">{ticket.service_name}</strong>
              </div>
              <div className="flex justify-between">
                <span className="text-burgundy-800/70">Jadwal:</span>
                <strong className="text-burgundy-950">
                  {ticket.preferred_date} • {ticket.preferred_time} WIB
                </strong>
              </div>
              <div className="flex justify-between">
                <span className="text-burgundy-800/70">Voucher:</span>
                <strong className="text-emerald-700">
                  {ticket.promo_code ? `${ticket.promo_code} (Terpasang)` : "Tidak menggunakan kode"}
                </strong>
              </div>
            </div>

            <div className="flex flex-col sm:flex-row gap-3 pt-2">
              <a
                href={buildTicketWaUrl(ticket)}
                target="_blank"
                rel="noopener noreferrer"
                onClick={() =>
                  trackEvent("whatsapp_click", {
                    source: "booking_ticket",
                    booking_code: ticket.booking_code,
                  })
                }
                className="flex-1 py-3 px-4 rounded-xl bg-emerald-700 hover:bg-emerald-600 text-white font-semibold text-xs sm:text-sm transition-colors inline-flex items-center justify-center gap-2"
              >
                <MessageCircle className="w-4 h-4" />
                Kirim Konfirmasi ke WhatsApp
              </a>
              <button
                type="button"
                onClick={resetAndClose}
                className="py-3 px-5 rounded-xl border border-cream-300 hover:bg-cream-200 text-burgundy-900 font-semibold text-xs sm:text-sm cursor-pointer"
              >
                Selesai
              </button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="p-6 overflow-y-auto space-y-5">
            {services.length === 0 ? (
              <div className="p-4 rounded-2xl bg-amber-50 border border-amber-200 text-xs text-amber-900 space-y-3">
                <p>
                  Layanan online belum diaktifkan di sistem klinik. Anda tetap dapat langsung
                  membuat janji melalui WhatsApp resmi kami.
                </p>
                <a
                  href={fallbackWaUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-700 text-white font-semibold"
                >
                  <MessageCircle className="w-4 h-4" />
                  Buat Janji via WhatsApp
                </a>
              </div>
            ) : (
              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  1. Pilih Layanan Perawatan
                </label>
                <select
                  value={serviceId}
                  onChange={(e) => setServiceId(e.target.value)}
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-3 text-sm font-medium text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                >
                  {services.map((svc) => (
                    <option key={svc.id} value={svc.id}>
                      {svc.name} ({svc.duration_minutes} Menit)
                    </option>
                  ))}
                </select>
              </div>
            )}

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  2. Tanggal Kunjungan
                </label>
                <input
                  type="date"
                  min={todayStr}
                  value={preferredDate}
                  onChange={(e) => setPreferredDate(e.target.value)}
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-2.5 text-sm text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                />
              </div>

              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  3. Pilih Sesi Waktu
                </label>
                {slotsLoading ? (
                  <div className="flex items-center gap-2 text-xs text-burgundy-800/70 py-2">
                    <Loader2 className="w-4 h-4 animate-spin" />
                    Memuat jadwal...
                  </div>
                ) : (
                  <div className="grid grid-cols-3 gap-1.5">
                    {(slots && slots.length > 0
                      ? slots
                      : (
                          overview?.clinic_slots ?? [
                            "09:00",
                            "10:00",
                            "11:00",
                            "12:00",
                            "13:00",
                            "14:00",
                            "15:00",
                            "16:00",
                            "17:00",
                            "18:00",
                            "19:00",
                            "20:00",
                          ]
                        ).map((time) => ({
                          time,
                          label: `${time} WIB`,
                          available: true,
                        }))
                    ).map((slot) => {
                      const active = preferredTime === slot.time;
                      return (
                        <button
                          key={slot.time}
                          type="button"
                          disabled={!slot.available}
                          onClick={() => setPreferredTime(slot.time)}
                          className={`py-2 px-2 rounded-xl text-xs font-semibold border transition-colors ${
                            !slot.available
                              ? "border-cream-200 bg-cream-200/60 text-burgundy-950/35 line-through cursor-not-allowed"
                              : active
                              ? "border-burgundy-800 bg-burgundy-800 text-cream-50 cursor-pointer"
                              : "border-cream-300 bg-white text-burgundy-900 hover:border-burgundy-800 cursor-pointer"
                          }`}
                        >
                          {slot.label}
                        </button>
                      );
                    })}
                  </div>
                )}
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  Nama Lengkap *
                </label>
                <input
                  type="text"
                  value={patientName}
                  onChange={(e) => setPatientName(e.target.value)}
                  placeholder="Contoh: Rina Kartika"
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-2.5 text-sm text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                />
              </div>

              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  Nomor WhatsApp *
                </label>
                <input
                  type="tel"
                  value={patientPhone}
                  onChange={(e) => setPatientPhone(e.target.value)}
                  placeholder="0812xxxxxxxx"
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-2.5 text-sm text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  Kode Promo (Opsional)
                </label>
                <input
                  type="text"
                  value={promoCode}
                  onChange={(e) => setPromoCode(e.target.value.toUpperCase())}
                  placeholder="SHASI20"
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-2.5 text-sm font-mono uppercase text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                />
              </div>

              <div>
                <label className="block text-xs font-bold uppercase tracking-wider text-burgundy-800 mb-1.5">
                  Catatan / Hasil Quiz
                </label>
                <input
                  type="text"
                  value={notes}
                  onChange={(e) => setNotes(e.target.value)}
                  placeholder="Kulit sensitif, flek, dll."
                  className="w-full rounded-xl border border-cream-300 bg-white px-4 py-2.5 text-sm text-burgundy-950 focus:outline-none focus:border-burgundy-800"
                />
              </div>
            </div>

            {errorMessage && (
              <p className="text-xs font-semibold text-red-700 bg-red-50 border border-red-200 px-3.5 py-2.5 rounded-xl">
                {errorMessage}
              </p>
            )}

            <div className="flex flex-col sm:flex-row gap-3">
              <button
                type="submit"
                disabled={bookingMutation.isPending || services.length === 0}
                className="flex-1 py-3.5 px-4 rounded-xl bg-gradient-to-r from-burgundy-800 to-burgundy-900 hover:from-burgundy-700 hover:to-burgundy-800 disabled:opacity-50 text-gold-300 font-bold text-sm shadow-lg transition-all cursor-pointer flex items-center justify-center gap-2"
              >
                {bookingMutation.isPending && <Loader2 className="w-4 h-4 animate-spin" />}
                <span>Konfirmasi Jadwal Reservasi</span>
              </button>

              <a
                href={fallbackWaUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="py-3.5 px-4 rounded-xl border border-emerald-600/40 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 font-semibold text-xs sm:text-sm inline-flex items-center justify-center gap-2"
              >
                <MessageCircle className="w-4 h-4" />
                Chat WhatsApp
              </a>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
