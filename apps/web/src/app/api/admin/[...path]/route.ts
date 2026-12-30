import { NextRequest, NextResponse } from "next/server";
import { ADMIN_COOKIE_NAME } from "@/lib/admin";
import { getServerAPIBase } from "@/lib/api";

export const dynamic = "force-dynamic";

function isSameOrigin(req: NextRequest): boolean {
  const origin = req.headers.get("origin");
  if (!origin) return true;
  try {
    const reqOrigin = new URL(origin);
    const host = req.headers.get("x-forwarded-host") || req.headers.get("host") || req.nextUrl.host;
    return reqOrigin.host === host;
  } catch {
    return false;
  }
}

async function proxyAdmin(req: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  if (!path || path.length === 0 || path.some((s) => s === ".." || s === ".")) {
    return NextResponse.json({ error: { code: "bad_request", message: "invalid path" } }, { status: 400 });
  }
  if (req.method !== "GET" && !isSameOrigin(req)) {
    return NextResponse.json({ error: { code: "csrf_rejected", message: "cross-origin request blocked" } }, { status: 403 });
  }
  const token = req.cookies.get(ADMIN_COOKIE_NAME)?.value;
  if (!token) {
    return NextResponse.json({ error: { code: "unauthorized", message: "authentication required" } }, { status: 401 });
  }

  const target = `${getServerAPIBase()}/v1/admin/${path.map(encodeURIComponent).join("/")}${req.nextUrl.search}`;
  try {
    const headers: Record<string, string> = {
      Authorization: `Bearer ${token}`,
      Accept: "application/json",
    };
    const ct = req.headers.get("content-type");
    if (ct) headers["Content-Type"] = ct;

    const init: RequestInit = { method: req.method, headers, cache: "no-store" };
    if (req.method === "POST") init.body = await req.text();

    const res = await fetch(target, init);
    const text = await res.text();
    return new NextResponse(text, {
      status: res.status,
      headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
    });
  } catch {
    return NextResponse.json({ error: { code: "upstream_unavailable", message: "api unreachable" } }, { status: 503 });
  }
}

export const GET = proxyAdmin;
export const POST = proxyAdmin;
