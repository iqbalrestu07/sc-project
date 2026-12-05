import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { useCmsHero, useCmsTestimonials } from "@/hooks/useCmsData";
import { TiltCard } from "./TiltCard";

export function TestimonialsSection() {
  const { data: testimonials } = useCmsTestimonials();
  const { data: hero } = useCmsHero();

  const defaultTestimonials = [
    {
      id: "1",
      patient_name: "Anisa Nurhaliza",
      testimonial_text:
        "Hasil yang luar biasa! Stafnya profesional dan membuat saya merasa nyaman sepanjang proses perawatan. Wajah langsung terasa segar dan kenyal.",
      rating: 5,
      patient_photo_url: null,
      service_category: "Perawatan Wajah",
      location_label: "Klien Terverifikasi",
    },
    {
      id: "2",
      patient_name: "Dinda Rahmawati",
      testimonial_text:
        "Sudah 2 tahun saya datang ke sini dan kualitas pelayanannya selalu excellent. Dokternya komunikatif dan hasilnya sangat memuaskan!",
      rating: 5,
      patient_photo_url: null,
      service_category: "Perawatan Laser",
      location_label: "Member Setia",
    },
    {
      id: "3",
      patient_name: "Maya Permatasari",
      testimonial_text:
        "Klinik estetika terbaik di kota. Mereka benar-benar mengerti kebutuhan setiap klien dan memberikan hasil yang menakjubkan tanpa terasa berlebihan.",
      rating: 5,
      patient_photo_url: null,
      service_category: "Solusi Anti-Penuaan",
      location_label: "Klien Terverifikasi",
    },
  ];

  const displayTestimonials =
    testimonials && testimonials.length > 0 ? testimonials : defaultTestimonials;

  const googleRating = hero?.google_rating || "4.9 / 5.0";
  const googleCount = hero?.google_review_count || "Berdasarkan 167 ulasan Google Maps";

  const getInitials = (name: string) =>
    name
      .split(" ")
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() || "")
      .join("");

  return (
    <section
      id="testimonials"
      className="py-20 lg:py-24 bg-cream-200/50 border-t border-cream-300/70"
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex flex-col md:flex-row md:items-end justify-between mb-14 gap-6">
          <div>
            <span className="text-xs font-semibold uppercase tracking-[0.25em] text-gold-700 block mb-2">
              ✦ Testimoni Klien ✦
            </span>
            <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-burgundy-800">
              Apa Kata Klien Kami
            </h2>
            <p className="text-burgundy-950/75 text-sm sm:text-base mt-2 max-w-xl">
              Cerita nyata dari klien yang telah merasakan kenyamanan dan hasil perawatan di Shasi
              Beauty Care.
            </p>
          </div>

          <div className="inline-flex items-center gap-3.5 bg-cream-50 border border-cream-300 px-5 py-3.5 rounded-2xl shadow-sm self-start md:self-auto">
            <div className="w-10 h-10 rounded-full bg-burgundy-800 text-gold-400 flex items-center justify-center font-bold text-sm">
              G
            </div>
            <div>
              <div className="flex items-center gap-1.5">
                <span className="font-bold text-burgundy-950 text-sm">{googleRating}</span>
                <span className="text-gold-500 text-sm">★★★★★</span>
              </div>
              <p className="text-xs text-burgundy-800/75">{googleCount}</p>
            </div>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-7">
          {displayTestimonials.map((testimonial) => {
            const stars = testimonial.rating || 5;
            return (
              <TiltCard
                key={testimonial.id}
                maxTilt={6}
                hoverScale={1.01}
                className="bg-cream-50 border border-cream-300/90 rounded-3xl p-7 shadow-luxury flex flex-col justify-between"
              >
                <div>
                  <div className="flex items-center justify-between mb-5 gap-2">
                    <div className="flex text-gold-500 text-base tracking-wider">
                      {"★".repeat(Math.min(5, Math.max(1, stars)))}
                    </div>
                    <span className="px-3 py-1 rounded-full bg-burgundy-800/10 text-burgundy-800 text-[11px] font-semibold">
                      {testimonial.service_category || "Klien Klinik"}
                    </span>
                  </div>
                  <p className="text-burgundy-950/85 text-sm sm:text-base leading-relaxed italic">
                    &ldquo;{testimonial.testimonial_text}&rdquo;
                  </p>
                </div>

                <div className="mt-6 pt-5 border-t border-cream-200 flex items-center gap-3.5">
                  <Avatar className="w-11 h-11 border border-gold-500/40">
                    {testimonial.patient_photo_url && (
                      <AvatarImage
                        src={testimonial.patient_photo_url}
                        alt={testimonial.patient_name}
                      />
                    )}
                    <AvatarFallback className="bg-burgundy-800 text-gold-300 font-serif font-bold text-base">
                      {getInitials(testimonial.patient_name)}
                    </AvatarFallback>
                  </Avatar>
                  <div>
                    <h4 className="font-semibold text-sm text-burgundy-950">
                      {testimonial.patient_name}
                    </h4>
                    <p className="text-xs text-burgundy-700/75">
                      {testimonial.location_label || "Klien Terverifikasi"}
                    </p>
                  </div>
                </div>
              </TiltCard>
            );
          })}
        </div>
      </div>
    </section>
  );
}
