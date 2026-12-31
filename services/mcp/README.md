# bloodpkg-mcp

Read-only [Model Context Protocol (MCP)](https://modelcontextprotocol.io) server wrapping the public [bloodpkg.com](https://bloodpkg.com) `/v1` API.

> **Experimental:** Unofficial community index for the Blood programming language (`anomalyco/blood`). Index-only — no package hosting, no package execution, no write/mutation tools, and no authentication required. Always inspect source code, `caps`, and native `ffi` before installing.

## Hosted MCP (No Local Setup)

Use the publicly hosted, read-only Streamable HTTP endpoint directly:

- **Endpoint:** `https://bloodpkg.com/mcp`
- **Health check:** `https://bloodpkg.com/mcp/health`
- **Setup guides:** [bloodpkg.com/agents](https://bloodpkg.com/agents#setup)

### Operating the Hosted MCP

The hosted handler lives in `apps/web/src/app/mcp/route.ts` (logic in `apps/web/src/lib/mcp.ts`) and health check in `apps/web/src/app/mcp/health/route.ts`.

| Variable | Default | Purpose |
|---|---|---|
| `BLOODPKG_API_URL` | `https://api.bloodpkg.com` | Upstream Go API base URL |
| `NEXT_PUBLIC_SITE_URL` | `https://bloodpkg.com` | Canonical web URL for `page_url` links |
| `MCP_RATE_LIMIT_PER_MIN` | `60` | Per-isolate fixed-window limit per hashed client key (max `600`) |

- Only read-only `GET` requests are forwarded to `/v1/*`; no admin or write endpoints are exposed.
- Request payloads are capped at `32 KB` and upstream requests time out after `10s` (`5s` for `/mcp/health`).
- Error logs record only `{ svc, event, status, duration_ms }` — never raw IP addresses, headers, cookies, or secrets.
- On Cloudflare Workers, the in-memory limiter is per-isolate; add a Cloudflare WAF Rate Limiting rule on `/mcp` for global edge enforcement.

## Local Stdio MCP (Optional)

- Node.js `>= 18` (zero external dependencies; no `npm install` needed)

## Exposed Tools (Read-Only)

| Tool | Description |
|---|---|
| `search_packages` | Search packages with optional `official`, `ffi`, `cap`/`caps`, `caps_mode`, and `limit` filters. |
| `get_package` | Fetch metadata, `caps`, native `ffi` summary, latest ref, exact commit SHA, license, and semantics notes by coordinate, GitHub URL, or unambiguous name. |
| `get_install_command` | Return a SHA-pinned `blood pkg add` command when a 40-char commit SHA is available, or clearly report a mutable tag/branch fallback with warnings. |
| `list_recent` | List recently updated (`mode: "updated"`) or newly created (`mode: "newest"`) packages. |

## Running Locally

```bash
node services/mcp/index.mjs
```

Environment variables (optional):

| Variable | Default | Purpose |
|---|---|---|
| `BLOODPKG_API_URL` | `https://api.bloodpkg.com` | Absolute bloodpkg API base URL |
| `BLOODPKG_SITE_URL` | `https://bloodpkg.com` | Absolute web base URL used for `page_url` links |

## Adding to MCP Clients

Replace `/path/to/bloodpkg-registry` with your local clone path.

### Generic `mcpServers` config (Claude Desktop, Cursor, Windsurf, etc.)

```json
{
  "mcpServers": {
    "bloodpkg": {
      "command": "node",
      "args": ["/path/to/bloodpkg-registry/services/mcp/index.mjs"],
      "env": {
        "BLOODPKG_API_URL": "https://api.bloodpkg.com",
        "BLOODPKG_SITE_URL": "https://bloodpkg.com"
      }
    }
  }
}
```

### VS Code (`.vscode/mcp.json`)

```json
{
  "servers": {
    "bloodpkg": {
      "type": "stdio",
      "command": "node",
      "args": ["/path/to/bloodpkg-registry/services/mcp/index.mjs"],
      "env": {
        "BLOODPKG_API_URL": "https://api.bloodpkg.com",
        "BLOODPKG_SITE_URL": "https://bloodpkg.com"
      }
    }
  }
}
```

## Testing

```bash
cd services/mcp && npm test
```

## Notes

- Only `GET` requests are issued to `BLOODPKG_API_URL`, with a 10-second timeout.
- No packages are downloaded, built, or executed.
- Flat package names that match multiple repositories return a disambiguation error listing canonical coordinates instead of guessing.
