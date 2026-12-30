import { NextRequest, NextResponse } from "next/server";
import { getServerAPIBase } from "@/lib/api";
import { isSameOriginRequest } from "@/lib/csrf";

export const dynamic = "force-dynamic";

export async function POST(req: NextRequest) {
  if (!isSameOriginRequest(req)) {
    return NextResponse.json({ error: { code: "csrf_rejected", message: "cross-origin request blocked" } }, { status: 403 });
  }
  const body = await req.text();
  try {
    const res = await fetch(`${getServerAPIBase()}/v1/admin/auth/request`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body,
      cache: "no-store",
    });
    const text = await res.text();
    return new NextResponse(text, {
      status: res.status,
      headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
    });
  } catch {
    return NextResponse.json({ error: { code: "upstream_unavailable", message: "api unreachable" } }, { status: 503 });
  }
}
