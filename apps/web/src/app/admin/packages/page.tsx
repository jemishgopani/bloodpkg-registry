import { AdminPackagesClient } from "@/components/admin/AdminPackagesClient";
import { AdminShell } from "@/components/admin/AdminShell";
import { fetchAdminServer, requireAdminSession, type AdminPackageList } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "packages",
};

export default async function AdminPackagesPage() {
  const session = await requireAdminSession();
  const data = await fetchAdminServer<AdminPackageList>("/v1/admin/packages?limit=50");

  return (
    <AdminShell email={session.email}>
      <div className="stack-lg">
        <div className="stack" style={{ gap: "0.3rem" }}>
          <h1 className="bp-heading" style={{ fontSize: "1.5rem" }}>PACKAGES</h1>
          <p className="small muted" style={{ margin: 0 }}>
            inspect raw metadata, control public visibility, and trigger re-indexes.
          </p>
        </div>
        <AdminPackagesClient initialItems={data?.items ?? []} initialTotal={data?.total ?? 0} />
      </div>
    </AdminShell>
  );
}
