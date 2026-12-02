# Blend v2 exposure in production: `GET /v1/exposures` on api.keels.app

**Date:** 2 December 2026 (UTC; 3 December in Jakarta)
**Zone:** `docs/evidences/` (YELLOW)
**Status:** Reviewed by Al by checking through the VPS to make sure all running on the production servers.
**For:** SOW 2, Deliverable 1. Requirement 10, the read-only endpoint, now answering on the
public API, and requirement 14, every pool's reserves beside Keel's depth figures at a stated
ledger, read as every factory pool (statement 01 section 4).
**Follows:** `2026-12-01-blend-exposure-sprint-start/`, which read the LOCAL store. This file
reads production, which holds 85 monitored assets where the local store held 8, so its row set
differs.

## Provenance

| Item | Value |
|---|---|
| Deployed code | commit `030b584c` (main after pull request #5), tag `v0.1.0-production`, the first deploy from `keel-risk/keel-backend`. Deploy workflow run `46935736538`, attempt 4, every job `success`, deploy job finished 18:38:52 UTC. `raw/deploy-run.txt` |
| Contract | 1.14.0 on `main`. `/v1/exposures` is unchanged since 1.13.0 |
| Pool readings | written by the `keel-blend` service (`keel blend -interval 6h`, `docker-compose.prod.yml`) on its first pass after the deploy: 12 factory pools, ledgers 65790121 to 65790125 |
| Keel figures | the production store, written by `keel-scan`; Keel ledgers 65790310 to 65790323 on the rows below |
| Response | `GET https://api.keels.app/v1/exposures`, HTTP 200, read between 19:04:12 and 19:04:20 UTC (`raw/read-at.txt`). Headers in `raw/exposures.headers.txt`: `x-keel-methodology-version: 1.0.8-draft`, `x-keel-staleness-seconds: 3`. `raw/exposures.json` is the body unedited |
| Health at the same time | `raw/health.json`: `ok`, `buildRevision` `030b584c...`, 85 assets |
| Flattened | `exposures-by-pool.csv`, 53 rows, one per (asset, pool), written by `scripts/blend-exposure-evidence/flatten.py`, which copies strings and does no arithmetic |

SHA-256 of the files:

```
65710b6d65487d76d3103ddc8f8fac39fc8514507f072aca15ebc59eb180ef18  raw/exposures.json
1025648a152052bec90659b1547c1d2308aa73d90c49f3fa987906d62bbfce3b  raw/health.json
5ffdef2e086b6c02ae4d1b0f37e8ede2eafe17a8d3e4494be6d867851d646846  raw/exposures.headers.txt
0654c47b455e62eb732165df834612dfc9f585a28cc81bbd0b795ee477e5a52a  raw/deploy-run.txt
9c5af00bb47b64bed596aa1007a272402f774978a2ca0924db89d9cf5c8422b4  raw/health-during-scan.txt
24399d3dfa4ee25961246ee62fbb52413652edca403833181298af1b319ca8b1  exposures-by-pool.csv
```

## The verdicts

Rounded here for reading; full values are in the CSV and the JSON.

| Asset | Contract | Pools | Supplied (units) | Exposure (USDC) | `C_max` (USDC) | Verdict | `ratioA` | Binding term | Keel ledger | Pool ledgers | `ledgerGap` |
|---|---|---:|---:|---:|---:|---|---:|---|---:|---|---:|
| AQUA | `CAUIKL3I...` | 2 | 1,506,687.05 | 304.62 | 4,475.98 | WITHIN | 0.068056 | MANIPULATION | 65790310 | 65790123 to 65790125 | 187 |
| EURC | `CDTKPWPL...` | 4 | 74,557.73 | 80,648.64 | 60,919.60 | **EXCEEDS** | 1.323854 | MANIPULATION | 65790312 | 65790122 to 65790125 | 190 |
| USDGLO | `CB226ZOE...` | 2 | 669.97 | 671.64 | 31.89 | **EXCEEDS** | 21.060032 | LIQUIDATION | 65790321 | 65790123 to 65790125 | 198 |
| USDx | `CDIKURWH...` | 1 | 736.03 | 743.39 | 0.000003978 | **EXCEEDS** | 186,875,731.692308 | MANIPULATION | 65790322 | 65790124 | 198 |
| USTRY | `CBLV4ATS...` | 7 | 691.10 | 747.99 | 69,290.40 | WITHIN | 0.010796 | MANIPULATION | 65790322 | 65790121 to 65790125 | 201 |
| XLM | `CAS3J7GY...` | 10 | 699,436,174.25 | 85,554,368.37 | 87,057.09 | **EXCEEDS** | 982.738615 | LIQUIDATION | 65790323 | 65790121 to 65790125 | 202 |

`coverageCounts`: 6 monitored, 1 quote asset (USDC, `CCW67TSZ...`, 39,395,215.57 units over 8
pools, no verdict by definition), 10 not monitored. Every row carries `CHOSEN_NOT_CALIBRATED` and
`PATH_PAYMENTS_AND_CEX_NOT_COUNTED`; USDGLO and XLM also carry `LIQUIDATION_TERM_ONLY`.

**Against the local file of 1 December.** USDGLO and USDx are new rows because production
monitors them and the local store did not; PYUSD, monitored locally, is not monitored here.
USTRY reads WITHIN, where the local store read EXCEEDS with `C_max` 20 USDC on 1 December. The
two stores are scanned separately, and this file does not establish whether the USTRY book
recovered or the two read different books; the 1 December file left its cause and duration open
and this does not close them.

## Three things the reviewer should check

1. **USDx.** `C_max` is 0.000003978 USDC and the binding term is manipulation, so the ratio is
   about 187 million. Mechanically that is the rule doing what `12` says: exposure over a capacity
   of nearly nothing. Whether the USDx order book really allows its price to be moved for almost
   nothing is a reading of the market, not of the rule, and should be checked against the book
   before this row is quoted. USDx is also one of the three FxDAO routes marked `unsupported` in
   the oracle classification.
2. **`ledgerGap` grows between Blend passes.** The pools were read once, on the first pass after
   the deploy; `keel-scan` writes a new Keel ledger every round. So the gap is 187 to 202 ledgers
   about 25 minutes after the pass, and it will grow to roughly 4,300 ledgers (six hours at about
   five seconds a ledger) just before the next pass. That is the cost of the six hour cadence Al
   chose on 3 December 2026, and every row shows it rather than hiding it (DEC-025 section 3.2).
3. **`/v1/health` reads `degraded` while a scan round runs.** `raw/health-during-scan.txt`:
   `ok` at 18:39:25, `degraded` with `latestScanAt` null from 18:40:24 to 18:42:29, `ok` again at
   18:42:45 with `latestScanAt` 18:42:44. `internal/api/api.go` marks the status `degraded`
   whenever the newest scan run row has no finish time, and an in-flight round has none, so this
   is the code's stated behaviour rather than a fault. **Observed for one round**, the first one
   after the deploy; that every round does the same is an inference from the code, and at four
   rounds an hour of about three minutes each it would read `degraded` roughly a fifth of the
   time. It is the likeliest explanation of the unexplained production `degraded` recorded on
   1 December. It matters for Deliverable 3, whose consumers read this endpoint.

## What this does not establish

- That every active pool at sprint start (21 November 2026) is covered. The census reads the
  factory's `deploy` events through 4 November; the RPC event window reaches back about seven
  days. A pool deployed between 4 and about 23 November is not ruled out by anything in the
  repository. On 2 December 2026 the stellar.expert API the census used answered HTTP 402,
  Payment Required, so it could not be re-read; Hubble is the remaining independent source.
- The dashboard. keel-frontend pull request #15 is open and is not deployed.
- That the six hour cadence holds. One pass is observed here, not a schedule.
- `suppliedUnits` is an upper bound on collateral (DEC-025, D1), and the thresholds behind
  `C_max` are chosen, not calibrated (`08-collateral.md`).
