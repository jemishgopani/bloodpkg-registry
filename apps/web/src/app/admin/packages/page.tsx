import Link from "next/link";
import { AdminPackagesClient } from "@/components/admin/AdminPackagesClient";
import { AdminShell } from "@/components/admin/AdminShell";
import {
  fetchAdminServer,
  requireAdminSession,
  type AdminDashboard,
  type AdminPackageList,
} from "@/lib/admin";
import { fetchStats } from "@/lib/api";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "packages",
};

export default async function AdminPackagesPage() {
  const session = await requireAdminSession();
  const [data, dash, publicStats] = await Promise.all([
    fetchAdminServer<AdminPackageList>("/v1/admin/packages?limit=50&offset=0"),
    fetchAdminServer<AdminDashboard>("/v1/admin/dashboard"),
    fetchStats(),
  ]);

  const totalPackages = dash?.total_packages ?? data?.total ?? 0;
  const hiddenPackages = dash?.hidden_packages ?? 0;
  const visiblePackages = Math.max(0, totalPackages - hiddenPackages);
  const officialPackages = publicStats ? publicStats.official_packages : null;
  const communityPackages =
    officialPackages !== null ? Math.max(0, visiblePackages - officialPackages) : null;

  return (
    <AdminShell email={session.email}>
      <div className="admin-section">
        <header className="admin-page-head">
          <div className="admin-page-head-copy">
            <h1 className="admin-page-title">PACKAGES</h1>
            <p className="admin-page-desc">
              Search indexed packages, inspect raw manifests, control public visibility, and queue re-indexes.
            </p>
          </div>
          <div className="admin-page-actions">
            <Link href="/admin/health" className="btn btn-sm">
              sync health ↗
            </Link>
            <Link href="/packages" target="_blank" rel="noreferrer" className="btn btn-sm">
              public index ↗
            </Link>
          </div>
        </header>

        <AdminPackagesClient
          initialItems={data?.items ?? []}
          initialTotal={data?.total ?? 0}
          initialStats={{
            total: totalPackages,
            visible: visiblePackages,
            hidden: hiddenPackages,
            official: officialPackages,
            community: communityPackages,
          }}
        />
      </div>
    </AdminShell>
  );
}
