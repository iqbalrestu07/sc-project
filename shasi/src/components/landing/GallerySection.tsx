import { motion } from "framer-motion";
import { Sparkles } from "lucide-react";
import { useCmsGallery } from "@/hooks/useCmsData";
import { BeforeAfterSlider } from "./BeforeAfterSlider";

export function GallerySection() {
  const { data: gallery } = useCmsGallery();

  if (!gallery || gallery.length === 0) {
    return null;
  }

  return (
    <section id="gallery" className="py-20 bg-cream-100 border-t border-cream-300/60">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <motion.div
          initial={{ opacity: 0, y: 24 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-80px" }}
          transition={{ duration: 0.7 }}
          className="text-center max-w-2xl mx-auto mb-14"
        >
          <span className="text-xs font-semibold uppercase tracking-[0.25em] text-gold-700 block mb-2">
            ✦ Hasil Nyata ✦
          </span>
          <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-burgundy-800">
            Galeri Sebelum &amp; Sesudah
          </h2>
          <p className="text-burgundy-950/75 text-sm sm:text-base mt-2">
            Geser pembanding pada setiap foto untuk melihat transformasi perawatan klien kami.
          </p>
        </motion.div>

        <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-7">
          {gallery.map((item) => (
            <div
              key={item.id}
              className="bg-cream-50 border border-cream-300/90 rounded-3xl p-4 shadow-luxury flex flex-col justify-between"
            >
              <BeforeAfterSlider
                beforeImageUrl={item.before_image_url}
                afterImageUrl={item.after_image_url}
                beforeLabel="Sebelum"
                afterLabel="Sesudah"
                caption={item.caption}
                heightClassName="h-60"
              />
              {item.caption && (
                <div className="pt-4 px-2 pb-1 text-center">
                  <Sparkles className="w-4 h-4 mx-auto mb-1.5 text-gold-600 opacity-75" />
                  <p className="text-sm italic text-burgundy-900/80 leading-relaxed">
                    &ldquo;{item.caption}&rdquo;
                  </p>
                </div>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
