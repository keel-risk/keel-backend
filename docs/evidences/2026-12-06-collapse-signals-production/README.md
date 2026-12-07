# Collapse entries and exits on the public feed and stream, production

**Date:** 6 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Claude collected and wrote it.
**For:** SOW 2, Deliverable 3, Week 3: band transitions and collapse events published per asset
on an Atom feed and a Server-Sent Events stream, both live on the public API. This file covers
the two collapse kinds, which shipped on 5 December after their first version was reverted for
the cost of its read (pull request #23, then #25). Band transitions have been live since 3
December and are counted here only beside them.
**Companion:** `2026-12-06-collapse-markers-production/`, the Deliverable 2 markers over every
monitored asset's full history, read from the same deployment the same hour.

## Provenance

| Item | Value |
|---|---|
| Deployed code | commit `97489111` (main after pull request #25), tag `v0.5.0-production`, deploy run `47552965488`, attempt 1, every job `success` (`raw/deploy-run.json`) |
| Health | `raw/health.json`: `ok`, `buildRevision` `974891110aaaec2b5e7e571adbb9d6b661cad99c`, 85 assets, latest scan ledger 65857475, methodology `1.0.8-draft` |
| Read at | 16:25:35 UTC (`raw/read-at.txt`) |
| Feed | `GET https://api.keels.app/v1/feed.atom`, HTTP 200, `raw/feed.atom` unedited, headers in `raw/feed.headers.txt` |
| Collapse-only feed | `GET .../v1/feed.atom?kind=collapse_entry,collapse_exit`, HTTP 200, `raw/feed-collapse.atom`, headers in `raw/feed-collapse.headers.txt` |
| Histories | `GET .../v1/asset/{id}/history` without a window, for the four assets with collapse events in the feed: `raw/history-<CODE>-<issuer prefix>.json` |
| Stream | `GET .../v1/stream?kind=collapse_entry,collapse_exit`, HTTP/2 200, `content-type: text/event-stream; charset=utf-8` (`raw/stream.headers.txt`), first bytes `: connected` (`raw/stream-first-bytes.txt`). The connection was cut by the client after 6 s, which is curl's exit 28 recorded in `raw/timing.txt` |
| Cross-check | `feed-matches-history.txt`, written by `scripts/collapse-evidence/feed_matches_history.py`, which compares strings and integers as sent and fetches nothing |

## What the feed holds

`raw/feed.atom` holds 199 entries, the whole of its seven day window, which is under the 200
cap: **150 `transition`, 25 `collapse_entry`, 24 `collapse_exit`**. Every one is `horizon` and
methodology `1.0.8-draft` (DEC-031 point 2).

The 49 collapse events are four assets, on ledgers 65757506 to 65854598:

| Asset | Issuer | Entries | Exits |
|---|---|---:|---:|
| USDM | `GDHDC4GB...` | 11 | 11 |
| AQUA | `GBNZILST...` | 5 | 4 |
| USTRY | `GCRYUGD5...` | 5 | 5 |
| BTC | `GDPJALI4...` | 4 | 4 |

Only four of the 57 assets with a collapse event on record appear, because the feed lists an
event by when it became KNOWN inside the last seven days. An event that opened earlier and is
still open has no entry in this window and no exit yet. The companion file records 49 events
ongoing over the whole set, 40 of them open since each series' first stored reading.

## The feed and /history agree, 49 of 49

`feed-matches-history.txt`: for each collapse event in the feed, the `/history` event with the
same entry ledger has the same `later` ledger (the marker's `at`), the same `earlier` ledger
(the marker's `after`), and the same `collapseEvent` object, member for member. **49 checked,
0 mismatched.** That is the property `docs/methodology/13-collapse-timeline.md` section 11.2
states and DEC-030 point 9 decides: the feed and the timeline give the same brackets, because
both run `domain.CollapseEvents` over the same whole series.

One of them is the USTRY reading noted on 5 December, when the Exposure Map's verdict for USTRY
moved from WITHIN to EXCEEDS: a `collapse_entry` at ledger 65838014 (13:10:12 UTC) and its
`collapse_exit` at ledger 65838194 (13:25:12 UTC). What that event means is Al's to say.

## Response times

From `raw/timing.txt`, one request each from Jakarta, not a benchmark: feed 0.221 s,
collapse-only feed 0.205 s, `/history` 1.28 s to 2.08 s per asset. The first feed request after
the deploy, which pays the tracker's whole read, happened before these were measured and is not
in this file. The pull request estimated 2 to 4 s for it; that estimate stays unmeasured.

## What this file does not show

- **Delivery within 900 seconds.** That is a separate success target with its own evidence:
  `2026-12-03-delivery-replay-sprint/` (draft, unmerged) and the delivery log on the host.
- **A collapse event delivered live on the stream.** The stream was opened and answered; no
  event arrived in its 6 seconds. Delivery of a whole round's burst, 85 of 85 entries, was shown
  on a local copy of production's shape before the merge, and is described in pull request #25.

## SHA-256

```
bd70aa0a5b93056a01a4e30f5499588df62b344ee4ca530118427bfa27637466  feed-matches-history.txt
3a5fe972b229f71f629205769854dc2b634238101a17e5962ab68d88aa47f89b  raw/deploy-run.json
28304cc25fe50cde0d65c1f2c89c56885f40fa8de8de6a01468b6bdbd6f8f24b  raw/feed-collapse.atom
7512d59d9e0fd8b9a7c7b8beefd9507d8528f3c67c30fad2efc4469bb2c652f6  raw/feed-collapse.headers.txt
16d7a36fac57617f27a3f6d5be7ccef715ce1de4743c0df0f0f523d16facbf45  raw/feed.atom
a9554bffd0fb8f884089b9b045262f3ff37aa113ffbc28ee1a872be5a1097f92  raw/feed.headers.txt
c937e110a1fbe0629f3c56c0b102f54857679abc632d2685a4f150d148392aa2  raw/health.json
e85838dfe50c20cd11e70797441f8baf80897cec58c2360d00dbc3bf89168d93  raw/history-AQUA-GBNZILST.json
f92ddb018cc09a919ce4f35f55d3b46460623c57baf955605d97643d9e007949  raw/history-BTC-GDPJALI4.json
142cec403a1e7cc45a709fc148f552189bd00599bc92b19cfa1af5cc61f15581  raw/history-USDM-GDHDC4GB.json
70307adcce655b1aefdef77e9416cb7eaba1e4f218d1748e5528de0cb8b338dd  raw/history-USTRY-GCRYUGD5.json
8d446116d29b67a26f131e9f93835cc9d83a405ffb36802e7d4ce9115bd1b90f  raw/read-at.txt
ad063653d9e3016097f79a5f4b01b2115996a49f45d6c731724ea65acc3c90d1  raw/stream-first-bytes.txt
1eee3c1b1f756664c9ca096c10bc2e535ebcc6a7b9b6916ac50485b16fe64c8b  raw/stream.headers.txt
45ec9a45568c521fe5dde99a1ac8c2ab98cc327578f591aaf0a8c8c3b9e80d3a  raw/timing.txt
```
