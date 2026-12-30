import { redirect } from "next/navigation";
import { AdminLoginForm } from "@/components/admin/AdminLoginForm";
import { fetchAdminServer, type AdminSessionInfo } from "@/lib/admin";

export const dynamic = "force-dynamic";

export const metadata = {
  title: "sign in",
};

export default async function AdminLoginPage() {
  const existing = await fetchAdminServer<AdminSessionInfo>("/v1/admin/me");
  if (existing) {
    redirect("/admin");
  }

  return (
    <section className="admin-login-wrap">
      <AdminLoginForm />
    </section>
  );
}
