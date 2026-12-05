import { motion } from "framer-motion";
import { Eye, Target } from "lucide-react";
import { useCmsAbout, useCmsGallery } from "@/hooks/useCmsData";
import { BeforeAfterSlider } from "./BeforeAfterSlider";

export function AboutSection() {
  const { data: about } = useCmsAbout();
  const { data: gallery } = useCmsGallery();

  const featuredGallery = gallery && gallery.length > 0 ? gallery[0] : null;

  const defaultPillars = [
    {
      title: "Tim Ahli Bersertifikat",
      desc: "Prosedur diawasi tenaga medis berpengalaman.",
    },
    {
      title: "Teknologi Modern",
      desc: "Perangkat laser & facial generasi terbaru.",
    },
    {
      title: "Rencana Personal",
      desc: "Disesuaikan jenis kulit & target hasil Anda.",
    },
    {
      title: "Ruang Privat & Higienis",
      desc: "Suasana tenang untuk relaksasi maksimal.",
    },
  ];

  const pillars =
    about?.why_choose_us && about.why_choose_us.length > 0
      ? about.why_choose_us.slice(0, 4).map((text, idx) => ({
          title: text,
          desc: defaultPillars[idx]?.desc || "Standar pelayanan estetika klinis terbaik.",
        }))
      : defaultPillars;

  return (
    <section id="about" className="py-20 lg:py-28 bg-cream-100 relative">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <motion.div
          initial={{ opacity: 0, y: 24 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-80px" }}
          transition={{ duration: 0.7, ease: "easeOut" }}
          className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-center"
        >
          {/* Left Editorial Story + Pillars */}
          <div className="lg:col-span-6 space-y-5">
            <span className="text-xs font-semibold uppercase tracking-[0.25em] text-gold-700 block">
              ✦ Tentang Shasi Beauty Care ✦
            </span>
            <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-burgundy-800 leading-tight">
              {about?.title || "Presisi Klinis dalam Balutan Kenyamanan Eksklusif"}
            </h2>
            <p className="text-burgundy-950/80 text-base leading-relaxed">
              {about?.introduction ||
                "Setiap kulit memiliki cerita dan kebutuhan yang unik. Di Shasi Beauty Care, tim dokter dan terapis bersertifikat kami memadukan analisis kulit mendalam dengan teknologi estetika terkini untuk hasil yang tampak alami dan tahan lama."}
            </p>

            {/* Pillar Cards */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 pt-2">
              {pillars.map((pillar, idx) => (
                <div
                  key={pillar.title}
                  className="flex items-start gap-3 bg-cream-50 p-3.5 rounded-2xl border border-cream-300/80"
                >
                  <div className="w-8 h-8 rounded-xl bg-burgundy-800 text-gold-400 flex items-center justify-center shrink-0 font-bold text-xs">
                    {String(idx + 1).padStart(2, "0")}
                  </div>
                  <div>
                    <h4 className="font-semibold text-sm text-burgundy-950">{pillar.title}</h4>
                    <p className="text-xs text-burgundy-800/75 mt-0.5">{pillar.desc}</p>
                  </div>
                </div>
              ))}
            </div>

            {/* Compact Vision & Mission if configured in CMS */}
            {(about?.vision || about?.mission) && (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 pt-2">
                {about.vision && (
                  <div className="p-4 rounded-2xl bg-cream-50 border border-gold-500/25">
                    <div className="flex items-center gap-2 text-burgundy-800 font-semibold text-xs uppercase tracking-wider mb-1.5">
                      <Eye className="w-4 h-4 text-gold-600" />
                      <span>Visi Kami</span>
                    </div>
                    <p className="text-xs text-burgundy-950/75 leading-relaxed">{about.vision}</p>
                  </div>
                )}
                {about.mission && (
                  <div className="p-4 rounded-2xl bg-cream-50 border border-gold-500/25">
                    <div className="flex items-center gap-2 text-burgundy-800 font-semibold text-xs uppercase tracking-wider mb-1.5">
                      <Target className="w-4 h-4 text-gold-600" />
                      <span>Misi Kami</span>
                    </div>
                    <p className="text-xs text-burgundy-950/75 leading-relaxed">{about.mission}</p>
                  </div>
                )}
              </div>
            )}
          </div>

          {/* Right Interactive Before & After Comparison Slider */}
          <div className="lg:col-span-6">
            <div className="bg-cream-50 border border-cream-300 rounded-3xl p-5 sm:p-6 shadow-luxury">
              <div className="flex items-center justify-between mb-4 gap-3">
                <div>
                  <span className="text-[11px] font-bold uppercase tracking-wider text-gold-700">
                    Simulasi &amp; Hasil Perawatan
                  </span>
                  <h3 className="font-serif text-2xl font-semibold text-burgundy-900">
                    {featuredGallery?.caption || "Laser Rejuvenation & Glow"}
                  </h3>
                </div>
                <span className="text-xs text-burgundy-800/70 bg-cream-200 px-3 py-1 rounded-full font-medium shrink-0">
                  ↔ Geser Pembanding
                </span>
              </div>

              <BeforeAfterSlider
                beforeImageUrl={featuredGallery?.before_image_url}
                afterImageUrl={featuredGallery?.after_image_url}
                beforeLabel="SEBELUM PERAWATAN"
                afterLabel="SESUDAH PERAWATAN"
                caption={featuredGallery?.caption}
              />
            </div>
          </div>
        </motion.div>
      </div>
    </section>
  );
}
