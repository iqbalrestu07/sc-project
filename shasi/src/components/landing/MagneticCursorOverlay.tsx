import { useEffect, useRef, useState } from "react";

/**
 * Custom magnetic cursor (ring + dot) rendered only on fine-pointer desktop
 * devices when prefers-reduced-motion is not enabled.
 */
export function MagneticCursorOverlay() {
  const ringRef = useRef<HTMLDivElement>(null);
  const dotRef = useRef<HTMLDivElement>(null);
  const [enabled, setEnabled] = useState(false);

  useEffect(() => {
    const finePointer = window.matchMedia("(hover: hover) and (pointer: fine)").matches;
    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (!finePointer || reducedMotion) return;

    setEnabled(true);
    let dotX = -100;
    let dotY = -100;
    let ringX = -100;
    let ringY = -100;
    let rafId = 0;

    const handleMouseMove = (e: MouseEvent) => {
      dotX = e.clientX;
      dotY = e.clientY;
    };

    const handleMouseOver = (e: MouseEvent) => {
      const target = e.target as HTMLElement | null;
      if (!ringRef.current) return;
      if (target?.closest("[data-magnetic]")) {
        ringRef.current.classList.add("w-[58px]", "h-[58px]", "bg-gold-500/15", "border-gold-400");
        ringRef.current.classList.remove("w-9", "h-9");
      } else {
        ringRef.current.classList.remove("w-[58px]", "h-[58px]", "bg-gold-500/15", "border-gold-400");
        ringRef.current.classList.add("w-9", "h-9");
      }
    };

    const loop = () => {
      ringX += (dotX - ringX) * 0.16;
      ringY += (dotY - ringY) * 0.16;
      if (ringRef.current && dotRef.current) {
        const size = ringRef.current.offsetWidth || 36;
        ringRef.current.style.transform = `translate3d(${ringX - size / 2}px, ${ringY - size / 2}px, 0)`;
        dotRef.current.style.transform = `translate3d(${dotX - 3}px, ${dotY - 3}px, 0)`;
      }
      rafId = requestAnimationFrame(loop);
    };

    window.addEventListener("mousemove", handleMouseMove, { passive: true });
    window.addEventListener("mouseover", handleMouseOver, { passive: true });
    rafId = requestAnimationFrame(loop);

    return () => {
      window.removeEventListener("mousemove", handleMouseMove);
      window.removeEventListener("mouseover", handleMouseOver);
      cancelAnimationFrame(rafId);
    };
  }, []);

  if (!enabled) return null;

  return (
    <>
      <div
        ref={ringRef}
        aria-hidden
        className="hidden lg:block fixed top-0 left-0 w-9 h-9 rounded-full border-[1.5px] border-gold-400/65 pointer-events-none z-[9999] transition-[width,height,background-color,border-color] duration-200 mix-blend-difference"
        style={{ transform: "translate3d(-100px, -100px, 0)" }}
      />
      <div
        ref={dotRef}
        aria-hidden
        className="hidden lg:block fixed top-0 left-0 w-1.5 h-1.5 rounded-full bg-gold-400 pointer-events-none z-[9999]"
        style={{ transform: "translate3d(-100px, -100px, 0)" }}
      />
    </>
  );
}
