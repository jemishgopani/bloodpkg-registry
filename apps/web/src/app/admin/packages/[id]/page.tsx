import { notFound } from "next/navigation";
import { AdminPackageDetailClient } from "@/components/admin/AdminPackageDetailClient";
import { AdminShell } from "@/components/admin/AdminShell";
import { fetchAdminServer, requireAdminSession, type AdminPackageDetail } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "package detail",
};

export default async function AdminPackageDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const session = await requireAdminSession();
  const { id } = await params;
  const detail = await fetchAdminServer<AdminPackageDetail>(`/v1/admin/packages/${encodeURIComponent(id)}`);
  if (!detail) notFound();

  return (
    <AdminShell email={session.email}>
      <AdminPackageDetailClient initial={detail} />
    </AdminShell>
  );
}
