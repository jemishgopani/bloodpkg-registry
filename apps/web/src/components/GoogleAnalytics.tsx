"use client";

import { usePathname, useSearchParams } from "next/navigation";
import Script from "next/script";
import { Suspense, useEffect, useRef } from "react";
import { getGAMeasurementId, getGTMId, trackPageView } from "@/lib/analytics";

function PageViewTracker() {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const isFirstRender = useRef(true);

  useEffect(() => {
    // Skip initial render; gtag('config') / GTM initialization handles the initial pageview.
    if (isFirstRender.current) {
      isFirstRender.current = false;
      return;
    }
    const query = searchParams.toString();
    const path = query ? `${pathname}?${query}` : pathname;
    trackPageView(path);
  }, [pathname, searchParams]);

  return null;
}

export function GoogleAnalytics() {
  const gtmId = getGTMId();
  const gaId = getGAMeasurementId();
  if (!gtmId && !gaId) return null;

  const initLines = [
    "window.dataLayer = window.dataLayer || [];",
    "function gtag(){dataLayer.push(arguments);}",
    "window.gtag = gtag;",
    "gtag('js', new Date());",
  ];
  if (gtmId) {
    initLines.push("window.dataLayer.push({'gtm.start': new Date().getTime(), event: 'gtm.js'});");
  }
  if (gaId) {
    initLines.push(
      `gtag('config', '${gaId}', { send_page_view: true, anonymize_ip: true, allow_google_signals: false, allow_ad_personalization_signals: false });`,
    );
  }

  return (
    <>
      {gtmId && (
        <Script
          src={`https://www.googletagmanager.com/gtm.js?id=${encodeURIComponent(gtmId)}`}
          strategy="afterInteractive"
        />
      )}
      {gaId && !gtmId && (
        <Script
          src={`https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gaId)}`}
          strategy="afterInteractive"
        />
      )}
      <Script id="google-tag-init" strategy="afterInteractive">
        {initLines.join("\n")}
      </Script>
      <Suspense fallback={null}>
        <PageViewTracker />
      </Suspense>
    </>
  );
}
