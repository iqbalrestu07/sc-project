import { lazy, Suspense, useRef, useState } from "react";
import { Calendar, Lightbulb, MessageCircle } from "lucide-react";
import { motion, useScroll } from "framer-motion";
import { useCmsContact, useCmsHero } from "@/hooks/useCmsData";
import { usePublicClinicInfo } from "@/hooks/usePublicClinicInfo";
import { buildWhatsAppUrl } from "@/lib/whatsapp";
import { trackEvent } from "@/lib/analytics";
import { useDeviceCapability } from "@/hooks/useDeviceCapability";
import { getLandingMode } from "@/config/landingMode";
import { Magnetic } from "@/components/ui/Magnetic";
import type { ShasiLogoPreset } from "./ShasiLogo3D";

const Hero3DScene = lazy(() => import("./Hero3DScene"));

interface HeroSectionProps {
  onOpenBooking: () => void;
}

const LOGO_MODES: readonly ShasiLogoPreset[] = ["brand", "royal", "crystal"];

export function HeroSection({ onOpenBooking }: HeroSectionProps) {
  const { data: hero } = useCmsHero();
  const { data: contact } = useCmsContact();
  const { data: clinicInfo } = usePublicClinicInfo();
  const [logoMode, setLogoMode] = useState<ShasiLogoPreset>("brand");

  const handleCycleLogoMode = () => {
    setLogoMode((prev) => LOGO_MODES[(LOGO_MODES.indexOf(prev) + 1) % LOGO_MODES.length]);
  };

  const brandName = clinicInfo?.clinic_name || "Shasi Beauty Care";
  const whatsappUrl = hero?.whatsapp_url || buildWhatsAppUrl(contact?.whatsapp_number);

  const ref = useRef<HTMLElement>(null);
  const { supports3D } = useDeviceCapability();
  const configMode = getLandingMode();
  const showInternal3D = supports3D && configMode !== "full3d";
  const showEmblem = configMode !== "2d" || supports3D;

  const { scrollYProgress } = useScroll({
    target: ref,
    offset: ["start start", "end start"],
  });

  const scrollProgressRef = useRef<() => number>(() => 0);
  scrollProgressRef.current = () => scrollYProgress.get();

  const trustMetrics =
    hero?.trust_metrics && hero.trust_metrics.length > 0
      ? hero.trust_metrics
      : [
          { value: "4.9★", label: "167+ Ulasan Google" },
          { value: "1.000+", label: "Klien Puas Terlayani" },
          { value: "100%", label: "Dokter & Terapis Resmi" },
        ];

  return (
    <section
      ref={ref}
      id="hero-section"
      className="relative min-h-screen bg-hero-obsidian text-cream-100 pt-28 pb-16 lg:pt-32 lg:pb-20 flex items-center overflow-hidden"
    >
      {/* Optional CMS background image overlay */}
      {hero?.background_image_url && (
        <div
          className="absolute inset-0 bg-cover bg-center bg-no-repeat opacity-25 pointer-events-none"
          style={{ backgroundImage: `url(${hero.background_image_url})` }}
        />
      )}

      {/* Interactive 3D Shasi Emblem Canvas (lazy loaded) */}
      {showInternal3D && (
        <div className="absolute inset-0 z-0">
          <Suspense fallback={null}>
            <Hero3DScene
              scrollProgress={() => scrollProgressRef.current()}
              showCrystal={showEmblem}
              logoMode={logoMode}
              onCycleMode={handleCycleLogoMode}
            />
          </Suspense>
        </div>
      )}

      {/* Ambient Vignette for Text Legibility */}
      <div className="pointer-events-none absolute inset-0 bg-gradient-to-r from-burgundy-950/92 via-burgundy-950/60 to-transparent z-[1]" />

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 relative z-10 w-full pointer-events-none">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-center">
          {/* Left Column: Editorial Headline & CTAs */}
          <motion.div
            initial={{ opacity: 0, y: 24 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.75, ease: "easeOut" }}
            className="lg:col-span-7 text-center lg:text-left pointer-events-auto"
          >
            <div className="inline-flex items-center gap-2.5 px-4 py-1.5 rounded-full bg-burgundy-950/75 backdrop-blur-md border border-gold-400/40 text-gold-300 text-xs font-medium tracking-wider uppercase mb-6">
              <span className="w-2 h-2 rounded-full bg-gold-400 animate-ping" />
              Klinik Estetika &amp; Perawatan Kulit
            </div>

            <h1 className="font-serif text-4xl sm:text-6xl lg:text-[66px] font-semibold leading-[1.06] tracking-tight text-cream-50">
              {hero?.tagline ? (
                hero.tagline
              ) : (
                <>
                  Keindahan Alami, <br className="hidden sm:inline" />
                  <span className="italic text-gold-400 font-normal">Sentuhan Profesional</span>
                </>
              )}
            </h1>

            <p className="mt-6 text-cream-200/85 text-base sm:text-lg leading-relaxed max-w-xl mx-auto lg:mx-0 font-light">
              {hero?.description || (
                <>
                  Rasakan perpaduan ilmu dermatologi estetika modern dan perawatan berpresisi tinggi yang
                  dipersonalisasi khusus untuk karakter kulit Anda di{" "}
                  <strong className="font-medium text-cream-50">{brandName}</strong>.
                </>
              )}
            </p>

            {/* Primary, Quiz & WhatsApp CTAs */}
            <div className="mt-9 flex flex-wrap items-center justify-center lg:justify-start gap-3.5">
              <Magnetic>
                <button
                  type="button"
                  data-magnetic
                  onClick={onOpenBooking}
                  className="pulse-gold w-full sm:w-auto px-7 py-4 rounded-full bg-gradient-to-r from-gold-400 to-gold-500 hover:from-gold-300 hover:to-gold-400 text-burgundy-950 font-bold text-sm sm:text-base shadow-gold-glow transition-all flex items-center justify-center gap-2.5 cursor-pointer"
                >
                  <Calendar className="w-5 h-5" />
                  <span>{hero?.cta_primary_text || "Buat Janji Sekarang"}</span>
                </button>
              </Magnetic>

              <Magnetic>
                <a
                  href="#analisis-kulit"
                  data-magnetic
                  className="w-full sm:w-auto px-6 py-4 rounded-full bg-burgundy-950/65 hover:bg-burgundy-900 backdrop-blur-md border border-gold-400/50 text-cream-50 font-medium text-sm sm:text-base transition-all flex items-center justify-center gap-2"
                >
                  <Lightbulb className="w-5 h-5 text-gold-400" />
                  <span>Cek Kebutuhan Kulit</span>
                </a>
              </Magnetic>

              <Magnetic>
                <a
                  href={whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  data-magnetic
                  onClick={() => trackEvent("whatsapp_click", { source: "hero_cta" })}
                  className="w-full sm:w-auto px-6 py-4 rounded-full bg-emerald-950/50 hover:bg-emerald-900/70 backdrop-blur-md border border-emerald-400/40 text-emerald-100 font-medium text-sm sm:text-base transition-all flex items-center justify-center gap-2"
                >
                  <MessageCircle className="w-5 h-5 text-emerald-300" />
                  <span>{hero?.cta_secondary_text || "Chat via WhatsApp"}</span>
                </a>
              </Magnetic>
            </div>

            {/* Trust Metrics Bar */}
            <div className="mt-12 pt-7 border-t border-gold-500/25 grid grid-cols-3 gap-4 max-w-lg mx-auto lg:mx-0">
              {trustMetrics.map((metric) => (
                <div key={metric.label}>
                  <p className="font-serif text-2xl sm:text-3xl font-bold text-gold-400">
                    {metric.value}
                  </p>
                  <p className="text-[11px] sm:text-xs text-cream-200/75 mt-0.5">{metric.label}</p>
                </div>
              ))}
            </div>
          </motion.div>

          {/* Right Column: Visual breathing room for the 3D Shasi Emblem */}
          <div className="lg:col-span-5 min-h-[260px] sm:min-h-[360px]" aria-hidden="true" />
        </div>
      </div>
    </section>
  );
}
