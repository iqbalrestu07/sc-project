import { useMemo, useState } from "react";
import { Clock, Droplets, Sparkles, Sun, Zap } from "lucide-react";
import { motion } from "framer-motion";
import { useCmsServicesOverview } from "@/hooks/useCmsData";
import { usePublicLandingOverview } from "@/hooks/usePublicLanding";
import { TiltCard } from "./TiltCard";
import type { PublicLandingService } from "@/types/landing";

interface ServicesSectionProps {
  onSelectService: (serviceId?: string) => void;
}

const CATEGORY_LABELS: Record<string, string> = {
  all: "Semua",
  wajah_kulit: "Perawatan Wajah",
  laser_anti_aging: "Laser & Anti-Aging",
  pembentukan_tubuh: "Tubuh & Wellness",
  perawatan_kaki: "Perawatan Kaki",
};

const FALLBACK_SERVICES: PublicLandingService[] = [
  {
    id: "",
    name: "Perawatan Wajah",
    subtitle: "Signature Deep Cleansing & Glow",
    landing_category: "wajah_kulit",
    duration_minutes: 60,
    description:
      "Peremajaan kulit dengan perawatan wajah canggih yang disesuaikan dengan jenis kulit Anda untuk kelembapan dan kilau alami.",
    is_featured: true,
    sort_order: 1,
  },
  {
    id: "",
    name: "Perawatan Laser",
    subtitle: "Laser Rejuvenation & Hair Removal",
    landing_category: "laser_anti_aging",
    duration_minutes: 45,
    description:
      "Teknologi laser terkini untuk hair removal, peremajaan kulit, penyamaran noda hitam, dan mengecilkan pori-pori.",
    is_featured: true,
    sort_order: 2,
  },
  {
    id: "",
    name: "Pembentukan Tubuh",
    subtitle: "Non-Invasive Body Contouring",
    landing_category: "pembentukan_tubuh",
    duration_minutes: 60,
    description:
      "Dapatkan bentuk tubuh ideal dan lebih kencang dengan perawatan body contouring non-invasif yang nyaman.",
    is_featured: false,
    sort_order: 3,
  },
  {
    id: "",
    name: "Solusi Anti-Penuaan",
    subtitle: "Skin Lifting & Collagen Boost",
    landing_category: "laser_anti_aging",
    duration_minutes: 75,
    description:
      "Kembalikan masa muda dan kekencangan kulit wajah dengan perawatan anti-aging komprehensif dan stimulasi kolagen.",
    is_featured: false,
    sort_order: 4,
  },
  {
    id: "",
    name: "Perawatan Kulit",
    subtitle: "Medical-Grade Skin Therapy",
    landing_category: "wajah_kulit",
    duration_minutes: 50,
    description:
      "Produk skincare medical-grade dan perawatan intensif untuk hidrasi mendalam dan hasil sehat yang tahan lama.",
    is_featured: false,
    sort_order: 5,
  },
  {
    id: "",
    name: "Peningkatan Kecantikan",
    subtitle: "Natural Radiance Enhancement",
    landing_category: "wajah_kulit",
    duration_minutes: 45,
    description:
      "Peningkatan estetika halus yang menonjolkan kecantikan alami dan meningkatkan rasa percaya diri Anda.",
    is_featured: false,
    sort_order: 6,
  },
];

function renderCategoryIcon(category?: string | null) {
  switch (category) {
    case "laser_anti_aging":
      return <Zap className="w-7 h-7 text-gold-400" />;
    case "pembentukan_tubuh":
      return <Sun className="w-7 h-7 text-gold-400" />;
    case "wajah_kulit":
      return <Droplets className="w-7 h-7 text-gold-400" />;
    default:
      return <Sparkles className="w-7 h-7 text-gold-400" />;
  }
}

export function ServicesSection({ onSelectService }: ServicesSectionProps) {
  const [activeFilter, setActiveFilter] = useState<string>("all");
  const { data: overview } = usePublicLandingOverview();
  const { data: cmsServices } = useCmsServicesOverview();

  const services: PublicLandingService[] = useMemo(() => {
    if (overview?.services && overview.services.length > 0) {
      return overview.services;
    }
    if (cmsServices && cmsServices.length > 0) {
      return cmsServices.map((item, idx) => ({
        id: item.id,
        name: item.name,
        subtitle: "Perawatan Estetika Pilihan",
        landing_category: "wajah_kulit",
        description: item.short_description,
        duration_minutes: 60,
        is_featured: idx < 2,
        sort_order: item.display_order ?? idx,
      }));
    }
    return FALLBACK_SERVICES;
  }, [overview?.services, cmsServices]);

  const filterKeys = useMemo(() => {
    const keys = new Set<string>(["all"]);
    services.forEach((svc) => {
      if (svc.landing_category) {
        keys.add(svc.landing_category);
      }
    });
    return Array.from(keys);
  }, [services]);

  const filtered = useMemo(() => {
    if (activeFilter === "all") return services;
    return services.filter((s) => s.landing_category === activeFilter);
  }, [services, activeFilter]);

  return (
    <section
      id="services"
      className="py-20 lg:py-28 bg-cream-200/65 border-t border-cream-300/70"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header & Category Filters */}
        <motion.div
          initial={{ opacity: 0, y: 24 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-80px" }}
          transition={{ duration: 0.7 }}
          className="flex flex-col lg:flex-row lg:items-end justify-between gap-6 mb-12"
        >
          <div>
            <span className="text-xs font-semibold uppercase tracking-[0.25em] text-gold-700 block mb-2">
              ✦ Layanan Unggulan ✦
            </span>
            <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-burgundy-800">
              Perawatan Estetika Premium
            </h2>
            <p className="text-burgundy-950/75 text-sm sm:text-base mt-2 max-w-xl">
              Jelajahi rangkaian perawatan profesional kami berdasarkan kebutuhan kulit Anda, dan
              jadwalkan sesi konsultasi dalam satu klik.
            </p>
          </div>

          {/* Category Filter Tabs */}
          <div className="flex items-center gap-2 overflow-x-auto pb-1">
            {filterKeys.map((key) => {
              const isActive = activeFilter === key;
              const label =
                CATEGORY_LABELS[key] ||
                key.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
              return (
                <button
                  key={key}
                  type="button"
                  onClick={() => setActiveFilter(key)}
                  className={`px-5 py-2.5 rounded-full text-xs sm:text-sm transition-all whitespace-nowrap cursor-pointer ${
                    isActive
                      ? "font-semibold bg-burgundy-800 text-cream-50 shadow-sm"
                      : "font-medium bg-cream-50 text-burgundy-900 hover:bg-burgundy-800/10 border border-cream-300"
                  }`}
                >
                  {label}
                  {key === "all" ? ` (${services.length})` : ""}
                </button>
              );
            })}
          </div>
        </motion.div>

        {/* Service Cards Grid (NO price displayed) */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-7">
          {filtered.map((service, idx) => (
            <TiltCard
              key={service.id || `${service.name}-${idx}`}
              maxTilt={8}
              hoverScale={1.02}
              className="bg-cream-50 border border-cream-300/90 rounded-3xl overflow-hidden shadow-luxury flex flex-col justify-between group"
            >
              <div>
                <div className="bg-burgundy-mesh px-6 py-7 border-b border-gold-500/25">
                  <div className="flex items-center justify-between">
                    <div className="w-12 h-12 rounded-2xl bg-burgundy-950/75 border border-gold-400/40 flex items-center justify-center group-hover:scale-105 transition-transform">
                      {renderCategoryIcon(service.landing_category)}
                    </div>
                    <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-burgundy-950/80 border border-gold-500/30 text-gold-300 text-xs font-medium">
                      <Clock className="w-3.5 h-3.5" />
                      {service.duration_minutes || 60} Menit
                    </span>
                  </div>
                  <p className="text-[11px] uppercase tracking-[0.2em] text-gold-300/80 mt-5">
                    {service.subtitle || service.category_name || "Estetika Profesional"}
                  </p>
                  <h3 className="font-serif text-2xl sm:text-3xl font-semibold text-cream-50 mt-0.5">
                    {service.name}
                  </h3>
                </div>

                <div className="p-6">
                  <p className="text-sm text-burgundy-950/75 leading-relaxed">
                    {service.description ||
                      "Perawatan estetika modern yang disesuaikan dengan kondisi dan kebutuhan kulit Anda."}
                  </p>
                </div>
              </div>

              <div className="px-6 pb-6 pt-3 border-t border-cream-200/80 flex items-center justify-between gap-3">
                <span className="text-xs font-medium text-burgundy-800/75">
                  Konsultasi &amp; Tindakan Personal
                </span>
                <button
                  type="button"
                  onClick={() => onSelectService(service.id || undefined)}
                  className="px-4 py-2.5 rounded-xl bg-burgundy-800 hover:bg-burgundy-700 text-gold-300 text-xs font-semibold transition-colors cursor-pointer shrink-0"
                >
                  Pilih Layanan →
                </button>
              </div>
            </TiltCard>
          ))}
        </div>
      </div>
    </section>
  );
}
