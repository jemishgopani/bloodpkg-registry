import { NextRequest, NextResponse } from "next/server";
import { getServerAPIBase } from "@/lib/api";

export const dynamic = "force-dynamic";

async function proxy(req: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  if (!path || path.length === 0 || path[0] === "admin" || path.some((seg) => seg === ".." || seg === ".")) {
    return NextResponse.json({ error: { code: "bad_request", message: "invalid api path" } }, { status: path?.[0] === "admin" ? 404 : 400 });
  }
  const target = `${getServerAPIBase()}/v1/${path.map(encodeURIComponent).join("/")}${req.nextUrl.search}`;
  try {
    const headers: Record<string, string> = { Accept: "application/json" };
    const ct = req.headers.get("content-type");
    if (ct) headers["Content-Type"] = ct;

    const init: RequestInit = {
      method: req.method,
      headers,
      cache: "no-store",
    };
    if (req.method === "POST") {
      init.body = await req.text();
    }

    const res = await fetch(target, init);
    const body = await res.text();
    return new NextResponse(body, {
      status: res.status,
      headers: {
        "Content-Type": res.headers.get("content-type") || "application/json; charset=utf-8",
        "Cache-Control": res.headers.get("cache-control") || "no-store",
      },
    });
  } catch {
    return NextResponse.json(
      { error: { code: "upstream_unavailable", message: "bloodpkg api unreachable" } },
      { status: 503 },
    );
  }
}

export const GET = proxy;
export const POST = proxy;
