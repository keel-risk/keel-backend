# Blend v2 pool coverage: which deployment dates are proven, and the gap that is not

**Date:** 7 December 2026 (UTC)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 8 December 2026. Claude collected and wrote it. Section 5, added 9 December
2026, records the Hubble read that Al ran and that closes the gap.
**For:** SOW 2, Deliverable 1 success target "all active Blend v2 pools at sprint start covered,
with the pool count recorded in Week 1", read as every factory pool (statement 01 section 4).
The audit scores it 0.75 because a pool deployed between the census and the first RPC window
on record is not ruled out. This file states that window exactly and gives the one read that
closes it.

## 1. The result in one paragraph

Every pool the factory deployed up to 4 November 2026, 09:28 UTC, is in the census (12), and
**no pool was deployed from about 22 November 2026, 13:18 UTC, to 7 December 2026, 02:18 UTC**.
The 12 census pools are all still pools by the factory's own getter. **From 4 to about
22 November nothing is proven either way**, because Soroban RPC keeps events about seven days
and the census source, stellar.expert, now refuses unpaid requests. Hubble, SDF's public
BigQuery copy of the ledger, holds the whole history; section 4 is the query.

**Closed on 9 December 2026 (section 5).** Hubble's whole history of the factory holds exactly
the 12 census pools and no other, its last factory event is the deployment of 26 August 2026,
and Hubble holds every ledger from 4 to 23 November. So no pool was deployed in the gap, and the
target is proven for every date from the factory's first event to about 9 December 2026.

## 2. What was run today

```bash
cd keel-mcp && node ../keel-backend/docs/evidences/2026-12-07-blend-pool-coverage/check.mjs
```

Read only: `getHealth`, `getEvents` and simulated calls against `https://mainnet.sorobanrpc.com`.

| Check | Result | File |
|---|---|---|
| RPC event window | ledgers 65743588 (30 November, 02:00:40 UTC) to 65864547 (7 December, 02:18:06 UTC), 120,960 ledgers | `raw/health.json` |
| Every factory event in it, any topic | **0** | `raw/factory-events.json` |
| Factory `is_pool` for each census pool | **12 of 12 true**, ledger 65864548 | `raw/is-pool.json` |
| `is_pool` for two contracts that are not pools (the factory, the native XLM contract) | **2 of 2 false**, so the getter discriminates and the 12 trues mean something | `raw/is-pool.json` |

`is_pool` proves membership, not completeness: the factory has no function that lists its pools,
so a pool the census lacks cannot be found by asking the factory.

## 3. The windows on record

Each `keel blend` run logs `discover: N deploy event(s) in the RPC window`. A run reads back to
the RPC's oldest ledger, about 120,960 ledgers (seven days) before it.

| Source | Reaches back to | Up to | Deploys |
|---|---|---|---:|
| Census, stellar.expert index (`2026-11-04-blend-v2-pool-census/`) | the factory's first event | ledger 65299698, 4 Nov 09:28 UTC | 12 |
| *nothing on record* until section 5 | **ledger 65299699** | **about ledger 65613704, 22 Nov** | **0, by Hubble (section 5)** |
| `2026-11-29-blend-exposure-first-run/raw/blend-run.log` | about ledger 65613705, 22 Nov 13:18 UTC (estimated) | ledger 65734665, 29 Nov | 0 |
| `2026-11-30-blend-pool-recount-sprint-start/raw/keel-blend-dry-run.txt` | about 23 Nov | ledger 65756072, 30 Nov 19:21 UTC | 0 |
| `2026-12-01-blend-exposure-sprint-start/raw/blend-run.log` | about 24 Nov | ledger 65761900, 1 Dec | 0 |
| This file, `raw/factory-events.json` | ledger 65743588, 30 Nov 02:00 UTC | ledger 65864547, 7 Dec 02:18 UTC | 0 |

**The 22 November boundary is an estimate.** The 29 November log does not print the window's
oldest ledger. It is computed as 65734665 minus today's window of 120,960 ledgers, at today's
average close time of 5.009 s, and it assumes the RPC held a full window that day. The 23
November run named in `sow-2-d1-week1-01-pool-reader.md` item 6 also found 0 events, but its
output was not kept, so it is not counted here.

**A correction to the decision sheet.** `sow-2-d1-week1-05-decision-sheet.md` (the row for D1's
"sprint start" target) says the weekly pass of E3 closes the 4 to 23 November gap. It cannot:
the weekly pass, now the six-hourly `keel-blend` service, reads the same seven-day RPC window,
so it keeps the record continuous from here on and never reaches back. Only a full-history
index closes the gap. The decision sheet is kept as written; this file is the correction.

## 4. What closes the gap: one Hubble query (Al)

1. Open https://console.cloud.google.com/bigquery with a Google account (the free sandbox is
   enough).
2. Paste `hubble-factory-events.sql` and look at the bytes estimate before running.
3. Run it, then **Save results > CSV (local file)** to `raw/hubble-factory-events.csv`.
4. From the repository root: `python3 docs/evidences/2026-12-07-blend-pool-coverage/compare_hubble.py`

The query returns every factory event over the whole history, not only `deploy`, so it does
not rely on the census's topic choice either. The script prints every deploy with its ledger
and close time and exits 0 only if Hubble's pools are exactly the census's 12. Any extra pool is
printed as `EXTRA` with its ledger, which tells at once whether it fell in the gap.

Exit 0 makes the target proven for every date from the factory's first event to the end of
Hubble's data, independently of stellar.expert. An `EXTRA` line is a finding for Al, and
`keel blend -seed` would need that pool added.

The column names follow stellar-etl's `history_contract_events` and were not run here, because
this machine has no BigQuery access. If BigQuery rejects one, the schema tab of the table gives
the current name.

## 5. The Hubble read, 9 December 2026 (Al)

Al ran both queries in the BigQuery console and saved each result unedited:

| Query | Result | File |
|---|---|---|
| `hubble-factory-events.sql` | 81 factory events, ledgers 56615428 (14 April 2025) to 64139127 (26 August 2026) | `raw/hubble-factory-events.csv` |
| `hubble-ledger-completeness.sql` | 4 to 23 November: ledgers 65292873 to 65638470, **345,598 of 345,598**. Since 1 December: 65759419 to 65891470, **132,052 of 132,052** | `raw/hubble-ledger-completeness.csv` |

`compare_hubble.py`, unmodified, on the first file (`raw/compare-hubble-output.txt`): **12 pools
in Hubble, 12 in the census, 0 extra, 0 missing**, exit 0. Every deployment has the ledger and
date the census gives.

**Why the second query.** The first file ends on 26 August 2026. That would also be its last
row if Hubble had no data for November. The second shows Hubble holds every ledger of the gap
with no hole, ledger sequences being consecutive, and runs to about the day it was read. So no
factory event in the gap means none happened.

**What the 81 rows are.** The query has no event-type column, so Hubble's diagnostic events are
in it beside the contract events: 24 `deploy` rows (each deployment appears twice, once as the
contract event and once as its diagnostic copy, with the same pool), 12 `fn_return` of `deploy`,
12 `fn_call` of each new pool's `__constructor`, one `fn_return` of the factory's own
`__constructor` (its first row, ledger 56615428), and 32 `fn_return` of `is_pool` calls made by
other contracts. The script counts only rows whose first topic is `deploy` and takes each pool
once, so the copies do not change the count. One row is `successful` false: an `is_pool` return
inside a failed transaction at ledger 58366125 (7 August 2025), not a deployment.

**Independence.** Hubble is built by SDF from the ledger archive. It shares no code or index with
stellar.expert, the census source, or with Soroban RPC, which sections 2 and 3 read. The bytes
each query processed were not recorded.

## SHA-256

```
eb4f9101d5d99a9142c2662ebfd2aa7784e6cbddab5af5e7a35c5eea2f2e5444  raw/factory-events.json
950715e7ff1f8c7d87b468d7d0f6adfa02a0cb1f82f10fabbb1c70dfc36d385f  raw/health.json
3cdc76fee3b805bdab4721f73ee228cb361f3726b780e9862e92d1cf2125ad90  raw/is-pool.json
dbfb78fa86370b075f97dca783d65ed4fac1cb36104f7100b047fd2dc81ededf  check.mjs
2561ca99df7f46df917580d85c7e15b99513850813b5d50e8cb5f6dc61bc9ced  hubble-factory-events.sql
83799c9d2a77256d9a28a05a9b00b7cbde9a9afc2e67127b21bcbe3f4c428898  compare_hubble.py
4735b76592a48c644f4fda57feb4b3754de9c4d837be704e210cd444c5ba6ddd  hubble-ledger-completeness.sql
caca43d575ccafb8b68db4dd49166a0eb05db1e44f99e18ed92d75a6f6c38606  raw/hubble-factory-events.csv
7d8d18db39fece8fab95bc38d01ac93e894e9df3f8490ca1f6ecf2188c66d732  raw/hubble-ledger-completeness.csv
dd52767a40ba8c0489b3409a1dfd10a3024f76c358a0e79862d46389383721bb  raw/compare-hubble-output.txt
```
