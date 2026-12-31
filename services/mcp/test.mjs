import assert from "node:assert/strict";
import http from "node:http";
import { test } from "node:test";
import { callTool, explainSemantics, handleRPC, parseCoord } from "./index.mjs";

const SAMPLE_SHA = "635fdfc3b31d20361847ba01d5da6d3fd8193937";
const SAMPLE_PKG = {
  canonical_coord: "github:anomalyco/blood//pkg/abi",
  source_host: "github",
  owner: "anomalyco",
  repo: "blood",
  subpath: "pkg/abi",
  manifest_name: "abi",
  description: "Low-level ABI definitions",
  repo_url: "https://github.com/anomalyco/blood",
  license_spdx: "MIT",
  stars: 24989,
  is_official: true,
  is_archived: false,
  latest_ref: "v0.0.27",
  latest_sha: SAMPLE_SHA,
  latest_caps_mode: "empty_restricted",
  latest_caps: [],
  latest_has_ffi: false,
  trust_flags: [],
  tag_mutations: [],
  install_sha: `blood pkg add github:anomalyco/blood//pkg/abi@${SAMPLE_SHA}`,
  install_tag: "blood pkg add github:anomalyco/blood//pkg/abi@v0.0.27",
  latest_detail: { test_caps: [], ffi_summary: { enabled: false } },
};

function startMockAPI() {
  return new Promise((resolve) => {
    const server = http.createServer((req, res) => {
      const u = new URL(req.url, "http://127.0.0.1");
      res.setHeader("Content-Type", "application/json");
      if (u.pathname === "/v1/packages") {
        const q = u.searchParams.get("q") || "";
        if (q === "missing") {
          res.end(JSON.stringify({ total: 0, items: [] }));
          return;
        }
        if (q === "ambig") {
          res.end(
            JSON.stringify({
              total: 2,
              items: [
                { ...SAMPLE_PKG, canonical_coord: "github:a/ambig", owner: "a", repo: "ambig", subpath: "", manifest_name: "ambig" },
                { ...SAMPLE_PKG, canonical_coord: "github:b/ambig", owner: "b", repo: "ambig", subpath: "", manifest_name: "ambig" },
              ],
            }),
          );
          return;
        }
        res.end(JSON.stringify({ total: 1, items: [SAMPLE_PKG] }));
        return;
      }
      if (u.pathname === "/v1/packages/github/anomalyco/blood" && u.searchParams.get("subpath") === "pkg/abi") {
        res.end(JSON.stringify(SAMPLE_PKG));
        return;
      }
      if (u.pathname === "/v1/packages/github/acme/unpinned") {
        res.end(
          JSON.stringify({
            ...SAMPLE_PKG,
            canonical_coord: "github:acme/unpinned",
            owner: "acme",
            repo: "unpinned",
            subpath: "",
            manifest_name: "unpinned",
            latest_sha: "",
            latest_caps_mode: "omitted_all_local_none_fetched",
            latest_has_ffi: true,
            install_sha: "",
            install_tag: "blood pkg add github:acme/unpinned@main",
          }),
        );
        return;
      }
      res.statusCode = 404;
      res.end(JSON.stringify({ error: { code: "not_found", message: "not found" } }));
    });
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address();
      resolve({ server, cfg: { apiBase: `http://127.0.0.1:${addr.port}`, siteBase: "https://bloodpkg.com" } });
    });
  });
}

test("parseCoord handles canonical coords and GitHub URLs", () => {
  assert.deepEqual(parseCoord("github:anomalyco/blood//pkg/abi"), {
    host: "github",
    owner: "anomalyco",
    repo: "blood",
    subpath: "pkg/abi",
  });
  assert.deepEqual(parseCoord("https://github.com/Acme/Demo/tree/main/pkg/net"), {
    host: "github",
    owner: "acme",
    repo: "demo",
    subpath: "pkg/net",
  });
  assert.equal(parseCoord("abi"), null);
});

test("explainSemantics distinguishes pure, omitted, and ffi", () => {
  const pure = explainSemantics("empty_restricted", [], false, 0).join(" ");
  assert.match(pure, /no direct Blood host capabilities/);
  const hybrid = explainSemantics("empty_restricted", [], true, 1).join(" ");
  assert.match(hybrid, /native FFI/);
  assert.match(hybrid, /Tag mutation/);
  const omitted = explainSemantics("omitted_all_local_none_fetched", [], false, 0).join(" ");
  assert.match(omitted, /ALL host capabilities/);
});

test("MCP JSON-RPC lifecycle and all 4 read-only tools", async () => {
  const { server, cfg } = await startMockAPI();
  try {
    const init = await handleRPC({ jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2024-11-05" } }, cfg);
    assert.equal(init.result.serverInfo.name, "bloodpkg-mcp");

    const notif = await handleRPC({ jsonrpc: "2.0", method: "notifications/initialized" }, cfg);
    assert.equal(notif, null);

    const list = await handleRPC({ jsonrpc: "2.0", id: 2, method: "tools/list" }, cfg);
    assert.deepEqual(
      list.result.tools.map((t) => t.name),
      ["search_packages", "get_package", "get_install_command", "list_recent"],
    );
    assert.ok(list.result.tools.every((t) => t.annotations?.readOnlyHint === true));

    const search = await callTool("search_packages", { query: "abi", official: true, ffi: false, cap: ".Fs" }, cfg);
    assert.equal(search.items.length, 1);
    assert.equal(search.items[0].page_url, "https://bloodpkg.com/p/github/anomalyco/blood?subpath=pkg%2Fabi");

    const detail = await callTool("get_package", { target: "github:anomalyco/blood//pkg/abi" }, cfg);
    assert.equal(detail.latest_sha, SAMPLE_SHA);
    assert.equal(detail.has_ffi, false);

    const pinned = await callTool("get_install_command", { target: "abi" }, cfg);
    assert.equal(pinned.pinned, true);
    assert.equal(pinned.command, SAMPLE_PKG.install_sha);

    const fallback = await callTool("get_install_command", { target: "github:acme/unpinned" }, cfg);
    assert.equal(fallback.pinned, false);
    assert.equal(fallback.command, "blood pkg add github:acme/unpinned@main");
    assert.ok(fallback.warnings.length >= 3);

    const recent = await callTool("list_recent", { mode: "updated", limit: 5 }, cfg);
    assert.equal(recent.mode, "updated");
    assert.equal(recent.items.length, 1);

    const errResp = await handleRPC(
      { jsonrpc: "2.0", id: 3, method: "tools/call", params: { name: "get_package", arguments: { target: "ambig" } } },
      cfg,
    );
    assert.equal(errResp.result.isError, true);
    assert.match(errResp.result.content[0].text, /Multiple packages matched/);

    const missingResp = await handleRPC(
      { jsonrpc: "2.0", id: 4, method: "tools/call", params: { name: "get_package", arguments: { target: "missing" } } },
      cfg,
    );
    assert.equal(missingResp.result.isError, true);
    assert.match(missingResp.result.content[0].text, /No indexed Blood package matched/);
  } finally {
    await new Promise((r) => server.close(r));
  }
});
