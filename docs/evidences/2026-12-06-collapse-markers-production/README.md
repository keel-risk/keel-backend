# Collapse markers of every monitored asset over its full recorded history, production

**Date:** 6 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Claude collected and wrote it.
**For:** SOW 2, Deliverable 2: "markers computed for every monitored asset over its full
recorded history". The markers are on `GET /v1/asset/{id}/history` since contract 1.15.1 and on
production since tag `v0.4.0-production` (5 December). This file reads them for all 85 assets.
**Companion:** `2026-12-06-collapse-signals-production/`, the same deployment's feed and stream.

## Provenance

| Item | Value |
|---|---|
| Collected by | `python3 scripts/collapse-evidence/build.py docs/evidences/2026-12-06-collapse-markers-production`, unmodified. It reads the public API and computes no event: every marker below is what `/history` returned |
| Deployment | `raw/health.json`: `ok`, `buildRevision` `974891110aaaec2b5e7e571adbb9d6b661cad99c` (tag `v0.5.0-production`), 85 assets, latest scan ledger 65857475, methodology `1.0.8-draft` |
| Read at | 16:17:15 UTC (`raw/read-at.txt`), 343 requests spaced 1.1 s apart |
| Rule | `raw/collapse-rule.json`, as `/history` sends it: N = 4 clean readings, T = 3600 s, G = 3600 s, `docs/methodology/13-collapse-timeline.md` (DEC-030) |
| Windows | four 90 day windows per asset (the contract's maximum), from the newest ledger back to a floor of ledger 60,000,000, union taken and deduplicated (`build.py` header gives why one call is not enough) |
| Floor check | every asset's earliest returned point lies in ledgers 64385480 to 64619001, above the floor and outside the oldest window, so no history reaches below it (`assets-summary.csv`, `earliestPoint`) |
| Responses | `raw/history/`, 85 files, one per asset, unedited. `raw/assets.json` is `/v1/assets`; `raw/feed.atom` is the feed read for the check below |
| Outputs | `collapse-events.csv`, one row per event, 361 rows, every ledger and close time as sent; `assets-summary.csv`, one row per asset; `summary.json` |

## What it found

From `summary.json`:

| | |
|---|---:|
| Monitored assets | 85 |
| Assets with at least one collapse event | 57 |
| Assets with none | 28 |
| Events | 361 |
| Ongoing at the read (no exit yet) | 49 |
| Open at the start (CRITICAL at the series' first stored reading) | 46 |
| Ongoing AND open at the start | 40 |
| With a gap longer than G inside (`longGap`) | 47 |

**40 assets have been CRITICAL since Keel's first stored reading of them and have not left it.**
`openAtStart` says only that the event may have begun before that reading (DEC-030 point 7);
it does not date the start. Whether that is a property of those assets' markets or of the band
thresholds is a reading of meaning, and it is Al's.

**47 events hold a gap longer than an hour.** A gap inside an event is noted and never read as
an exit (DEC-030 point 6). The first row of `collapse-events.csv`, ACT, holds one of 389,475 s,
about 4.5 days, which is a stretch with no stored reading rather than a stretch of recovery.

## The feed agrees with the markers

`build.py`'s own check: every transition into CRITICAL on the feed (51 in its seven days) is
either the entry of an event with the same two ledgers (25) or a reading inside an event already
open (26). **None unmatched.** The feed pairs readings in SQL (`internal/store/transitions.go`)
and the markers come from `domain.CollapseEvents`, so the two are computed independently of each
other and agree. The companion file checks the other direction: every collapse event the feed
publishes is the `/history` event, 49 of 49.

## SHA-256

```
245d310698fb01a5b781cce59566c640fc359a327f36df8aab3f716d8704d23e  summary.json
2da9ed3ad5f53f4ef29f4f3251f41e7342027eac76c9e3ff274f56da317d794a  assets-summary.csv
1bff41c120fe649a5724f2b43a025c15b126e105576ece3c7f27ec228c4c061a  collapse-events.csv
5931642382d3f11ebdb7472986275c453e4c42c5f0b906446e2dfb37b2e36365  raw/assets.json
1161b1144e78f325073901c8b0da66ffb5b966780df31cdfdd6abd43907a5c46  raw/collapse-rule.json
16d7a36fac57617f27a3f6d5be7ccef715ce1de4743c0df0f0f523d16facbf45  raw/feed.atom
c937e110a1fbe0629f3c56c0b102f54857679abc632d2685a4f150d148392aa2  raw/health.json
07f1874dc6fb7e926f94790e934e358b0e30f98d778b2224f825e07d475aef41  raw/read-at.txt
a8c26b6a370036d804aa7f1c71a3f1fd59f85934fe8479e41e3845b3e118ee01  raw/history/* concatenated in sorted path order
```
