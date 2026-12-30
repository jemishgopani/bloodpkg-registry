import { NextRequest, NextResponse } from "next/server";
import { ADMIN_COOKIE_NAME } from "@/lib/admin";
import { getServerAPIBase } from "@/lib/api";
import { isSameOriginRequest } from "@/lib/csrf";

export const dynamic = "force-dynamic";

export async function POST(req: NextRequest) {
  if (!isSameOriginRequest(req)) {
    return NextResponse.json({ error: { code: "csrf_rejected", message: "cross-origin request blocked" } }, { status: 403 });
  }
  const body = await req.text();
  try {
    const upstream = await fetch(`${getServerAPIBase()}/v1/admin/auth/verify`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body,
      cache: "no-store",
    });
    const data = await upstream.json().catch(() => null);
    if (!upstream.ok || !data?.token) {
      return NextResponse.json(
        data ?? { error: { code: "invalid_code", message: "invalid sign-in code" } },
        { status: upstream.status || 401, headers: { "Cache-Control": "no-store" } },
      );
    }

    const res = NextResponse.json(
      { email: data.email, expires_at: data.expires_at },
      { status: 200, headers: { "Cache-Control": "no-store" } },
    );
    const isSecure = req.nextUrl.protocol === "https:" || req.headers.get("x-forwarded-proto") === "https";
    res.cookies.set(ADMIN_COOKIE_NAME, data.token, {
      httpOnly: true,
      sameSite: "lax",
      secure: isSecure,
      path: "/",
      maxAge: 7 * 24 * 60 * 60,
    });
    return res;
  } catch {
    return NextResponse.json({ error: { code: "upstream_unavailable", message: "api unreachable" } }, { status: 503 });
  }
}
