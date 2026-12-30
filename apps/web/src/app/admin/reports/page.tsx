import { AdminShell } from "@/components/admin/AdminShell";
import { ReportsClient } from "@/components/admin/ReportsClient";
import { fetchAdminServer, requireAdminSession, type AdminReport } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "reports",
};

export default async function AdminReportsPage() {
  const session = await requireAdminSession();
  const data = await fetchAdminServer<{ items: AdminReport[] }>("/v1/admin/reports?status=open");

  return (
    <AdminShell email={session.email}>
      <div className="stack-lg">
        <div className="stack" style={{ gap: "0.3rem" }}>
          <h1 className="bp-heading" style={{ fontSize: "1.5rem" }}>REPORTS QUEUE</h1>
          <p className="small muted" style={{ margin: 0 }}>
            triage community package reports, jump to package controls to hide compromised entries, and record moderation notes.
          </p>
        </div>
        <ReportsClient initialItems={data?.items ?? []} />
      </div>
    </AdminShell>
  );
}
