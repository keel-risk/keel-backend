# An MCP session against the production API, figures checked byte for byte

**Date:** 7 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Al ran the recording; Claude wrote this file.
**For:** SOW 2, Deliverable 3: the recorded agent session, in which the figures the new
keel-mcp tools return are the figures the public API sent. One tool per deliverable is called:
`get_exposures` (D1), `get_collapse_events` (D2) and `get_band_transitions` (D3).

## Provenance

| Item | Value |
|---|---|
| Recorded by | Al, on Al's machine, at 02:12:59 UTC, with `keel-mcp/scripts/record-session.ts` run from an empty directory: `tsx .../record-session.ts --out <this dir> --server "npx -y @keel-official/mcp@0.3.0"`. Every file here is its output, unedited, except this README |
| MCP server | `@keel-official/mcp@0.3.0` from npm, published 3 December 2026 10:04:58 UTC, `gitHead` `7f4f2524` (keel-mcp, merge of pull request #2), integrity `sha512-H9lMh5Bl1Sps...ICTaNww==`. It answered `initialize` as `keel` `0.3.0` (`session.jsonl` line 2). `report.json` gives `repositoryHead: null` because the run was outside a git checkout; the package, not a working tree, is what was tested |
| API | `https://api.keels.app/v1`, methodology `1.0.8-draft` on every response (`x-keel-methodology-version`, `api/index.json`) |
| Deployment | not read during the session. `GET /v1/health` at 02:28 UTC, 16 minutes later, gave `buildRevision` `974891110aaaec2b5e7e571adbb9d6b661cad99c` (tag `v0.5.0-production`, deployed 6 December), the same build as the two evidence files of 6 December. No deploy ran in between, but the session itself does not prove which build answered it |
| Asset | `USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC`, the script's default, no ledger window |

## How the comparison works

The script starts the MCP server as a child process over stdio, as an agent host does, with
`KEEL_API_URL` pointed at a proxy on 127.0.0.1 that forwards every request to the API and keeps
the body it relayed (`api/NN.body`). Each tool's structured result is then compared with the
bytes of the very response that tool read, not with a second request made later. The rules,
from the script's header:

| Tool | Tool side | API side |
|---|---|---|
| `get_exposures` | `structuredContent.exposures` | the whole `/exposures` body |
| `get_collapse_events` | `collapseEvents`, `collapseRule` | those members of the `/history` body, located by key |
| `get_band_transitions` | each `events[i]` | the JSON inside the feed's i-th `<content>`, XML-unescaped |

Field order, number text and every value must agree; only the whitespace between tokens is the
API's layout. Any edit, reordering or rewritten number is a mismatch, and any mismatch or tool
error makes the script exit 1.

## Result: PASS, 5 of 5

| # | Tool | Arguments | API body | Compared | Match | SHA-256 (both sides) |
|---|---|---|---|---|---|---|
| 1 | get_exposures | `{}` | `/exposures`, 26,141 bytes | the whole body | yes | `681486d7ed9a6764...` |
| 2 | get_collapse_events | USTRY | `/history?resolution=day&limit=2000`, 1,157,486 bytes | `collapseEvents` | yes | `ca25a927d8f665e9...` |
| 2 | | | | `collapseRule` | yes | `b8e9cbb20bf26bbd...` |
| 3 | get_band_transitions | USTRY | `/feed.atom?asset=...`, 46,640 bytes | 26 events, 26 feed entries | yes | `ac5ec45d349d21c4...` |
| 4 | get_band_transitions | `{}` | `/feed.atom`, 319,485 bytes | 200 events, 200 feed entries | yes | `ca3728dfcbbdb12e...` |

Full hashes of both sides are in `report.json`. Four requests, all HTTP 200, between 02:12:58.214
and 02:12:59.004 UTC. No tool call errored. `session.jsonl` holds the 11 JSON-RPC messages in
both directions: `initialize`, its answer, `notifications/initialized`, and four `tools/call`
with their results.

The USTRY history carries the collapse event of 5 December that the D3 evidence of 6 December
names (entry at ledger 65838014, exit at 65838194), so the same event is now shown on `/history`,
on the feed and stream, and through the MCP tool, with the same brackets.

## What this does not show

- **The client is a script, not a language model.** It speaks MCP over stdio exactly as an agent
  host does and calls the tools with fixed arguments; no model chose the calls or read the
  answers. Whether that is what the SOW means by "a recorded agent session" is Al's to say. If
  a model-driven session is wanted, the same proxy can sit behind any MCP host, and this file
  stays as the byte-level check.
- **The tools not compared.** keel-mcp 0.3.0 has more tools than these three
  (`check_collateral_size`, `get_asset_risk` and others). They predate SOW 2 and were not called.
- **Every row of the exposures.** The comparison proves the tool passes the API's figures
  through unchanged; it says nothing about whether those figures are right, which is the
  methodology's and the D1 evidence's job.

## Reproduce

```bash
mkdir -p /tmp/keel-session && cd /tmp/keel-session
<keel>/keel-mcp/node_modules/.bin/tsx <keel>/keel-mcp/scripts/record-session.ts \
  --out <dir> --server "npx -y @keel-official/mcp@0.3.0"
```

Run it outside the keel-mcp checkout. Inside it, `npx` resolves `@keel-official/mcp@0.3.0` to the
checkout itself, whose name and version are the same, and fails with `keel-mcp: command not found`.
A rerun reads the live API, so the bodies and hashes differ; the result must again be PASS.

## SHA-256

```
900c3034ba73ca3553bee5084830e35bd499a1dd3fc7a7d6bebca7cfee782011  REPORT.md
b1a6f765e0493d8059efae35644eafe0d79711a97afc496a50054dfa972c17a3  report.json
4f9c72c66584550dc8df9550082fa031bd2098023354feac9d0727efe600b935  session.jsonl
957642b6ea7aed03466c58455e820668145478edb1cbc95df6cdbef3f220a487  api/01.body
a73d1443806074230ce8ed28d1ea6480cdda2f3edcf55931a01903b9c22d73d5  api/02.body
083e85b51861b203617d2d5d54c8cb00d3f02cd403622fa55e492871685c765f  api/03.body
5d2d8ec3f66504340af7ea17e18ddd3f61ec44f6b64ef1e77fd20d6786a4c630  api/04.body
2204f0e370417e7f9ff42bea6e2992aa0fb24961637062bd5eae7091bfde845d  api/index.json
a1bd7105d5130e9b0f5df49d6c6d56a2d76124dac710c7666eebce22cdb98ee8  tools/01-get_exposures.json
a214fe2614dcb67e67ee94d8ba42f36fabddc74a8763dee170aa23d808890c95  tools/02-get_collapse_events.json
92c17bb4b37552debbc5ab4ec3d8682432cd7c6a7d0de893bb9f953b0322a2a7  tools/03-get_band_transitions.json
3d88c257d1ce2445642b4536f0a845fe6059924e904b345654651f88795e5746  tools/04-get_band_transitions.json
```
