# Delivery of the sprint's band transitions within 900 seconds

**Date:** 3 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Claude produced the runs and this file.
**For:** SOW 2, Deliverable 3: "every band transition observed during the sprint delivered within
the 900-second staleness target, or, if none occurs, delivery demonstrated with transitions
replayed from recorded history". The target is DEC-031 point 4: `emittedAt − ledgerClosedAt` of
the transition's later reading, at most 900 s. "The sprint" is DEC-031 4.3: later reading closed
from 2026-11-21T00:00:00Z.

## Result

| Transitions of the sprint to 2026-12-03 12:44 UTC | Count | Within 900 s | Delivery | How |
|---|---:|---:|---|---|
| Closed 2026-11-21T02:49:54Z to 2026-12-03T07:44:24Z, before any live log existed | 251 | **251** | median 22.2 s, p95 30.2 s, max 37.2 s | replay at production's read speed, `store-latency-9s/` |
| Closed from 2026-12-03T10:33:57Z, the live log's first connection | 5 | **5** | 21.4 to 40.9 s | live, `keel-delivery-log` on the host |

No transition closed between 07:44:24Z and 10:33:57Z (`raw/transitions-sprint.csv`). The live
part continues: the host's log covers every transition from 10:33:57Z on, and the Week 4 evidence
adds what it records after this date.

## Provenance

| Item | Value |
|---|---|
| Export | `raw/transitions-sprint.csv`, 256 rows, SHA-256 `77281b78d1515bd712d129681f67fa63b92bf5ebc4c2d678562df7f621dd577a` |
| How it was made | by Al on the host, 3 December 2026 around 12:45 UTC: `scripts/delivery-replay/export.sql` (store.Transitions over the sprint, `BEGIN READ ONLY`) piped into `psql` in `keel-prod-postgres`. Unedited |
| Checked against | `GET /v1/feed.atom` on production, 3 December 2026 about 11:10 UTC: all 116 transitions the feed held (26 November to 3 December) are in the export with the same ledgers, bands, close and computed times and flags, 0 differences. The export's 4 later rows postdate that fetch |
| Replay | `scripts/delivery-replay`: `internal/api` as `keel serve` runs it, behind an in-memory store that holds each transition back for its recorded storage delay. Its README says what is real and what is replayed. The runs record `repositoryHead` `be82f869` (the 0 s run) and `90615525` (the 9 s and 15 s runs). `90615525` was a local commit and was never pushed. Before this branch was pushed it was rebased twice: onto `main` after PR #23 (the revert of the collapse kinds), and on 7 December 2026 onto `main` after PR #28, where it is `42d0ce25`. **The second rebase changed the code under test**: PR #25 put collapse entries and exits back on the stream through a tail read and raised the subscriber buffer from 64 to 256 (`internal/api/signals.go`, `collapse_signals.go`). So the 9 s run was repeated on the code as merged; see "Rerun on 7 December" below |
| Live | `/srv/app/keel/delivery-log/log/2026-12-03.jsonl` on the host, read by Al: five lines, each `"resumed":false` and `"withinTarget":true`; `connections.jsonl` holds one `connected` line at 10:33:57.255Z and nothing after, so the log was connected throughout (`summarize.py`: 8386 s of 8386 s) |

## The three replay runs, and why the middle one is the result

The replay's store answers instantly, and production's does not. The transitions read
(`store.Transitions`) took **12.7 s** on production on 3 December 2026 (`EXPLAIN ANALYZE` on the
host, two sequential scans of 608,236 rows), and the stream's hub emits what a poll found only when
its read returns. So the replay was run three times:

| Run | Store read | Within 900 s | Median / p95 / max | What it shows |
|---|---|---:|---|---|
| `store-latency-0s/` | instant | 251 of 251 | 13.5 / 20.5 / 34.5 s | the floor: recorded storage delay plus the 15 s poll |
| **`store-latency-9s/`** | **9 s** | **251 of 251** | **22.2 / 30.2 / 37.2 s** | **production's speed**, within the hub's 10 s read timeout; matches the live 21 to 41 s |
| `store-latency-15s/` | 15 s | 0 of 251 | none | the hub gives each poll **10 s** (`internal/api/signals.go`); every read past it fails and nothing is emitted |

The recorded storage delay (`computedAt − ledgerClosedAt`) over the 251 had a median of 5.6 s and
a maximum of 20.3 s, so the scanner never stalled long in the sprint so far.

## Finding: the stream's margin is the read, not the 900 s

The target holds with about 860 s to spare. What is thin is the hub: its read takes 12.7 s when
measured cold and must finish within 10 s, or that poll emits nothing and the transition waits for
the next one. The live log shows polls succeeding (five deliveries, one of them two polls late at
40.9 s), most likely because the read repeated every 15 s is served from cache. The read, the
timeout and the collapse read that was held back for the same reason (PR #23 reverted PR #17)
are one piece of work: a covering index and a rewritten query, measured on data of production's
size before they reach the host.

## What this does not show

- That production emitted the 251 when they happened. No stream existed before Week 3; that is why
  the SOW's replay clause is used.
- The network between the API and a reader, for the 251. The client was on loopback. The live part
  reads through Cloudflare.
- Collapse entries and exits. The 900 s target is stated for transitions (contract, `SignalEvent`).

## Rerun on 7 December, on the code as merged

Because the rebase of 7 December brought PR #25's stream changes under the replay, the result run
was repeated on that code, from the same export, with the same flags:

```bash
go run ./scripts/delivery-replay -in docs/evidences/2026-12-03-delivery-replay-sprint/raw/transitions-sprint.csv \
  -out docs/evidences/2026-12-03-delivery-replay-sprint/rerun-2026-12-07-store-latency-9s \
  -until 2026-12-03T10:33:57Z -store-latency 9s
```

| Run | `repositoryHead` | Within 900 s | Median / p95 / max |
|---|---|---:|---|
| `store-latency-9s/`, 3 December | `90615525` | 251 of 251 | 22.2 / 30.2 / 37.2 s |
| `rerun-2026-12-07-store-latency-9s/`, 7 December 13:05 to 13:14 UTC | `92993b9c` | **251 of 251** | **22.4 / 30.4 / 37.4 s** |

`92993b9c` is this branch's head before this section was added; this section changes no code,
so the code that ran is the code here. The two runs differ by about 0.2 s throughout, which is
timing noise on the loopback and not a change in behaviour. In the replay the collapse tracker
finds no series (the replay's store holds transitions only), so the rerun proves the stream's new
code does not delay or drop transitions; it says nothing about collapse delivery, which the 900 s
target does not cover.

The 9 s store latency is kept for comparison, not because it is still production's speed: after
PR #24's covering index the transitions read is far faster on production, so 9 s is now a
pessimistic setting.

```
70fc7f65d91f14c18e7cae5adde90c71bb8731ba1a83e786880cbf4a0d8acdb7  rerun-2026-12-07-store-latency-9s/replay.csv
947e9d87655f20f5b032a1214b09f5e508e791e5b61646000b34cd388a3f6fcb  rerun-2026-12-07-store-latency-9s/REPORT.md
28c81a95bc33e0bc2b2dd597353fc3df7ff39332cb16cf2be8605334d77a0740  rerun-2026-12-07-store-latency-9s/summary.json
```
