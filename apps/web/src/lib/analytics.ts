const GA_ID_PATTERN = /^G-[A-Z0-9]+$/i;
const GTM_ID_PATTERN = /^GTM-[A-Z0-9]+$/i;

export function getGAMeasurementId(): string | null {
  const raw = (process.env.NEXT_PUBLIC_GA_MEASUREMENT_ID || "").trim();
  if (!raw || !GA_ID_PATTERN.test(raw)) return null;
  return raw.toUpperCase();
}

export function getGTMId(): string | null {
  const raw = (process.env.NEXT_PUBLIC_GTM_ID || "").trim();
  if (!raw || !GTM_ID_PATTERN.test(raw)) return null;
  return raw.toUpperCase();
}

declare global {
  interface Window {
    dataLayer?: unknown[];
    gtag?: (...args: unknown[]) => void;
  }
}

export function trackPageView(path: string): void {
  if (typeof window === "undefined") return;
  const gtmId = getGTMId();
  const gaId = getGAMeasurementId();
  if (!gtmId && !gaId) return;

  if (gaId && typeof window.gtag === "function") {
    window.gtag("event", "page_view", {
      page_path: path,
      page_location: window.location.href,
      page_title: document.title,
    });
  }
  if (gtmId) {
    window.dataLayer = window.dataLayer || [];
    window.dataLayer.push({
      event: "page_view",
      page_path: path,
      page_location: window.location.href,
      page_title: document.title,
    });
  }
}

export function trackEvent(
  eventName: string,
  params?: Record<string, string | number | boolean>,
): void {
  if (typeof window === "undefined") return;
  const gtmId = getGTMId();
  const gaId = getGAMeasurementId();
  if (!gtmId && !gaId) return;

  if (gaId && typeof window.gtag === "function") {
    window.gtag("event", eventName, params ?? {});
  }
  if (gtmId) {
    window.dataLayer = window.dataLayer || [];
    window.dataLayer.push({
      event: eventName,
      ...(params ?? {}),
    });
  }
}
