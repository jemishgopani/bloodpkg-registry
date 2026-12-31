import type { Metadata } from "next";
import { Anton, Barlow_Condensed, IBM_Plex_Mono } from "next/font/google";
import Link from "next/link";
import { GoogleAnalytics } from "@/components/GoogleAnalytics";
import { SiteHeader } from "@/components/SiteHeader";
import { getGAMeasurementId, getGTMId } from "@/lib/analytics";
import { DEFAULT_DESCRIPTION, DEFAULT_TITLE, SITE_NAME, SITE_URL } from "@/lib/seo";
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

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: DEFAULT_TITLE,
    template: "%s · bloodpkg",
  },
  description: DEFAULT_DESCRIPTION,
  icons: {
    icon: [
      { url: "/favicon.ico", sizes: "any" },
      { url: "/icon-32x32.png", type: "image/png", sizes: "32x32" },
      { url: "/icon-48x48.png", type: "image/png", sizes: "48x48" },
      { url: "/icon.svg", type: "image/svg+xml" },
    ],
    shortcut: "/favicon.ico",
  },
  alternates: {
    types: {
      "application/atom+xml": [
        { url: "/feed.xml", title: "bloodpkg - Recently updated Blood packages" },
        { url: "/security/feed.xml", title: "bloodpkg - Tag mutation security feed" },
      ],
    },
  },
  openGraph: {
    title: DEFAULT_TITLE,
    description: DEFAULT_DESCRIPTION,
    url: "/",
    siteName: SITE_NAME,
    type: "website",
    images: [{ url: "/og", width: 1200, height: 630, alt: DEFAULT_TITLE }],
  },
  twitter: {
    card: "summary_large_image",
    title: DEFAULT_TITLE,
    description: DEFAULT_DESCRIPTION,
    images: ["/og"],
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
              <Link href="/agents">agents</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/docs">docs</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/docs#issues">report issue</Link>
              <span className="sep" aria-hidden="true">·</span>
              <Link href="/docs#takedown">takedown</Link>
              <span className="sep" aria-hidden="true">·</span>
              <a href="/llms.txt">llms.txt</a>
              <span className="sep" aria-hidden="true">·</span>
              <a href="https://blood-lang.org" target="_blank" rel="noreferrer">
                blood-lang.org
              </a>
              <span className="sep" aria-hidden="true">·</span>
              <a href="https://github.com/jemishgopani/bloodpkg-registry" target="_blank" rel="noreferrer">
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
