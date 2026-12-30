import { AdminShell } from "@/components/admin/AdminShell";
import { SubmissionsClient } from "@/components/admin/SubmissionsClient";
import { fetchAdminServer, requireAdminSession, type AdminSubmission } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "submissions",
};

export default async function AdminSubmissionsPage() {
  const session = await requireAdminSession();
  const data = await fetchAdminServer<{ items: AdminSubmission[] }>("/v1/admin/submissions?status=pending");

  return (
    <AdminShell email={session.email}>
      <div className="stack-lg">
        <div className="stack" style={{ gap: "0.3rem" }}>
          <h1 className="bp-heading" style={{ fontSize: "1.5rem" }}>SUBMISSIONS QUEUE</h1>
          <p className="small muted" style={{ margin: 0 }}>
            review submitted repositories before they are crawled and indexed publicly.
          </p>
        </div>
        <SubmissionsClient initialItems={data?.items ?? []} />
      </div>
    </AdminShell>
  );
}
