import { useEffect } from "react";
import {
  initGoogleTag,
  initGoogleTagManager,
  isValidGtmId,
  trackEvent,
  trackGoogleAdsConversion,
} from "@/lib/analytics";
import type { CmsHero } from "@/types/cms";

export function resolveGoogleTrackingConfig(hero?: CmsHero | null) {
  const rawGtagId =
    hero?.google_tag_id?.trim() ||
    (import.meta.env.VITE_GTAG_ID as string | undefined)?.trim() ||
    "";
  const rawGtmId =
    hero?.gtm_id?.trim() ||
    (import.meta.env.VITE_GTM_ID as string | undefined)?.trim() ||
    "";
  const gtmId = rawGtmId || (isValidGtmId(rawGtagId) ? rawGtagId : "");
  const gtagId = isValidGtmId(rawGtagId) ? "" : rawGtagId;
  const conversionLabel =
    hero?.google_ads_conversion_label?.trim() ||
    (import.meta.env.VITE_GOOGLE_ADS_CONVERSION_LABEL as string | undefined)?.trim() ||
    "";

  return { gtagId, gtmId, conversionLabel };
}

/**
 * Loads Google Tag (gtag.js) and/or Google Tag Manager (GTM) on public landing pages.
 * Keeps admin/POS dashboard traffic isolated from marketing analytics.
 */
export function useGoogleTag(hero?: CmsHero | null) {
  const { gtagId, gtmId, conversionLabel } = resolveGoogleTrackingConfig(hero);

  useEffect(() => {
    if (gtagId) initGoogleTag(gtagId);
    if (gtmId) initGoogleTagManager(gtmId);
  }, [gtagId, gtmId]);

  const trackBookingConversion = (bookingCode: string, serviceName: string) => {
    trackEvent("generate_lead", {
      booking_code: bookingCode,
      service_name: serviceName,
    });
    trackEvent("booking_confirmed", {
      booking_code: bookingCode,
      service_name: serviceName,
    });
    trackGoogleAdsConversion(gtagId, conversionLabel, {
      transaction_id: bookingCode,
    });
  };

  return {
    gtagId,
    gtmId,
    conversionLabel,
    trackEvent,
    trackBookingConversion,
  };
}
