import { NextRequest, NextResponse } from "next/server";
import { ADMIN_COOKIE_NAME } from "@/lib/admin";
import { getServerAPIBase } from "@/lib/api";
import { isSameOriginRequest } from "@/lib/csrf";

export const dynamic = "force-dynamic";

export async function POST(req: NextRequest) {
  if (!isSameOriginRequest(req)) {
    return NextResponse.json({ error: { code: "csrf_rejected", message: "cross-origin request blocked" } }, { status: 403 });
  }
  const token = req.cookies.get(ADMIN_COOKIE_NAME)?.value;
  if (token) {
    try {
      await fetch(`${getServerAPIBase()}/v1/admin/auth/logout`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
        cache: "no-store",
      });
    } catch {
      // Clear local cookie even if upstream is unreachable.
    }
  }
  const res = NextResponse.json({ status: "ok" }, { status: 200, headers: { "Cache-Control": "no-store" } });
  res.cookies.set(ADMIN_COOKIE_NAME, "", {
    httpOnly: true,
    sameSite: "lax",
    path: "/",
    maxAge: 0,
  });
  return res;
}
