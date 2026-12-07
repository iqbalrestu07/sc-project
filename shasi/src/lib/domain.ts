/**
 * Domain configuration and helpers for Shasi Beauty Care
 */

import { Capacitor } from "@capacitor/core";

export const PUBLIC_DOMAINS = ["shasi-beauty.com", "www.shasi-beauty.com"];
export const DASHBOARD_DOMAIN = "dashboard.shasi-beauty.com";

/**
 * Returns true if running inside a native Capacitor app (APK) or on the dashboard domain.
 * Supports production "dashboard.shasi-beauty.com" as well as local testing like "dashboard.localhost".
 */
export function isDashboardDomain(): boolean {
  if (typeof window === "undefined") return false;
  if (Capacitor.isNativePlatform()) return true;
  const hostname = window.location.hostname.toLowerCase();
  return hostname === DASHBOARD_DOMAIN || hostname.startsWith("dashboard.");
}

/**
 * Returns true if the current hostname is the public landing domain.
 */
export function isPublicDomain(): boolean {
  if (typeof window === "undefined") return false;
  const hostname = window.location.hostname.toLowerCase();
  return PUBLIC_DOMAINS.includes(hostname);
}

/**
 * Builds the URL pointing to the dashboard domain.
 */
export function getDashboardUrl(path: string = "/admin/login"): string {
  const cleanPath = path.startsWith("/") ? path : `/${path}`;
  return `https://${DASHBOARD_DOMAIN}${cleanPath}`;
}

