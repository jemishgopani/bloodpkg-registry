import { AdminShell } from "@/components/admin/AdminShell";
import { SyncHealthClient } from "@/components/admin/SyncHealthClient";
import { fetchAdminServer, requireAdminSession, type AdminSyncHealth } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "sync health",
};

export default async function AdminSyncHealthPage() {
  const session = await requireAdminSession();
  const data = await fetchAdminServer<AdminSyncHealth>("/v1/admin/health");

  return (
    <AdminShell email={session.email}>
      <div className="stack-lg">
        <div className="stack" style={{ gap: "0.3rem" }}>
          <h1 className="bp-heading" style={{ fontSize: "1.5rem" }}>SYNC HEALTH</h1>
          <p className="small muted" style={{ margin: 0 }}>
            monitor failed repository syncs, package.blood parse failures, and moved git tags.
          </p>
        </div>
        <SyncHealthClient
          initial={
            data ?? {
              summary: { ok: 0, unchanged: 0, error: 0, missing: 0, pending: 0 },
              sync_failures: [],
              parse_failures: [],
              recent_mutations: [],
            }
          }
        />
      </div>
    </AdminShell>
  );
}
