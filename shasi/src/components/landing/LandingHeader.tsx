import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { Menu, MessageCircle, X } from "lucide-react";
import { usePublicClinicInfo } from "@/hooks/usePublicClinicInfo";
import { useCmsContact } from "@/hooks/useCmsData";
import { buildWhatsAppUrl } from "@/lib/whatsapp";

interface LandingHeaderProps {
  onOpenBooking: () => void;
}

export function LandingHeader({ onOpenBooking }: LandingHeaderProps) {
  const { orgSlug } = useParams<{ orgSlug?: string }>();
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  const { data: clinicInfo } = usePublicClinicInfo();
  const { data: contact } = useCmsContact();

  const logoSrc = clinicInfo?.logo_url || "/logo.png";
  const brandName = clinicInfo?.clinic_name || "Shasi Beauty Care";
  const whatsappUrl = buildWhatsAppUrl(contact?.whatsapp_number);

  useEffect(() => {
    const handler = () => setScrolled(window.scrollY > 30);
    window.addEventListener("scroll", handler, { passive: true });
    return () => window.removeEventListener("scroll", handler);
  }, []);

  const navLinks = [
    { href: "#about", label: "Tentang" },
    { href: "#services", label: "Layanan" },
    { href: "#analisis-kulit", label: "Analisis Kulit", badge: "Interaktif" },
    { href: "#promotions", label: "Promo" },
    { href: "#testimonials", label: "Testimoni" },
    { href: "#contact", label: "Kontak" },
  ];

  const scrollToSection = (href: string) => {
    const element = document.querySelector(href);
    if (element) element.scrollIntoView({ behavior: "smooth" });
    setIsMenuOpen(false);
  };

  return (
    <header
      className={`fixed top-0 inset-x-0 z-50 transition-all duration-300 border-b ${
        scrolled
          ? "bg-burgundy-950/90 backdrop-blur-xl border-gold-500/25 shadow-xl"
          : "bg-burgundy-950/70 backdrop-blur-lg border-gold-500/15"
      }`}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-20">
          {/* Brand Logo */}
          <Link
            to={orgSlug ? `/${orgSlug}` : "/"}
            data-magnetic
            className="flex items-center gap-3 group"
          >
            <div className="w-11 h-11 rounded-full bg-cream-50 border-2 border-gold-500 flex items-center justify-center shadow-sm group-hover:rotate-6 transition-transform duration-300 overflow-hidden">
              <img
                src={logoSrc}
                alt={`${brandName} logo`}
                className="w-full h-full object-cover"
                onError={(e) => {
                  (e.currentTarget as HTMLImageElement).src = "/logo.png";
                }}
              />
            </div>
            <div>
              <span className="font-serif text-xl sm:text-2xl font-semibold tracking-wide text-gold-400 block leading-none">
                {brandName}
              </span>
              <span className="text-[10px] uppercase tracking-[0.22em] text-cream-200/75 block mt-1">
                Aesthetic &amp; Skin Clinic
              </span>
            </div>
          </Link>

          {/* Desktop Navigation */}
          <nav className="hidden lg:flex items-center gap-6 text-sm font-medium text-cream-100/90">
            {navLinks.map((link) => (
              <button
                key={link.href}
                type="button"
                data-magnetic
                onClick={() => scrollToSection(link.href)}
                className="hover:text-gold-400 transition-colors py-2 flex items-center gap-1.5 cursor-pointer"
              >
                <span>{link.label}</span>
                {link.badge && (
                  <span className="px-1.5 py-0.5 text-[9px] font-bold uppercase rounded bg-gold-500/20 text-gold-300 border border-gold-400/30">
                    {link.badge}
                  </span>
                )}
              </button>
            ))}
          </nav>

          {/* Right CTAs */}
          <div className="hidden md:flex items-center gap-2.5">
            <a
              href={whatsappUrl}
              target="_blank"
              rel="noopener noreferrer"
              data-magnetic
              title="Chat via WhatsApp"
              className="p-2.5 rounded-full text-cream-100 hover:text-gold-300 bg-burgundy-900/70 hover:bg-burgundy-800 border border-gold-500/25 transition-all flex items-center gap-1.5 text-xs"
            >
              <MessageCircle className="w-4 h-4 text-gold-400" />
              <span className="hidden xl:inline">WhatsApp</span>
            </a>

            <button
              type="button"
              data-magnetic
              onClick={onOpenBooking}
              className="px-6 py-2.5 rounded-full bg-gradient-to-r from-gold-400 to-gold-500 hover:from-gold-300 hover:to-gold-400 text-burgundy-950 font-semibold text-sm shadow-gold-glow transition-all cursor-pointer"
            >
              Buat Janji
            </button>
          </div>

          {/* Mobile Menu Trigger */}
          <div className="flex items-center gap-2 md:hidden">
            <button
              type="button"
              onClick={onOpenBooking}
              className="px-3.5 py-2 rounded-full bg-gold-500 text-burgundy-950 font-semibold text-xs"
            >
              Buat Janji
            </button>
            <button
              type="button"
              onClick={() => setIsMenuOpen((prev) => !prev)}
              aria-label="Toggle Menu"
              className="p-2.5 rounded-xl text-cream-100 hover:bg-burgundy-800 transition-colors"
            >
              {isMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
            </button>
          </div>
        </div>
      </div>

      {/* Mobile Dropdown */}
      {isMenuOpen && (
        <div className="lg:hidden bg-burgundy-950/95 backdrop-blur-xl border-t border-gold-500/20 px-4 pt-3 pb-6 space-y-1.5">
          {navLinks.map((link) => (
            <button
              key={link.href}
              type="button"
              onClick={() => scrollToSection(link.href)}
              className="w-full text-left px-4 py-2.5 rounded-xl text-cream-100 hover:bg-burgundy-800 font-medium text-sm flex items-center justify-between"
            >
              <span>{link.label}</span>
              {link.badge && (
                <span className="text-[10px] px-2 py-0.5 rounded-full bg-gold-500/20 text-gold-300 border border-gold-400/30">
                  {link.badge}
                </span>
              )}
            </button>
          ))}
          <div className="pt-3 flex flex-col sm:flex-row gap-2">
            <a
              href={whatsappUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="flex-1 py-2.5 px-4 rounded-xl border border-gold-400/40 text-cream-100 text-sm font-semibold flex items-center justify-center gap-2"
            >
              <MessageCircle className="w-4 h-4 text-gold-400" />
              Chat via WhatsApp
            </a>
            <button
              type="button"
              onClick={() => {
                setIsMenuOpen(false);
                onOpenBooking();
              }}
              className="flex-1 py-2.5 px-4 rounded-xl bg-gradient-to-r from-gold-400 to-gold-500 text-burgundy-950 text-sm font-bold"
            >
              Buat Janji
            </button>
          </div>
        </div>
      )}
    </header>
  );
}
