import { useEffect, Suspense, lazy, useState } from "react";
import Lenis from "lenis";
import {
  HeroSection,
  AboutSection,
  ServicesSection,
  SkinQuizSection,
  PromotionsSection,
  GallerySection,
  TestimonialsSection,
  CtaSection,
  ContactSection,
  LandingHeader,
  LandingFooter,
  BookingModal,
  ScrollProgressBar,
  MagneticCursorOverlay,
} from "@/components/landing";
import { usePublicClinicInfo } from "@/hooks/usePublicClinicInfo";
import { useCmsHero } from "@/hooks/useCmsData";
import { useGoogleTag } from "@/hooks/useGoogleTag";
import { useDynamicFavicon } from "@/hooks/useDynamicFavicon";
import { useDynamicSEO } from "@/hooks/useDynamicSEO";
import { useDeviceCapability } from "@/hooks/useDeviceCapability";
import { getLandingMode } from "@/config/landingMode";
import type { BookingModalPrefill } from "@/types/landing";

const Full3DScene = lazy(() => import("@/components/landing/Full3DScene"));

export default function LandingPage() {
  const { data: clinicInfo } = usePublicClinicInfo();
  const { data: hero } = useCmsHero();
  const { trackEvent, trackBookingConversion } = useGoogleTag(hero);
  useDynamicFavicon(clinicInfo?.favicon_url);
  useDynamicSEO({
    title: clinicInfo?.clinic_name || "Shasi Beauty Care",
    description: clinicInfo?.address || "Selamat datang di klinik kecantikan kami.",
    image: clinicInfo?.logo_url,
    url: window.location.href,
  });
  const { supports3D } = useDeviceCapability();
  const configMode = getLandingMode();
  const mode = supports3D ? configMode : "2d";

  const [bookingOpen, setBookingOpen] = useState(false);
  const [bookingPrefill, setBookingPrefill] = useState<BookingModalPrefill | undefined>(undefined);

  const openBooking = (prefill?: BookingModalPrefill) => {
    trackEvent("open_booking_modal", {
      has_prefill_service: Boolean(prefill?.serviceId),
      has_promo_code: Boolean(prefill?.promoCode),
      from_quiz: Boolean(prefill?.quizSubmissionId),
    });
    setBookingPrefill(prefill);
    setBookingOpen(true);
  };

  useEffect(() => {
    const lenis = new Lenis({
      duration: 1.2,
      easing: (t) => Math.min(1, 1.001 - Math.pow(2, -10 * t)),
      orientation: "vertical",
      gestureOrientation: "vertical",
      smoothWheel: true,
      wheelMultiplier: 1,
      touchMultiplier: 2,
    });

    let rafId = 0;
    function raf(time: number) {
      lenis.raf(time);
      rafId = requestAnimationFrame(raf);
    }

    rafId = requestAnimationFrame(raf);

    return () => {
      cancelAnimationFrame(rafId);
      lenis.destroy();
    };
  }, []);

  return (
    <div className="min-h-screen relative bg-cream-100 text-burgundy-950 selection:bg-gold-500 selection:text-burgundy-950 overflow-x-hidden">
      <ScrollProgressBar />
      <MagneticCursorOverlay />

      {mode === "full3d" && (
        <Suspense fallback={null}>
          <Full3DScene />
        </Suspense>
      )}

      <LandingHeader onOpenBooking={() => openBooking()} />

      <main className={mode === "full3d" ? "relative z-10" : ""}>
        <HeroSection onOpenBooking={() => openBooking()} />
        <AboutSection />
        <SkinQuizSection
          onBookRecommendation={(prefill) => openBooking(prefill)}
        />
        <ServicesSection
          onSelectService={(serviceId) => openBooking({ serviceId })}
        />
        <PromotionsSection
          onClaimPromo={(promoCode) => openBooking({ promoCode })}
        />
        <GallerySection />
        <TestimonialsSection />
        <CtaSection onOpenBooking={() => openBooking()} />
        <ContactSection />
      </main>

      <LandingFooter />

      <BookingModal
        open={bookingOpen}
        prefill={bookingPrefill}
        onBookingSuccess={trackBookingConversion}
        onClose={() => setBookingOpen(false)}
      />
    </div>
  );
}
