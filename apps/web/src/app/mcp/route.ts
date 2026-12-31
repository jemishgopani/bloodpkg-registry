import { NextRequest, NextResponse } from "next/server";
import {
  checkMcpRateLimit,
  DEFAULT_PROTOCOL_VERSION,
  handleMcpRpc,
  hashClientKey,
  MCP_SERVER_NAME,
  MCP_SERVER_VERSION,
  MCP_TOOLS,
  type JsonRpcRequest,
} from "@/lib/mcp";
import { SITE_URL } from "@/lib/seo";

export const dynamic = "force-dynamic";

const MAX_BODY_BYTES = 32 * 1024;

function corsHeaders(extra?: Record<string, string>): Record<string, string> {
  return {
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version",
    "Access-Control-Expose-Headers": "Mcp-Session-Id, MCP-Protocol-Version",
    "Cache-Control": "no-store",
    ...extra,
  };
}

function clientRateKey(req: NextRequest): string {
  const raw =
    req.headers.get("cf-connecting-ip") ||
    req.headers.get("x-forwarded-for")?.split(",")[0]?.trim() ||
    "anon";
  return hashClientKey(raw);
}

export async function OPTIONS() {
  return new NextResponse(null, { status: 204, headers: corsHeaders() });
}

export async function GET() {
  return NextResponse.json(
    {
      name: MCP_SERVER_NAME,
      version: MCP_SERVER_VERSION,
      transport: "streamable-http",
      endpoint: `${SITE_URL}/mcp`,
      health: `${SITE_URL}/mcp/health`,
      docs: `${SITE_URL}/agents`,
      protocol_version: DEFAULT_PROTOCOL_VERSION,
      read_only: true,
      experimental: true,
      auth_required: false,
      tools: MCP_TOOLS.map((t) => t.name),
      note: "Unofficial, experimental, read-only package index for Blood. Send JSON-RPC 2.0 POST requests to /mcp.",
    },
    { status: 200, headers: corsHeaders() },
  );
}

export async function POST(req: NextRequest) {
  const startedAt = Date.now();
  const rl = checkMcpRateLimit(clientRateKey(req));
  if (!rl.allowed) {
    console.warn(JSON.stringify({ svc: "bloodpkg-mcp", event: "rate_limited", status: 429 }));
    return NextResponse.json(
      {
        jsonrpc: "2.0",
        id: null,
        error: { code: -32029, message: `Rate limit exceeded. Retry in ${rl.resetSeconds}s.` },
      },
      {
        status: 429,
        headers: corsHeaders({
          "Retry-After": String(rl.resetSeconds),
          "X-RateLimit-Remaining": "0",
        }),
      },
    );
  }

  const rawBody = await req.text();
  if (rawBody.length > MAX_BODY_BYTES) {
    return NextResponse.json(
      {
        jsonrpc: "2.0",
        id: null,
        error: { code: -32600, message: "Request payload exceeds 32 KB limit" },
      },
      { status: 413, headers: corsHeaders() },
    );
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(rawBody);
  } catch {
    return NextResponse.json(
      { jsonrpc: "2.0", id: null, error: { code: -32700, message: "Parse error: invalid JSON" } },
      { status: 400, headers: corsHeaders() },
    );
  }

  const rlHeaders = {
    "X-RateLimit-Remaining": String(rl.remaining),
  };

  if (Array.isArray(parsed)) {
    if (parsed.length === 0 || parsed.length > 20) {
      return NextResponse.json(
        { jsonrpc: "2.0", id: null, error: { code: -32600, message: "Batch must contain 1-20 requests" } },
        { status: 400, headers: corsHeaders(rlHeaders) },
      );
    }
    const results = await Promise.all(parsed.map((item) => handleMcpRpc(item as JsonRpcRequest)));
    const responses = results.map((r) => r.response).filter((r) => r !== null);
    const hasErr = results.some((r) => r.isError);
    if (hasErr) {
      console.warn(
        JSON.stringify({
          svc: "bloodpkg-mcp",
          event: "batch_with_error",
          count: parsed.length,
          duration_ms: Date.now() - startedAt,
        }),
      );
    }
    if (responses.length === 0) {
      return new NextResponse(null, { status: 202, headers: corsHeaders(rlHeaders) });
    }
    return NextResponse.json(responses, { status: 200, headers: corsHeaders(rlHeaders) });
  }

  const out = await handleMcpRpc(parsed as JsonRpcRequest);
  if (out.isError) {
    console.warn(
      JSON.stringify({
        svc: "bloodpkg-mcp",
        event: out.event,
        status: 200,
        error: true,
        duration_ms: Date.now() - startedAt,
      }),
    );
  }

  const protoHeaders = out.protocolVersion
    ? { ...rlHeaders, "MCP-Protocol-Version": out.protocolVersion }
    : rlHeaders;

  if (out.response === null) {
    return new NextResponse(null, { status: 202, headers: corsHeaders(protoHeaders) });
  }

  return NextResponse.json(out.response, { status: 200, headers: corsHeaders(protoHeaders) });
}
