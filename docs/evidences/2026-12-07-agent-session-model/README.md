# An agent session: a language model uses the Keel tools against production

**Date:** 7 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Claude ran the recording and wrote this file.
**For:** SOW 2, Deliverable 3: the recorded agent session. Its companion,
`2026-12-07-agent-session-production/`, called the same tools from a fixed script, which shows
the figures pass through unchanged but not that an agent used them. Al chose on 7 December to
record a session with a model as well. In this one the model chose every call.

## What happened

The model was asked a collateral analyst's three questions (`prompt.txt`): the Blend reserves
that exceed Keel's max safe collateral, USTRY's collapse events, and the band transitions the
feed published for USTRY. It had the 13 Keel tools and no other tool: it could not read a file,
run a command or search the web. It chose three calls, made them together, and answered:

| # | Tool it chose | Arguments it chose | Open | API body |
|---|---|---|---|---|
| 1 | `get_exposures` | none | 20:05:29.731 to 20:05:38.390 | 3, `/exposures` |
| 2 | `get_collapse_events` | `assetId` USTRY:GCRYUGD5... | 20:05:30.468 to 20:05:30.891 | 1, `/asset/USTRY.../history` |
| 3 | `get_band_transitions` | `asset` USTRY:GCRYUGD5... | 20:05:31.020 to 20:05:31.231 | 2, `/feed.atom?asset=USTRY...` |

**Result: PASS.** Every figure the three tools returned to the model is the bytes the API sent:

| Call | Compared | Match | SHA-256 (both sides) |
|---|---|---|---|
| 1 | `exposures`, the whole body | yes | `a305e8d117f64bee...` |
| 2 | `collapseEvents` | yes | `ca25a927d8f665e9...` |
| 2 | `collapseRule` | yes | `b8e9cbb20bf26bbd...` |
| 3 | 26 events against 26 feed entries | yes | `ac5ec45d349d21c4...` |

**The answer cites what the API sent.** It names 37 ledger sequences, and all 37 appear verbatim
in the three API bodies. It quotes methodology `1.0.8-draft`, states the pool reads lag Keel's
readings by about 1,050 ledgers, says the ten unmonitored reserves are unknown rather than safe,
and gives the three caveats of `docs/methodology/12` section 6. The full answer is at the end of
`REPORT.md`.

## Provenance

| Item | Value |
|---|---|
| Host | Claude Code 2.1.311 in print mode, `claude -p`, model `claude-opus-5-5`, 4 turns, US$0.32 (`report.json`, `host`) |
| Isolation | `--strict-mcp-config` with Keel as the only server, `--tools ""` (no built-in tools), `--setting-sources project` in an empty temporary directory, `--disable-slash-commands`. The transcript's `init` shows 13 tools, all `mcp__keel__*`, 0 skills and no hook run. The 4 plugins it counts load no tool, as the tool list shows |
| MCP server | `@keel-official/mcp@0.3.0` from npm, `gitHead` `7f4f2524`, the same package as the companion session |
| Recorder | keel-mcp `scripts/record-agent-session.ts`, with `scripts/mcp-tap.mjs` and `scripts/recording.ts`, committed as `f48659e` (keel-mcp pull request #6). `report.json` gives `recorderHead` `83a5cf43`, because the files were run before they were committed; they were committed unchanged |
| API | `https://api.keels.app/v1`, build `974891110` (`v0.5.0-production`), methodology `1.0.8-draft` on every response (`api/index.json`) |
| Recorded | 20:05:26.495 to 20:06:01.308 UTC, from Jakarta |

## How it was checked

Three records are made at once. The recording proxy keeps every body the API sent
(`api/NN.body`). A tap on the server's stdio keeps every JSON-RPC message (`mcp-messages.jsonl`):
that is where each tool's `structuredContent` is, which the host's own transcript does not hold,
because the model is shown the prose `content`. The host's stream-json transcript
(`transcript.jsonl`) holds the model id, each call the model made and its final answer.

For each call, the body it read is one of the right path, relayed while the call was open, and
whose bytes match; the calls overlapped here, so the time window alone did not decide it. The
comparison rules are the companion's (`scripts/recording.ts`): field order, number text and every
value must agree, and only the whitespace between tokens is the API's layout.

## Edits

One: the recorder's home directory is replaced by `~` in `transcript.jsonl`, `mcp-config.json`,
`report.json` and `REPORT.md`, because the host's metadata names local paths, for example its
memory directory. In `mcp-config.json` the `PATH` passed to the server reads `<inherited>`. No API
body, MCP message or word of the answer was changed.

## What this does not show

- **That the model's prose is right.** The check covers the figures the tools returned and the
  ledgers the answer names. Wording such as "USTRY's order book repeatedly gets thin enough for its
  price to be cheap to manipulate, then recovers" is the model's own reading, and Al decides what is said about any asset (for example USDx's ratio of
  about 199.7 million, still under review).
- **That another model, or the same one on another day, would choose the same calls.** A model
  session is not deterministic. Rerun with `npm run record:agent` in keel-mcp. Each run reads the
  live API and must again report PASS.
- **The tools not called.** `check_collateral_size`, `get_asset_risk` and the other pre-SOW 2
  tools were available and not used.

## SHA-256

```
f5fc18005ef4e8403b984e4f18ab8fbfa2f95249da5ff5061141f96c65387aff  api/01.body
083e85b51861b203617d2d5d54c8cb00d3f02cd403622fa55e492871685c765f  api/02.body
c0394c5b96a4570f9fa6872229fb1f900fd1765b332803ef84078413fa82e890  api/03.body
8690c3dd7641fc5da6c8bf7b2a938cac4daa2c84f17badb4be608e522bf02680  api/index.json
cc88dec26d6aa8321b3705d7c472617a76ae4ea8234e9066f58613b08c8c1905  mcp-config.json
19f3c5c89aa285e9bb0573279101a00ec168869adbcc60c4890e602c4caa4f75  mcp-messages.jsonl
79930c2d6c1c66cf39f904ebee446c5b11e7918ec3c7779bb1be7abf80891900  prompt.txt
e86db3de68103d6429a98390ae90e11a835868a19d98cbd4129e6dc4adf15847  report.json
1fc6998ff939288f7bfa84a5460dc336fb913f503616c299d4f5255f86de12a2  REPORT.md
c32c7f8711d23121013e47fccc39b5ec0a1737e0f5d151d611043fc76affc0ac  transcript.jsonl
```
