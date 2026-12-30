import type { Metadata } from "next";
import { Anton, Barlow_Condensed, IBM_Plex_Mono } from "next/font/google";
import Link from "next/link";
import { GoogleAnalytics } from "@/components/GoogleAnalytics";
import { SiteHeader } from "@/components/SiteHeader";
import { getGAMeasurementId, getGTMId } from "@/lib/analytics";
import "./globals.css";

const anton = Anton({
  subsets: ["latin"],
  weight: "400",
  variable: "--font-wordmark",
  display: "swap",
});

const barlowCondensed = Barlow_Condensed({
  subsets: ["latin"],
  weight: ["500", "600"],
  variable: "--font-head",
  display: "swap",
});

const ibmPlexMono = IBM_Plex_Mono({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  style: ["normal", "italic"],
  variable: "--font-mono-face",
  display: "swap",
});

const siteURL = (process.env.NEXT_PUBLIC_SITE_URL || "https://bloodpkg.com").replace(/\/+$/, "");

export const metadata: Metadata = {
  metadataBase: new URL(siteURL),
  title: {
    default: "bloodpkg.com — packages for blood",
    template: "%s · bloodpkg.com",
  },
  description:
    "unofficial community package index for the blood programming language — manifest parsing, caps inspection, native ffi checks, and sha-pinned provenance.",
  openGraph: {
    title: "bloodpkg.com — packages for blood",
    description:
      "transparent package index for blood with package.blood parsing, caps/ffi inspection, and sha-pinned provenance.",
    siteName: "bloodpkg.com",
    type: "website",
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  const gtmId = getGTMId();
  const gaId = getGAMeasurementId();
  const tagInitLines = [
    "window.dataLayer = window.dataLayer || [];",
    "function gtag(){dataLayer.push(arguments);}",
    "window.gtag = gtag;",
    "gtag('js', new Date());",
  ];
  if (gtmId) {
    tagInitLines.push("window.dataLayer.push({'gtm.start': new Date().getTime(), event: 'gtm.js'});");
  }
  if (gaId) {
    tagInitLines.push(
      `gtag('config', '${gaId}', { send_page_view: true, anonymize_ip: true, allow_google_signals: false, allow_ad_personalization_signals: false });`,
    );
  }

  return (
    <html
      lang="en"
      className={`${anton.variable} ${barlowCondensed.variable} ${ibmPlexMono.variable}`}
    >
      <head>
        {gtmId && (
          <script
            async
            src={`https://www.googletagmanager.com/gtm.js?id=${encodeURIComponent(gtmId)}`}
          />
        )}
        {!gtmId && gaId && (
          <script
            async
            src={`https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gaId)}`}
          />
        )}
        {(gtmId || gaId) && (
          <script dangerouslySetInnerHTML={{ __html: tagInitLines.join("\n") }} />
        )}
        <meta name="color-scheme" content="dark" />
      </head>
      <body>
        <GoogleAnalytics />
        {/* Subtle tactile paper/ink grain inspired by blood-lang.org */}
        <svg className="ink-grain-defs" aria-hidden="true" width="0" height="0">
          <defs>
            <filter id="bp-ink-grain">
              <feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="2" stitchTiles="stitch" />
              <feColorMatrix type="saturate" values="0" />
            </filter>
            <filter id="bp-stamp-bleed" x="-6%" y="-12%" width="112%" height="124%">
              <feTurbulence type="fractalNoise" baseFrequency="0.09" numOctaves="2" result="noise" />
              <feDisplacementMap in="SourceGraphic" in2="noise" scale="1.15" xChannelSelector="R" yChannelSelector="G" />
            </filter>
          </defs>
        </svg>
        <div className="ink-grain-multiply" aria-hidden="true" />
        <div className="ink-grain-screen" aria-hidden="true" />

        <SiteHeader />
        <main className="page-main bp-shell">{children}</main>

        <footer className="bp-footer">
          <div className="bp-shell bp-footer-inner">
            <Link href="/" className="footer-sig" aria-label="bloodpkg.com home">
              <span className="footer-sig-text">BLOODPKG</span>
            </Link>
            <nav className="bp-colophon" aria-label="Footer">
              <span>unofficial community index</span>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/packages">packages</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/submit">submit</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/docs">docs</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/docs#takedown">takedown</Link>
              <span className="sep" aria-hidden="true">·</span>
              <a href="/llms.txt">llms.txt</a>
              <span className="sep" aria-hidden="true">·</span>
              <a href="https://blood-lang.org" target="_blank" rel="noreferrer">
                blood-lang.org
              </a>
              <span className="sep" aria-hidden="true">·</span>
              <a href="https://github.com/anomalyco/blood" target="_blank" rel="noreferrer">
                github
              </a>
            </nav>
            <p className="bp-colophon-sub">
              mit license · automatically indexed from public git repositories · verify source before use
            </p>
          </div>
        </footer>
      </body>
    </html>
  );
}
