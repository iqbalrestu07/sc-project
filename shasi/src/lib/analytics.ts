declare global {
  interface Window {
    dataLayer?: unknown[];
    gtag?: (...args: unknown[]) => void;
  }
}

const injectedGtagIds = new Set<string>();
const injectedGtmIds = new Set<string>();

function sanitizeTagId(id?: string | null): string {
  return (id || "").trim();
}

function ensureGtag(): void {
  if (typeof window === "undefined") return;
  window.dataLayer = window.dataLayer || [];
  if (typeof window.gtag !== "function") {
    // Google Tag expects the `arguments` object in dataLayer.
    window.gtag = function gtag() {
      // eslint-disable-next-line prefer-rest-params
      window.dataLayer?.push(arguments);
    };
  }
}

function injectHeadScript(scriptId: string, src: string): void {
  if (typeof document === "undefined") return;
  if (document.getElementById(scriptId)) return;
  const alreadyPresent = Array.from(document.querySelectorAll("script[src]")).some(
    (el) => el.getAttribute("src") === src
  );
  if (alreadyPresent) return;

  const script = document.createElement("script");
  script.id = scriptId;
  script.async = true;
  script.src = src;
  document.head.appendChild(script);
}

export function isValidGtagId(id: string): boolean {
  return /^(AW|G|GT|DC)-[A-Z0-9]+$/i.test(id);
}

export function isValidGtmId(id: string): boolean {
  return /^GTM-[A-Z0-9]+$/i.test(id);
}

export function initGoogleTag(rawGtagId?: string | null): void {
  if (typeof window === "undefined" || typeof document === "undefined") return;
  const gtagId = sanitizeTagId(rawGtagId);
  if (!gtagId) return;
  if (isValidGtmId(gtagId)) {
    initGoogleTagManager(gtagId);
    return;
  }
  if (!isValidGtagId(gtagId)) return;

  ensureGtag();

  if (!injectedGtagIds.has(gtagId)) {
    injectedGtagIds.add(gtagId);
    injectHeadScript(
      `gtag-js-${gtagId}`,
      `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gtagId)}`
    );
    window.gtag?.("js", new Date());
    window.gtag?.("config", gtagId);
  }
}

export function initGoogleTagManager(rawGtmId?: string | null): void {
  if (typeof window === "undefined" || typeof document === "undefined") return;
  const gtmId = sanitizeTagId(rawGtmId);
  if (!gtmId || !isValidGtmId(gtmId)) return;
  if (injectedGtmIds.has(gtmId)) return;

  injectedGtmIds.add(gtmId);
  ensureGtag();
  window.dataLayer?.push({
    "gtm.start": new Date().getTime(),
    event: "gtm.js",
  });
  window.gtag?.("js", new Date());

  injectHeadScript(
    `gtm-js-${gtmId}`,
    `https://www.googletagmanager.com/gtm.js?id=${encodeURIComponent(gtmId)}`
  );
}

export function trackEvent(eventName: string, params: Record<string, unknown> = {}): void {
  if (typeof window === "undefined") return;
  window.dataLayer = window.dataLayer || [];
  window.dataLayer.push({ event: eventName, ...params });

  if (typeof window.gtag === "function") {
    window.gtag("event", eventName, params);
  }
}

export function trackGoogleAdsConversion(
  rawGtagId?: string | null,
  rawConversionLabel?: string | null,
  params: { value?: number; currency?: string; transaction_id?: string } = {}
): void {
  const gtagId = sanitizeTagId(rawGtagId);
  const label = sanitizeTagId(rawConversionLabel);
  if (!gtagId || !label || !isValidGtagId(gtagId)) return;

  const sendTo = `${gtagId}/${label}`;
  if (typeof window !== "undefined" && typeof window.gtag === "function") {
    window.gtag("event", "conversion", {
      send_to: sendTo,
      value: params.value ?? 1.0,
      currency: params.currency ?? "IDR",
      transaction_id: params.transaction_id ?? "",
    });
  }
}
