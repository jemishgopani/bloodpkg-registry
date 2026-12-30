import { NextResponse } from "next/server";
import { getServerAPIBase } from "@/lib/api";

export const dynamic = "force-dynamic";

export async function GET() {
  try {
    const res = await fetch(`${getServerAPIBase()}/llms.txt`, { cache: "no-store" });
    if (!res.ok) {
      return new NextResponse("bloodpkg index temporarily unavailable\n", {
        status: res.status,
        headers: { "Content-Type": "text/plain; charset=utf-8" },
      });
    }
    const text = await res.text();
    return new NextResponse(text, {
      status: 200,
      headers: {
        "Content-Type": "text/plain; charset=utf-8",
        "Cache-Control": "public, max-age=120, stale-while-revalidate=300",
      },
    });
  } catch {
    return new NextResponse("bloodpkg api unreachable\n", {
      status: 503,
      headers: { "Content-Type": "text/plain; charset=utf-8" },
    });
  }
}
