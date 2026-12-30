"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { Fragment, useState } from "react";

const ADMIN_LINKS = [
  { href: "/admin", label: "dashboard" },
  { href: "/admin/submissions", label: "submissions" },
  { href: "/admin/reports", label: "reports" },
  { href: "/admin/packages", label: "packages" },
  { href: "/admin/health", label: "sync health" },
];

export function AdminShell({
  email,
  children,
}: {
  email: string;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const [loggingOut, setLoggingOut] = useState(false);

  const onLogout = async () => {
    setLoggingOut(true);
    try {
      await fetch("/api/admin/auth/logout", { method: "POST" });
    } finally {
      router.replace("/admin/login");
      router.refresh();
    }
  };

  return (
    <div className="admin-wrap">
      <div className="admin-bar">
        <nav aria-label="Admin navigation" className="admin-nav">
          <span className="bp-stamp">admin</span>
          {ADMIN_LINKS.map((item, i) => {
            const active =
              item.href === "/admin" ? pathname === "/admin" : pathname.startsWith(item.href);
            return (
              <Fragment key={item.href}>
                {i > 0 && (
                  <span className="dim" aria-hidden="true">
                    ·
                  </span>
                )}
                <Link
                  href={item.href}
                  className={active ? "admin-nav-link active" : "admin-nav-link"}
                  aria-current={active ? "page" : undefined}
                >
                  {item.label}
                </Link>
              </Fragment>
            );
          })}
        </nav>

        <div className="admin-session">
          <span className="small dim mono">{email}</span>
          <button type="button" className="btn btn-sm" onClick={onLogout} disabled={loggingOut}>
            {loggingOut ? "leaving..." : "sign out"}
          </button>
        </div>
      </div>

      {children}
    </div>
  );
}
