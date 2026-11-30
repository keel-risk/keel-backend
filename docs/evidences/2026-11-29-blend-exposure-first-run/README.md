# Blend v2 exposure: the first run of `GET /exposures` on stored readings

**Date:** 29 November 2026
**Zone:** `docs/evidences/` (YELLOW)
**For:** SOW 2, Deliverable 1. Item 10, the endpoint answering on real data, and item 14, every pool's reserves beside Keel's capacity, now with the ratio and the verdict.
**Status:** REVIEWED by Al, 30 November 2026. Claude produced the run; Al checked the verdicts in `exposures-by-pool.csv`.
**Follows:** `2026-11-24-blend-pools-beside-keel-depth/`, which put the two columns side by side and deliberately computed no ratio. The rule now has a verified fixture (`testdata/fixtures/exposure-comparison.md`, DEC-029) and the function passes it, so this file is the first one that states a verdict.

## Provenance

| Item | Value |
|---|---|
| Code | commit `68a0312` (`feat(api): add GET /exposures`), contract 1.12.0 |
| Pool readings | `keel blend` against `https://mainnet.sorobanrpc.com`, 12 factory pools, 0 failed, 0 on an inconsistent ledger, ledgers 65734665 to 65734672. Stored as reading ids 13 to 24. Log: `raw/blend-run.log` |
| Keel figures | the LOCAL store, not the public API. The latest stored metric of each asset, methodology `1.0.8-draft`, ledgers 65734602 to 65734607, written by the `keel-scan` container on 29 November 2026 around 13:32 UTC. Monitored set: `raw/monitored-assets.txt` |
| Response | `GET /v1/exposures` from `keel serve` on 127.0.0.1, HTTP 200. `raw/exposures.json` is the response unedited |
| Before the re-read | `raw/exposures-before-reread.json` is the same call made earlier the same day, on the pool readings of 24 November (ledgers 65645424 to 65645432). Kept because it shows the ledger gap doing its job |
| Flattened | `exposures-by-pool.csv`, one row per (asset, pool), 53 rows, built from `raw/exposures.json` with no arithmetic. Asset-level columns repeat on each pool row |

## The verdicts

Five reserves are monitored by the local store. Figures are rounded here for reading; the full values are in the CSV and the JSON.

| Asset | Contract | Pools | Supplied (units) | Exposure (USDC) | `C_max` (USDC) | Verdict | `ratioA` | Binding term | Keel ledger | `ledgerGap` |
|---|---|---:|---:|---:|---:|---|---:|---|---:|---:|
| AQUA | `CAUIKL3I...` | 2 | 1,506,686.94 | 301.26 | 3,898.97 | WITHIN | 0.077266 | MANIPULATION | 65734602 | 69 |
| EURC | `CDTKPWPL...` | 4 | 74,553.76 | 81,068.05 | 60,887.59 | **EXCEEDS** | 1.331438 | MANIPULATION | 65734603 | 68 |
| PYUSD | `CCCRWH6Q...` | 2 | 1,292.94 | 1,292.63 | 7,927.70 | WITHIN | 0.163053 | MANIPULATION | 65734605 | 66 |
| USTRY | `CBLV4ATS...` | 7 | 691.10 | 747.76 | 65,956.07 | WITHIN | 0.011338 | MANIPULATION | 65734606 | 65 |
| XLM | `CAS3J7GY...` | 10 | 699,436,168.31 | 86,367,659.89 | 104,108.65 | **EXCEEDS** | 829.591580 | LIQUIDATION | 65734607 | 64 |

`coverageCounts`: 5 monitored, 1 quote asset (USDC, `CCW67TSZ...`, 39,576,886.01 units over 8 pools, no verdict by definition), 11 not monitored.

Every row carries `CHOSEN_NOT_CALIBRATED` and `PATH_PAYMENTS_AND_CEX_NOT_COUNTED`. XLM also carries `LIQUIDATION_TERM_ONLY`, because no stored step of its orderbook-only manipulation ladder is reachable.

## Checks made on the response

These check the response against itself and against the store. They are not an independent recomputation, and `testdata/fixtures/` remains the only one.

- `ratioA` is `exposureUsdc / maxSafeCollateral` for all five rows, to the six places shown.
- XLM: `ratioLiq` (414.795790) is half of `ratioA`, and EURC: `ratioA` is four times `ratioMan`. These are the same proportions fixture case 1 has between the same terms.
- `maxSafeCollateral`, `midPrice` and `keelLedgerSeq` equal the latest stored row in `metrics` for each asset.
- 53 (asset, pool) rows, the same count as the census (`2026-11-04-blend-v2-pool-census/reserves.csv`).

## What the numbers say, and do not say

- **No pool is in an active status.** The log reads `setup`, `on-ice`, `frozen`, `admin on-ice` and `admin frozen`. Both EXCEEDS rows are positions in markets that cannot lend now, so they describe what liquidation would face if the pools reopened, not a live risk.
- **XLM's ratio is a statement about the SDEX and the AMM, not about XLM.** 699 million XLM is compared with depth on the Stellar DEX alone. XLM trades heavily on centralised exchanges, and the `PATH_PAYMENTS_AND_CEX_NOT_COUNTED` caveat applies with full force here. Any sentence that quotes 829 must quote that caveat beside it.
- **XLM's ratio moves with the book.** The earlier call the same day used a metric at ledger 65694653 with `C_max` 70,864.04 and gave 1,274.654343 on almost the same supply. The capacity, not the supply, moved by half. A single reading of this ratio should not be read as a trend.
- **`ledgerGap` went from 49,229 to 89,178 ledgers to 64 to 69 ledgers** once the pools were re-read. The pool readings had not been refreshed for about five days because the weekly `keel blend` schedule is not yet applied (item 13).
- `suppliedUnits` is an upper bound on collateral (DEC-025, D1): a reserve's supply includes supply no user enabled as collateral.
- The thresholds behind `C_max` are chosen, not calibrated (`08-collateral.md`).

## The monitored set differs from the public API's

The 24 November file read Keel's side from `https://api.keels.app/v1/assets`. This one reads the local store, and the two monitor different assets. Locally: AQUA, ARST, AUDD, BRL, EURC, PYUSD, USTRY, XLM. The public API on 24 November had figures for USDGLO and USDx and none for PYUSD. So here USDGLO and USDx are `NOT_MONITORED` and PYUSD is `MONITORED`, the reverse of the earlier file. That is a property of the two deployments, not of the endpoint, and a run against the production deployment will give a different row set.

## The 11 reserves Keel does not monitor here

Identified by contract address only, as the contract says (DEC-003 section 14). The label column is the census's `symbol`, quoted for reading and never used to match an asset (`CLAUDE.md`, `configs/` row).

| Contract | Census label | Pools | Supplied (units) |
|---|---|---:|---:|
| `CAL6ER2T...` | CETES | 7 | 140,373.99 |
| `CAUP7NFA...` | xSolvBTC | 1 | 0.0001 |
| `CB226ZOE...` | USDGLO | 2 | 669.97 |
| `CBCO65UO...` | GBPx | 1 | 42.49 |
| `CBIJBDNZ...` | SolvBTC | 1 | 0.00196668 |
| `CBKGPWGK...` | `?` (no symbol on record) | 1 | 0 |
| `CBN3NCJS...` | EURx | 1 | 25.41 |
| `CBZPEXQL...` | oUSD | 1 | 190,000.02 |
| `CCXU7Z4F...` | wPT-steakUSDC(USDC)-2026/11/02 | 1 | 10 |
| `CD6M4R23...` | TESOURO | 3 | 3,157.33 |
| `CDIKURWH...` | USDx | 1 | 703.52 |

## What this does not establish

- That the endpoint answers the same on the production deployment. It has not been deployed.
- That the depth behind `C_max` is right. That is the depth pipeline's own evidence, and nothing here re-reads the orderbook.
- That the methodology label is final. The response says `1.0.8-draft`; the contract's examples say `1.3.0-draft`. Which one is right is Al's call, with the ratification of `12` (DEC-014 section 10).

## Rebuild

```
make up && make migrate
go run ./cmd/keel blend
go run ./cmd/keel serve -addr 127.0.0.1:3999 &
curl -s http://127.0.0.1:3999/v1/exposures > raw/exposures.json
```

A rebuild will read newer pools and newer metrics, so every figure will differ. The point of a rebuild is the shape and the checks above, not the numbers.
