import { useEffect, useMemo, useState } from "react";
import { Clock, Copy, MessageCircle, Tag } from "lucide-react";
import { format } from "date-fns";
import { id as idLocale } from "date-fns/locale";
import { toast } from "sonner";
import { useCmsContact, useCmsPromotions } from "@/hooks/useCmsData";
import { usePublicLandingOverview } from "@/hooks/usePublicLanding";
import { buildWhatsAppUrl } from "@/lib/whatsapp";
import type { PromotionItem } from "@/types/landing";

interface PromotionsSectionProps {
  onClaimPromo: (promoCode?: string) => void;
}

function getCountdownParts(endsAtIso: string) {
  const target = new Date(endsAtIso).getTime();
  const diff = Math.max(0, target - Date.now());
  return {
    days: String(Math.floor(diff / (1000 * 60 * 60 * 24))).padStart(2, "0"),
    hours: String(Math.floor((diff / (1000 * 60 * 60)) % 24)).padStart(2, "0"),
    mins: String(Math.floor((diff / 1000 / 60) % 60)).padStart(2, "0"),
    secs: String(Math.floor((diff / 1000) % 60)).padStart(2, "0"),
  };
}

function formatDiscountBadge(promo: PromotionItem): { top: string; bottom: string } {
  if (promo.discount_type === "fixed_amount") {
    const thousands = Math.round(promo.discount_value / 1000);
    return { top: thousands > 0 ? `${thousands}K` : "PROMO", bottom: "HEMAT" };
  }
  return { top: `${Math.round(promo.discount_value)}%`, bottom: "OFF" };
}

export function PromotionsSection({ onClaimPromo }: PromotionsSectionProps) {
  const { data: overview } = usePublicLandingOverview();
  const { data: legacyCmsPromos } = useCmsPromotions();
  const { data: contact } = useCmsContact();
  const whatsappUrl = buildWhatsAppUrl(contact?.whatsapp_number);

  const promotions: PromotionItem[] = useMemo(() => {
    if (overview?.promotions && overview.promotions.length > 0) {
      return overview.promotions;
    }
    if (legacyCmsPromos && legacyCmsPromos.length > 0) {
      return legacyCmsPromos.map((p) => ({
        id: p.id,
        title: p.title,
        subtitle: "Penawaran Spesial Klinik",
        description: p.description,
        banner_image_url: p.banner_image_url,
        terms_conditions: p.terms_conditions,
        promo_code: "SHASI20",
        discount_type: "percentage",
        discount_value: 20,
        starts_at: p.start_date,
        ends_at: p.end_date,
        is_active: p.is_active,
      }));
    }
    return [];
  }, [overview?.promotions, legacyCmsPromos]);

  const featured = promotions[0] ?? null;
  const [, setTick] = useState(0);

  useEffect(() => {
    if (!featured) return;
    const timer = window.setInterval(() => setTick((t) => t + 1), 1000);
    return () => window.clearInterval(timer);
  }, [featured]);

  const handleCopyCode = async (code: string) => {
    try {
      await navigator.clipboard.writeText(code);
      toast.success(`Kode voucher "${code}" berhasil disalin!`);
    } catch {
      toast.info(`Gunakan kode voucher: ${code}`);
    }
  };

  if (!featured) {
    return (
      <section id="promotions" className="py-20 bg-cream-100">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <span className="inline-flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.25em] text-gold-700">
            <Tag className="w-3.5 h-3.5" />
            Promosi &amp; Penawaran
          </span>
          <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-burgundy-800 mt-3 mb-4">
            Promo Spesial Shasi
          </h2>
          <p className="text-burgundy-950/70 max-w-xl mx-auto text-sm sm:text-base mb-6">
            Saat ini belum ada promo aktif. Hubungi tim kami via WhatsApp untuk info paket
            perawatan terbaru.
          </p>
          <a
            href={whatsappUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-2 px-6 py-3 rounded-full bg-burgundy-800 text-gold-300 text-sm font-semibold hover:bg-burgundy-700 transition-colors"
          >
            <MessageCircle className="w-4 h-4" />
            Tanya Promo via WhatsApp
          </a>
        </div>
      </section>
    );
  }

  const countdown = getCountdownParts(featured.ends_at);
  const badge = formatDiscountBadge(featured);
  const others = promotions.slice(1);

  return (
    <section id="promotions" className="py-20 lg:py-24 bg-cream-100">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-8">
        {/* Featured Promo Banner */}
        <div className="bg-burgundy-mesh text-cream-100 rounded-3xl p-6 sm:p-10 lg:p-12 shadow-luxury border border-gold-500/35">
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
            {/* Left Visual Emblem */}
            <div className="lg:col-span-4 flex flex-col items-center justify-center text-center bg-burgundy-950/75 border border-gold-500/30 rounded-2xl p-8">
              <span className="px-3 py-1 rounded-full bg-red-600/90 text-white text-[11px] font-bold uppercase tracking-wider mb-4">
                Penawaran Spesial
              </span>
              {featured.banner_image_url ? (
                <img
                  src={featured.banner_image_url}
                  alt={featured.title}
                  className="w-full h-36 object-cover rounded-xl mb-4 border border-gold-500/30"
                />
              ) : (
                <div className="w-24 h-24 rounded-full bg-gradient-to-br from-gold-300 to-gold-600 text-burgundy-950 flex flex-col items-center justify-center shadow-gold-glow">
                  <span className="font-serif text-3xl font-bold leading-none">{badge.top}</span>
                  <span className="text-[10px] font-extrabold uppercase tracking-wider mt-0.5">
                    {badge.bottom}
                  </span>
                </div>
              )}
              <p className="font-serif text-xl text-gold-300 mt-4">{featured.title}</p>
              {featured.subtitle && (
                <p className="text-xs text-cream-200/70 mt-1">{featured.subtitle}</p>
              )}
            </div>

            {/* Center Copy & Live Countdown */}
            <div className="lg:col-span-5 space-y-4">
              <div className="inline-flex items-center gap-2 text-xs text-gold-300 font-medium">
                <Clock className="w-4 h-4" />
                <span>
                  Periode:{" "}
                  {format(new Date(featured.starts_at), "d MMM", { locale: idLocale })} –{" "}
                  {format(new Date(featured.ends_at), "d MMM yyyy", { locale: idLocale })}
                </span>
              </div>

              <h2 className="font-serif text-2xl sm:text-4xl font-semibold text-cream-50 leading-snug">
                {featured.title}
              </h2>

              {featured.description && (
                <p className="text-cream-200/80 text-sm leading-relaxed">{featured.description}</p>
              )}

              {featured.terms_conditions && (
                <p className="text-xs text-cream-200/65 italic">{featured.terms_conditions}</p>
              )}

              {/* Live Countdown */}
              <div className="pt-1">
                <p className="text-[11px] uppercase tracking-wider text-cream-200/60 mb-2">
                  Berakhir dalam:
                </p>
                <div className="grid grid-cols-4 gap-2.5 max-w-xs">
                  {[
                    { val: countdown.days, label: "Hari" },
                    { val: countdown.hours, label: "Jam" },
                    { val: countdown.mins, label: "Menit" },
                    { val: countdown.secs, label: "Detik" },
                  ].map((item) => (
                    <div
                      key={item.label}
                      className="bg-burgundy-950/90 border border-gold-500/25 rounded-xl py-2.5 text-center"
                    >
                      <span className="font-serif text-xl sm:text-2xl font-bold text-gold-400 block leading-none">
                        {item.val}
                      </span>
                      <span className="text-[10px] text-cream-200/70 uppercase">{item.label}</span>
                    </div>
                  ))}
                </div>
              </div>
            </div>

            {/* Right Action Box */}
            <div className="lg:col-span-3 flex flex-col gap-3 bg-burgundy-950/55 border border-gold-500/25 rounded-2xl p-5">
              <label className="text-[11px] uppercase tracking-wider text-cream-200/70 text-center">
                Kode Voucher Promo
              </label>
              <div className="flex items-center justify-between bg-burgundy-950 border border-dashed border-gold-400/60 rounded-xl px-4 py-2.5">
                <span className="font-mono font-bold text-gold-400 tracking-widest text-sm">
                  {featured.promo_code}
                </span>
                <button
                  type="button"
                  onClick={() => handleCopyCode(featured.promo_code)}
                  className="inline-flex items-center gap-1 text-xs font-semibold text-cream-100 hover:text-gold-300 underline cursor-pointer"
                >
                  <Copy className="w-3.5 h-3.5" />
                  Salin
                </button>
              </div>

              <button
                type="button"
                data-magnetic
                onClick={() => onClaimPromo(featured.promo_code)}
                className="mt-2 w-full py-3.5 px-5 rounded-xl bg-gradient-to-r from-gold-400 to-gold-500 hover:from-gold-300 hover:to-gold-400 text-burgundy-950 font-bold text-sm shadow-gold-glow transition-all cursor-pointer"
              >
                Klaim &amp; Buat Janji
              </button>
              <p className="text-[11px] text-center text-cream-200/60">
                Otomatis terpasang pada formulir reservasi
              </p>
            </div>
          </div>
        </div>

        {/* Secondary Active Promos */}
        {others.length > 0 && (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {others.map((promo) => {
              const pBadge = formatDiscountBadge(promo);
              return (
                <div
                  key={promo.id}
                  className="bg-cream-50 border border-cream-300 rounded-3xl p-6 shadow-luxury flex flex-col justify-between gap-4"
                >
                  <div>
                    <div className="flex items-center justify-between gap-2 mb-3">
                      <span className="px-3 py-1 rounded-full bg-burgundy-800 text-gold-300 text-xs font-bold">
                        {pBadge.top} {pBadge.bottom}
                      </span>
                      <span className="font-mono text-xs font-bold text-burgundy-900 bg-cream-200 px-2.5 py-1 rounded-lg">
                        {promo.promo_code}
                      </span>
                    </div>
                    <h3 className="font-serif text-2xl font-semibold text-burgundy-900">
                      {promo.title}
                    </h3>
                    {promo.description && (
                      <p className="text-sm text-burgundy-950/75 mt-2 leading-relaxed">
                        {promo.description}
                      </p>
                    )}
                  </div>

                  <button
                    type="button"
                    onClick={() => onClaimPromo(promo.promo_code)}
                    className="w-full py-2.5 px-4 rounded-xl bg-burgundy-800 hover:bg-burgundy-700 text-gold-300 text-xs font-semibold transition-colors cursor-pointer"
                  >
                    Klaim Promo {promo.promo_code} →
                  </button>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </section>
  );
}
