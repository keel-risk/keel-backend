# Blend v2 pools: stored reserve readings beside Keel's own figures

**Date:** 24 November 2026
**Zone:** `docs/evidences/` (YELLOW)
**For:** SOW 2, Deliverable 1, evidence item "every pool's reserves next to Keel's depth at a stated ledger".
**Status:** SUPERSEDED by `2026-11-29-blend-exposure-first-run/`. Kept as written.

## What this is, and what it deliberately is not

Two columns of facts, each with its own ledger: what the pools hold (read from Soroban RPC by `keel blend`, stored in `blend_reserve_readings`) and what Keel says about the same asset (the public API, `/v1/assets`). **It computes no ratio and states no verdict.** The comparison rule (`docs/methodology/12-exposure-comparison.md`) is a draft, and `CLAUDE.md` says no comparison is written before its expected values exist in `testdata/fixtures`. So the exposure in USDC is not computed here, and nothing here may be read as `EXCEEDS` or `WITHIN`.

## Provenance

| Item | Value |
|---|---|
| Pool readings | latest stored reading of each of the 12 factory pools, ledgers 65645424 to 65645432, methodology `1.0.8-draft` |
| Keel figures | `https://api.keels.app/v1/assets`, each asset at its own `ledgerSeq` (65645544 to 65645559), methodology `1.0.8-draft` |
| Gap | for the reserves with supply, the Keel readings are 113 to 134 ledgers newer than the pool readings. The gap is shown and never adjusted (DEC-025, D3) |
| Mapping of reserve to asset | the reader's own coverage report, `raw/coverage.txt` |
| Rebuild | `python3 scripts/blend-exposure-evidence/build.py docs/evidences/2026-11-24-blend-pools-beside-keel-depth` (needs the local Postgres with readings stored; the Keel columns will then be newer) |

Files: `pools-beside-depth.csv` (all 53 reserve rows), `raw/db-export.txt` (the query result), `raw/assets.json` (the API response), `raw/coverage.txt`.

## What the numbers say, and do not say

- 53 reserve rows in 12 pools; **28 hold supply**. Keel has a figure for **13** of them and none for **15** (statement 02 governs those: shown with a reason, never blank and never zero).
- **No pool is in an active status.** Every pool here is `setup`, `on-ice`, `frozen`, `admin on-ice` or `admin frozen`, so the supplied amounts are positions in markets that cannot lend now.
- `supplied` is total supplied and an **upper bound** on collateral (DEC-025, D1 and section 2): a reserve's `b_supply` includes supply no user has enabled as collateral. It is in units of the asset and rounded down from bTokens, as the pool contract does.
- `Keel max safe collateral` is Keel's `maxSafeCollateral`, in USDC, for the whole market of that asset. It is an aggregate, so it is not comparable row by row with one pool's supply. The rule compares it with the sum over pools, which is why no row-level ratio appears here.
- The Keel parameters behind it are chosen, not calibrated (`08-collateral.md`).

## The 28 reserves with supply

| Pool | Pool status | Pool ledger | Reserve | Supplied (asset units) | Keel mid price (USDC) | Keel max safe collateral (USDC) | Keel ledger |
|---|---|---|---|---|---|---|---|
| `CAE7QVOM` | admin frozen | 65645425 | CETES | 610.8425 | no Keel figure | no Keel figure |  |
| `CAE7QVOM` | admin frozen | 65645425 | USTRY | 35.2388 | 1.081417 | 68,664.32 | 65645557 |
| `CAE7QVOM` | admin frozen | 65645425 | native | 231.3145 | 0.128225 | 134,451.57 | 65645559 |
| `CAE7QVOM` | admin frozen | 65645425 | oUSD | 190,000.0055 | no Keel figure | no Keel figure |  |
| `CAJJZSGM` | on-ice | 65645426 | EURC | 73,860.8567 | 1.085784 | 57,316.93 | 65645547 |
| `CAJJZSGM` | on-ice | 65645426 | USDC | 39,687,219.2376 | no Keel figure | no Keel figure |  |
| `CAJJZSGM` | on-ice | 65645426 | native | 698,778,738.0285 | 0.128225 | 134,451.57 | 65645559 |
| `CBYOBT7Z` | frozen | 65645429 | EURx | 25.4108 | no Keel figure | no Keel figure |  |
| `CBYOBT7Z` | frozen | 65645429 | GBPx | 42.4939 | no Keel figure | no Keel figure |  |
| `CBYOBT7Z` | frozen | 65645429 | USDx | 651.2034 | 1.010000 | 0.00 | 65645557 |
| `CBYOBT7Z` | frozen | 65645429 | native | 2,725.0241 | 0.128225 | 134,451.57 | 65645559 |
| `CC4HHXPK` | on-ice | 65645429 | SolvBTC | 0.0020 | no Keel figure | no Keel figure |  |
| `CC4HHXPK` | on-ice | 65645429 | USDC | 12.3271 | no Keel figure | no Keel figure |  |
| `CC4HHXPK` | on-ice | 65645429 | xSolvBTC | 0.0001 | no Keel figure | no Keel figure |  |
| `CCCCIQSD` | on-ice | 65645431 | AQUA | 1,703,318.2766 | 0.000211 | 4,469.99 | 65645544 |
| `CCCCIQSD` | on-ice | 65645431 | CETES | 30,964.7730 | no Keel figure | no Keel figure |  |
| `CCCCIQSD` | on-ice | 65645431 | EURC | 777.7673 | 1.085784 | 57,316.93 | 65645547 |
| `CCCCIQSD` | on-ice | 65645431 | PYUSD | 1,290.6707 | no Keel figure | no Keel figure |  |
| `CCCCIQSD` | on-ice | 65645431 | USDC | 42,109.1569 | no Keel figure | no Keel figure |  |
| `CCCCIQSD` | on-ice | 65645431 | USDGLO | 669.9656 | 1.002500 | 30.95 | 65645556 |
| `CCCCIQSD` | on-ice | 65645431 | USTRY | 36.6800 | 1.081417 | 68,664.32 | 65645557 |
| `CCCCIQSD` | on-ice | 65645431 | native | 657,397.4606 | 0.128225 | 134,451.57 | 65645559 |
| `CDMAVJPF` | admin frozen | 65645432 | CETES | 108,798.3619 | no Keel figure | no Keel figure |  |
| `CDMAVJPF` | admin frozen | 65645432 | TESOURO | 3,157.3338 | no Keel figure | no Keel figure |  |
| `CDMAVJPF` | admin frozen | 65645432 | USDC | 5,474.8839 | no Keel figure | no Keel figure |  |
| `CDMAVJPF` | admin frozen | 65645432 | USTRY | 619.1792 | 1.081417 | 68,664.32 | 65645557 |
| `CDMAVJPF` | admin frozen | 65645432 | native | 8,135.3457 | 0.128225 | 134,451.57 | 65645559 |
| `CDZVHCO7` | admin on-ice | 65645432 | wPT-steakUSDC(USDC)-2026/11/02 | 10.0000 | no Keel figure | no Keel figure |  |

A reserve shown as `C...` followed by two dots has no symbol on record. The others read "no Keel figure" because Keel does not monitor the asset.

## What this does not establish

- It does not say any pool's exposure is large or small against Keel's capacity. That is the rule's job, and the rule is a draft.
- It does not cover the pools at the sprint start date. The pool list is the 12 factory pools of the census; a new pool would be found from factory events, which are kept for about seven days.
- The Keel figures are those of the public API on the day, not a stored snapshot. A rebuild will differ in the Keel columns.
