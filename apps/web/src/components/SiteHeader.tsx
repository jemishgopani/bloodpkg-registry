"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Fragment } from "react";

const LINKS = [
  { href: "/", label: "home" },
  { href: "/packages", label: "packages" },
  { href: "/submit", label: "submit" },
  { href: "/agents", label: "agents" },
  { href: "/docs", label: "docs" },
];

export function SiteHeader() {
  const pathname = usePathname();

  return (
    <header className="bp-header">
      <div className="bp-shell bp-header-inner">
        <Link href="/" className="bp-brand">
          <svg
            width="16"
            height="22"
            viewBox="0 0 24 32"
            fill="currentColor"
            aria-hidden="true"
          >
            <path d="M12 1L22 14.5C23.5 18 23.2 22.8 20.5 26.2C18.3 29 15.3 30.5 12 30.5C8.7 30.5 5.7 29 3.5 26.2C0.8 22.8 0.5 18 2 14.5L12 1ZM8.5 17.5L12 22.5L15.5 17.5L12 12.5L8.5 17.5Z" />
          </svg>
          <span className="bp-brand-word">BLOODPKG</span>
          <span className="bp-brand-tag">index</span>
        </Link>

        <nav aria-label="Primary">
          <button
            type="button"
            className="menu-button"
            {...({ popoverTarget: "site-menu", popoverTargetAction: "toggle" } as Record<string, string>)}
            aria-controls="site-menu"
          >
            menu
          </button>
          <ul id="site-menu" className="bp-nav-list" {...({ popover: "auto" } as Record<string, string>)}>
            {LINKS.map((item, i) => {
              const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
              return (
                <Fragment key={item.href}>
                  {i > 0 && (
                    <li className="nav-sep" aria-hidden="true">
                      ·
                    </li>
                  )}
                  <li>
                    <Link href={item.href} aria-current={active ? "page" : undefined}>
                      {item.label}
                    </Link>
                  </li>
                </Fragment>
              );
            })}
            <li className="nav-sep" aria-hidden="true">
              ·
            </li>
            <li>
              <a href="https://blood-lang.org" target="_blank" rel="noreferrer">
                blood-lang.org ↗
              </a>
            </li>
          </ul>
        </nav>
      </div>
    </header>
  );
}
