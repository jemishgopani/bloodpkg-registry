import Link from "next/link";
import { AdminShell } from "@/components/admin/AdminShell";
import { fetchAdminServer, requireAdminSession, type AdminDashboard } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "dashboard",
};

export default async function AdminDashboardPage() {
  const session = await requireAdminSession();
  const dash = await fetchAdminServer<AdminDashboard>("/v1/admin/dashboard");

  return (
    <AdminShell email={session.email}>
      <div className="stack-lg">
        <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", alignItems: "baseline", gap: "1rem" }}>
          <h1 className="bp-heading" style={{ fontSize: "1.5rem" }}>DASHBOARD</h1>
          <div style={{ display: "flex", flexWrap: "wrap", gap: "0.75rem" }}>
            <Link href="/admin/submissions" className="bp-text-link small">review queue ↗</Link>
            <Link href="/admin/reports" className="bp-text-link small">review reports ↗</Link>
            <Link href="/admin/health" className="bp-text-link small">sync health ↗</Link>
            <Link href="/admin/packages" className="bp-text-link small">manage packages ↗</Link>
          </div>
        </div>

        <section className="stats-strip" aria-label="Admin overview stats">
          <div className="stat-item">
            <div className="stat-value">{dash ? dash.total_packages : "—"}</div>
            <div className="stat-label">total packages</div>
          </div>
          <div className="stat-item">
            <div className="stat-value" style={{ color: dash && dash.pending_submissions > 0 ? "var(--bp-red)" : undefined }}>
              {dash ? dash.pending_submissions : "—"}
            </div>
            <div className="stat-label">pending submissions</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{dash ? dash.indexed_today : "—"}</div>
            <div className="stat-label">indexed today (utc)</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{dash ? dash.hidden_packages : "—"}</div>
            <div className="stat-label">hidden packages</div>
          </div>
          <div className="stat-item">
            <div className="stat-value" style={{ color: dash && dash.open_reports > 0 ? "var(--bp-red)" : undefined }}>
              {dash ? dash.open_reports : "—"}
            </div>
            <div className="stat-label">
              <Link href="/admin/reports" className="muted">open reports</Link>
            </div>
          </div>
          <div className="stat-item">
            <div className="stat-value" style={{ color: dash && dash.sync_failure_count > 0 ? "var(--bp-warn)" : undefined }}>
              {dash ? dash.sync_failure_count : "—"}
            </div>
            <div className="stat-label">
              <Link href="/admin/health" className="muted">sync failures</Link>
            </div>
          </div>
          <div className="stat-item">
            <div className="stat-value" style={{ color: dash && dash.parse_failure_count > 0 ? "var(--bp-warn)" : undefined }}>
              {dash ? dash.parse_failure_count : "—"}
            </div>
            <div className="stat-label">
              <Link href="/admin/health" className="muted">parse failures</Link>
            </div>
          </div>
          <div className="stat-item">
            <div className="stat-value" style={{ color: dash && dash.tag_mutation_count > 0 ? "var(--bp-red)" : undefined }}>
              {dash ? dash.tag_mutation_count : "—"}
            </div>
            <div className="stat-label">
              <Link href="/admin/health" className="muted">tag mutations</Link>
            </div>
          </div>
        </section>

        <section className="stack" style={{ borderBlockStart: "1px solid var(--bp-rule)", paddingBlockStart: "1.5rem" }}>
          <h2 className="bp-heading" style={{ fontSize: "1.08rem" }}>RECENT ACTIVITY</h2>
          {!dash ? (
            <div className="note-line note-info small">could not load dashboard stats right now.</div>
          ) : dash.recent_activity.length === 0 ? (
            <div className="empty-state">
              <div className="empty-title">no activity yet</div>
              <p className="empty-copy">admin sign-ins, submission reviews, visibility changes, and re-index jobs appear here.</p>
            </div>
          ) : (
            <div className="table-wrapper" tabIndex={0} role="region" aria-label="Recent admin activity">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>time (utc)</th>
                    <th>action</th>
                    <th>target</th>
                    <th>admin</th>
                  </tr>
                </thead>
                <tbody>
                  {dash.recent_activity.map((log) => (
                    <tr key={log.id}>
                      <th className="mono muted" style={{ fontWeight: 400 }}>
                        {new Date(log.created_at).toISOString().replace("T", " ").slice(0, 19)}
                      </th>
                      <td data-label="action" className="mono">{log.action}</td>
                      <td data-label="target" className="mono muted">
                        {log.target_type}:{log.target_id.slice(0, 12)}
                      </td>
                      <td data-label="admin" className="mono dim">{log.admin_email}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </AdminShell>
  );
}
