import { Facebook, Instagram, MessageCircle } from "lucide-react";
import { usePublicClinicInfo } from "@/hooks/usePublicClinicInfo";
import { useCmsContact } from "@/hooks/useCmsData";
import { buildWhatsAppUrl, resolveWhatsAppNumber } from "@/lib/whatsapp";

export function LandingFooter() {
  const currentYear = new Date().getFullYear();
  const { data: clinicInfo } = usePublicClinicInfo();
  const { data: contact } = useCmsContact();
  const logoSrc = clinicInfo?.logo_url || "/logo.png";
  const brandName = clinicInfo?.clinic_name || "Shasi Beauty Care";
  const whatsappUrl = buildWhatsAppUrl(contact?.whatsapp_number);
  const whatsappNumber = resolveWhatsAppNumber(contact?.whatsapp_number);

  return (
    <footer className="bg-burgundy-950 text-cream-200/80 border-t border-gold-500/20 pt-14 pb-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 md:grid-cols-12 gap-10 pb-10 border-b border-gold-500/15">
          <div className="md:col-span-5">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-full bg-cream-50 border border-gold-500 flex items-center justify-center overflow-hidden">
                <img
                  src={logoSrc}
                  alt={`${brandName} logo`}
                  className="w-full h-full object-cover"
                  onError={(e) => {
                    (e.currentTarget as HTMLImageElement).src = "/logo.png";
                  }}
                />
              </div>
              <span className="font-serif text-2xl font-semibold text-gold-400">{brandName}</span>
            </div>
            <p className="text-sm text-cream-200/70 mt-4 leading-relaxed max-w-sm">
              Mitra terpercaya Anda untuk perawatan estetika premium. Rasakan seni kecantikan bersama
              tim ahli kami yang bersertifikat.
            </p>
            <div className="mt-5 flex items-center gap-2.5">
              <a
                href={whatsappUrl}
                target="_blank"
                rel="noopener noreferrer"
                title="Chat via WhatsApp"
                className="w-9 h-9 rounded-full bg-gold-500/15 border border-gold-400/30 text-gold-300 flex items-center justify-center hover:scale-105 transition-transform"
              >
                <MessageCircle className="w-4 h-4" />
              </a>
              {contact?.instagram_url && (
                <a
                  href={contact.instagram_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  title="Instagram"
                  className="w-9 h-9 rounded-full bg-gold-500/15 border border-gold-400/30 text-gold-300 flex items-center justify-center hover:scale-105 transition-transform"
                >
                  <Instagram className="w-4 h-4" />
                </a>
              )}
              {contact?.facebook_url && (
                <a
                  href={contact.facebook_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  title="Facebook"
                  className="w-9 h-9 rounded-full bg-gold-500/15 border border-gold-400/30 text-gold-300 flex items-center justify-center hover:scale-105 transition-transform"
                >
                  <Facebook className="w-4 h-4" />
                </a>
              )}
            </div>
          </div>

          <div className="md:col-span-3">
            <h4 className="text-xs font-bold uppercase tracking-widest text-gold-400 mb-4">
              Menu Cepat
            </h4>
            <ul className="space-y-2.5 text-sm">
              <li>
                <a href="#about" className="hover:text-gold-300 transition-colors">
                  Tentang Kami
                </a>
              </li>
              <li>
                <a href="#services" className="hover:text-gold-300 transition-colors">
                  Layanan
                </a>
              </li>
              <li>
                <a href="#analisis-kulit" className="hover:text-gold-300 transition-colors">
                  Analisis Kulit Cepat
                </a>
              </li>
              <li>
                <a href="#promotions" className="hover:text-gold-300 transition-colors">
                  Promosi
                </a>
              </li>
              <li>
                <a href="#contact" className="hover:text-gold-300 transition-colors">
                  Kontak
                </a>
              </li>
            </ul>
          </div>

          <div className="md:col-span-4">
            <h4 className="text-xs font-bold uppercase tracking-widest text-gold-400 mb-4">
              Hubungi Kami
            </h4>
            <ul className="space-y-2.5 text-sm">
              <li>
                <a
                  href={whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="hover:text-gold-300 transition-colors"
                >
                  +{whatsappNumber}
                </a>
              </li>
              <li>Senin – Minggu, 09.00 – 20.00 WIB</li>
              <li>{contact?.address || clinicInfo?.address || `Klinik Kecantikan ${brandName}`}</li>
            </ul>
          </div>
        </div>

        <div className="pt-6 flex flex-col sm:flex-row items-center justify-between text-xs text-cream-200/50 gap-3">
          <p>
            &copy; {currentYear} {brandName}. Hak cipta dilindungi.
          </p>
          <p>shasi-beauty.com</p>
        </div>
      </div>
    </footer>
  );
}
