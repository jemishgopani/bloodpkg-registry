import { NextResponse } from "next/server";
import { checkUpstreamHealth, MCP_SERVER_NAME, MCP_SERVER_VERSION } from "@/lib/mcp";

export const dynamic = "force-dynamic";

export async function GET() {
  const upstreamOK = await checkUpstreamHealth();
  return NextResponse.json(
    {
      status: upstreamOK ? "ok" : "degraded",
      server: MCP_SERVER_NAME,
      version: MCP_SERVER_VERSION,
      upstream: upstreamOK ? "ok" : "unreachable",
      read_only: true,
      experimental: true,
    },
    {
      status: upstreamOK ? 200 : 503,
      headers: { "Cache-Control": "no-store" },
    },
  );
}
