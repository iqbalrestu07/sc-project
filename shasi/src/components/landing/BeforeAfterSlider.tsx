import { useRef, useState } from "react";

interface BeforeAfterSliderProps {
  beforeImageUrl?: string | null;
  afterImageUrl?: string | null;
  beforeLabel?: string;
  afterLabel?: string;
  caption?: string | null;
  heightClassName?: string;
}

/**
 * Interactive draggable Before / After comparison slider supporting mouse and touch.
 * Renders real CMS images when provided, or a clean clinical glow illustration fallback.
 */
export function BeforeAfterSlider({
  beforeImageUrl,
  afterImageUrl,
  beforeLabel = "SEBELUM",
  afterLabel = "SESUDAH",
  caption,
  heightClassName = "h-[310px] sm:h-[360px]",
}: BeforeAfterSliderProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [position, setPosition] = useState(50);
  const [dragging, setDragging] = useState(false);

  const updateFromClientX = (clientX: number) => {
    const rect = containerRef.current?.getBoundingClientRect();
    if (!rect || rect.width === 0) return;
    const pct = ((clientX - rect.left) / rect.width) * 100;
    setPosition(Math.max(5, Math.min(95, pct)));
  };

  return (
    <div
      ref={containerRef}
      role="slider"
      aria-label={caption || "Pembanding Sebelum dan Sesudah Perawatan"}
      aria-valuemin={5}
      aria-valuemax={95}
      aria-valuenow={Math.round(position)}
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === "ArrowLeft") setPosition((p) => Math.max(5, p - 5));
        if (e.key === "ArrowRight") setPosition((p) => Math.min(95, p + 5));
      }}
      onPointerDown={(e) => {
        setDragging(true);
        (e.currentTarget as HTMLDivElement).setPointerCapture(e.pointerId);
        updateFromClientX(e.clientX);
      }}
      onPointerMove={(e) => {
        if (dragging) updateFromClientX(e.clientX);
      }}
      onPointerUp={(e) => {
        setDragging(false);
        try {
          (e.currentTarget as HTMLDivElement).releasePointerCapture(e.pointerId);
        } catch {
          // ignore if not captured
        }
      }}
      className={`relative w-full ${heightClassName} rounded-2xl overflow-hidden border border-gold-500/30 cursor-ew-resize select-none touch-pan-y bg-burgundy-950`}
    >
      {/* AFTER Layer (Base) */}
      <div className="absolute inset-0">
        {afterImageUrl ? (
          <img
            src={afterImageUrl}
            alt={afterLabel}
            className="w-full h-full object-cover pointer-events-none"
            draggable={false}
          />
        ) : (
          <div className="w-full h-full bg-gradient-to-br from-[#F7DFC8] via-[#EBC2A0] to-[#D49A74] relative">
            <svg className="absolute inset-0 w-full h-full opacity-55" viewBox="0 0 400 360" fill="none">
              <defs>
                <radialGradient id="baGlow1" cx="35%" cy="35%" r="55%">
                  <stop offset="0%" stopColor="#FFFDF9" stopOpacity="0.95" />
                  <stop offset="60%" stopColor="#F6D5B8" stopOpacity="0.4" />
                  <stop offset="100%" stopColor="#D49A74" stopOpacity="0" />
                </radialGradient>
              </defs>
              <rect width="400" height="360" fill="url(#baGlow1)" />
              <path d="M20 90 Q 200 60 380 90" stroke="#FFF9EE" strokeWidth="1.2" strokeOpacity="0.55" />
              <path d="M20 150 Q 200 120 380 150" stroke="#FFF9EE" strokeWidth="1.2" strokeOpacity="0.55" />
              <path d="M20 210 Q 200 180 380 210" stroke="#FFF9EE" strokeWidth="1.2" strokeOpacity="0.55" />
              <circle cx="290" cy="110" r="3" fill="#FFFDF7" />
              <circle cx="320" cy="165" r="2" fill="#FFFDF7" />
            </svg>
          </div>
        )}
        <div className="absolute top-4 right-4 z-10 pointer-events-none">
          <span className="px-3.5 py-1.5 rounded-full bg-burgundy-900/90 text-gold-300 text-[11px] font-bold shadow border border-gold-400/30">
            {afterLabel}
          </span>
        </div>
        {!afterImageUrl && (
          <div className="absolute bottom-4 right-4 z-10 bg-burgundy-950/75 backdrop-blur-md text-cream-50 p-3.5 rounded-xl max-w-[225px] border border-gold-400/30 pointer-events-none">
            <p className="text-xs font-bold text-gold-300">Tekstur Halus &amp; Cerah Merata</p>
            <p className="text-[11px] text-cream-200/85 mt-0.5">
              Pori tersamarkan, kulit terasa lebih kencang &amp; sehat.
            </p>
          </div>
        )}
      </div>

      {/* BEFORE Layer (Clipped) */}
      <div
        className="absolute inset-0 pointer-events-none"
        style={{ clipPath: `inset(0 ${100 - position}% 0 0)` }}
      >
        {beforeImageUrl ? (
          <img
            src={beforeImageUrl}
            alt={beforeLabel}
            className="w-full h-full object-cover"
            draggable={false}
          />
        ) : (
          <div className="w-full h-full bg-gradient-to-br from-[#B58972] via-[#9C6F59] to-[#7D5340] relative">
            <svg className="absolute inset-0 w-full h-full opacity-55" viewBox="0 0 400 360" fill="none">
              <circle cx="95" cy="120" r="26" fill="#5D3A2A" fillOpacity="0.35" />
              <circle cx="145" cy="185" r="18" fill="#5D3A2A" fillOpacity="0.4" />
              <circle cx="75" cy="225" r="22" fill="#5D3A2A" fillOpacity="0.32" />
              <path d="M15 100 L 90 112 L 165 96 L 230 115" stroke="#4A2B1D" strokeWidth="1.2" strokeOpacity="0.45" />
              <path d="M15 170 L 85 184 L 160 165 L 230 182" stroke="#4A2B1D" strokeWidth="1.2" strokeOpacity="0.45" />
            </svg>
          </div>
        )}
        <div className="absolute top-4 left-4 z-10">
          <span className="px-3.5 py-1.5 rounded-full bg-burgundy-950/85 text-cream-200 text-[11px] font-semibold border border-cream-200/20">
            {beforeLabel}
          </span>
        </div>
        {!beforeImageUrl && (
          <div className="absolute bottom-4 left-4 z-10 bg-burgundy-950/75 backdrop-blur-md text-cream-100 p-3.5 rounded-xl max-w-[215px] border border-cream-200/20">
            <p className="text-xs font-bold text-cream-100">Kusam &amp; Noda Hitam</p>
            <p className="text-[11px] text-cream-200/80 mt-0.5">
              Dehidrasi kulit, warna tidak merata, &amp; garis halus.
            </p>
          </div>
        )}
      </div>

      {/* Vertical Divider Line & Handle */}
      <div
        className="absolute top-0 bottom-0 w-[2px] bg-gold-400 shadow-[0_0_15px_rgba(212,175,55,0.9)] pointer-events-none z-20"
        style={{ left: `${position}%` }}
      >
        <div className="absolute top-1/2 -translate-x-1/2 -translate-y-1/2 w-10 h-10 rounded-full bg-burgundy-900 border-2 border-gold-400 text-gold-300 flex items-center justify-center shadow-xl font-bold text-xs">
          ↔
        </div>
      </div>
    </div>
  );
}
