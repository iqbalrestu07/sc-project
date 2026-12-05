import { Calendar, MessageCircle, Sparkles } from "lucide-react";
import { useCmsContact, useCmsCta } from "@/hooks/useCmsData";
import { buildWhatsAppUrl } from "@/lib/whatsapp";
import { trackEvent } from "@/lib/analytics";

interface CtaSectionProps {
  onOpenBooking: () => void;
}

export function CtaSection({ onOpenBooking }: CtaSectionProps) {
  const { data: cta } = useCmsCta();
  const { data: contact } = useCmsContact();
  const whatsappUrl = cta?.whatsapp_url || buildWhatsAppUrl(contact?.whatsapp_number);

  return (
    <section className="py-24 relative overflow-hidden bg-burgundy-mesh text-cream-100">
      <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 relative z-10 text-center">
        <div className="mb-8">
          <span className="inline-flex items-center justify-center w-20 h-20 rounded-full bg-gradient-to-br from-gold-300 to-gold-500 shadow-gold-glow">
            <Sparkles className="w-10 h-10 text-burgundy-950" />
          </span>
        </div>

        <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-cream-50 mb-5">
          {cta?.headline || "Siap Untuk Tampil Lebih Bercahaya?"}
        </h2>

        <p className="text-cream-200/80 text-base sm:text-lg mb-10 max-w-2xl mx-auto leading-relaxed">
          {cta?.subtext ||
            "Jadwalkan konsultasi Anda hari ini atau hubungi tim kami langsung melalui WhatsApp untuk mendapatkan rekomendasi perawatan terbaik."}
        </p>

        <div className="flex flex-col sm:flex-row gap-4 justify-center">
          <button
            type="button"
            data-magnetic
            onClick={onOpenBooking}
            className="inline-flex items-center justify-center gap-2 px-8 py-4 rounded-full bg-gradient-to-r from-gold-400 to-gold-500 hover:from-gold-300 hover:to-gold-400 text-burgundy-950 font-bold text-base shadow-gold-glow transition-all cursor-pointer"
          >
            <Calendar className="h-5 w-5" />
            <span>{cta?.cta_primary_text || "Buat Janji Sekarang"}</span>
          </button>

          <a
            href={whatsappUrl}
            target="_blank"
            rel="noopener noreferrer"
            data-magnetic
            onClick={() => trackEvent("whatsapp_click", { source: "bottom_cta" })}
            className="inline-flex items-center justify-center gap-2 px-8 py-4 rounded-full border border-gold-400/50 bg-burgundy-950/60 hover:bg-burgundy-900 text-cream-50 font-semibold text-base transition-all"
          >
            <MessageCircle className="h-5 w-5 text-emerald-300" />
            <span>{cta?.cta_secondary_text || "Chat via WhatsApp"}</span>
          </a>
        </div>
      </div>
    </section>
  );
}
