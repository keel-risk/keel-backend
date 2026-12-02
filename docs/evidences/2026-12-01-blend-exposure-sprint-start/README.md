# Blend v2 exposure at sprint start: `GET /exposures` on fresh readings

**Date:** 1 December 2026
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 02 December 2026. Claude produced the run; Al checked assets with the contracts and pools counting and it's categories.
**For:** SOW 2, Deliverable 1, evidence "every active Blend pool's reserves next to Keel's depth
figures at a stated ledger", read as every factory pool (statement 01 section 4).
**Follows:** `2026-11-29-blend-exposure-first-run/`, same method, on pool readings five days
newer than that file's and under contract 1.13.0, which adds `sellDepthAtLiquidationDelta`.

## Provenance

| Item | Value |
|---|---|
| Code | commit `832172d3` (main after PR #1), contract 1.13.0 |
| Pool readings | `keel blend` against `https://mainnet.sorobanrpc.com`, 12 factory pools, 0 failed, 0 on an inconsistent ledger, ledgers 65761900 to 65761907, stored as reading ids 25 to 36. Log: `raw/blend-run.log` |
| Keel figures | the LOCAL store, not the public API: the latest stored metric of each asset, methodology `1.0.8-draft`, ledgers 65761896 to 65761898, written by the `keel-scan` container on 1 December 2026 around 03:26 UTC. Monitored set: `raw/monitored-assets.txt` |
| Response | `GET /v1/exposures` from `keel serve` on 127.0.0.1, HTTP 200. `raw/exposures.json` is the response body unedited |
| Flattened | `exposures-by-pool.csv`, one row per (asset, pool), 53 rows, written by `scripts/blend-exposure-evidence/flatten.py`, which copies strings and does no arithmetic |

SHA-256 of the raw files:

```
9b59cb3b815fcdbe89069bb112b8a1657582303043cf38c2589b9815798f2004  raw/blend-run.log
db1129fb7719e24c92bed0a7370ed6627c41d1000a21d61e540a200b508ed456  raw/exposures.json
```

## The verdicts

Rounded here for reading; full values are in the CSV and the JSON.

| Asset | Contract | Pools | Supplied (units) | Exposure (USDC) | `C_max` (USDC) | Verdict | `ratioA` | Binding term | Keel ledger | Pool ledgers | `ledgerGap` |
|---|---|---:|---:|---:|---:|---|---:|---|---:|---|---:|
| AQUA | `CAUIKL3I...` | 2 | 1,506,686.99 | 310.33 | 3,594.40 | WITHIN | 0.086338 | MANIPULATION | 65761896 | 65761903 to 65761906 | 10 |
| EURC | `CDTKPWPL...` | 4 | 74,554.63 | 80,811.08 | 61,918.30 | **EXCEEDS** | 1.305125 | MANIPULATION | 65761897 | 65761901 to 65761906 | 9 |
| PYUSD | `CCCRWH6Q...` | 2 | 1,293.63 | 1,293.64 | 8,292.98 | WITHIN | 0.155993 | MANIPULATION | 65761898 | 65761904 to 65761906 | 8 |
| USTRY | `CBLV4ATS...` | 7 | 691.10 | 753.03 | 20.00 | **EXCEEDS** | 37.651563 | MANIPULATION | 65761898 | 65761900 to 65761906 | 8 |
| XLM | `CAS3J7GY...` | 10 | 699,436,171.23 | 88,252,807.06 | 90,146.43 | **EXCEEDS** | 978.993910 | LIQUIDATION | 65761898 | 65761900 to 65761906 | 8 |

`coverageCounts`: 5 monitored, 1 quote asset (USDC, `CCW67TSZ...`, 39,458,129.17 units over
8 pools, no verdict by definition), 11 not monitored. The 11 are the same contracts as in the
29 November file.

Every row carries `CHOSEN_NOT_CALIBRATED` and `PATH_PAYMENTS_AND_CEX_NOT_COUNTED`. XLM also
carries `LIQUIDATION_TERM_ONLY`.

## What changed since 29 November, and why

| Asset | 29 Nov verdict | Today | What moved |
|---|---|---|---|
| USTRY | WITHIN, 0.011338 | **EXCEEDS, 37.651563** | `C_max`, from 65,956.07 to 20.00 USDC. Supply is unchanged (691.10) |
| XLM | EXCEEDS, 829.59 | EXCEEDS, 978.99 | `C_max`, 104,108.65 to 90,146.43 |
| EURC, AQUA, PYUSD | | same verdicts | small moves in both columns |

**USTRY is the asset of the 22 February 2026 YieldBlox incident**, so this row is reported in
full rather than as a line in a table.

`raw/ustry-metrics-last-24h.txt` is every stored USTRY metric since ledger 65755000. Until
ledger 65757011 (30 November, 20:39 UTC) the liquidation term was about 133,700 USDC and the band
LOW. The next stored row is ledger 65761657 (1 December, 03:06 UTC): liquidation term 36.61 USDC,
`C_max` 20.00, band CRITICAL, mid price 1.082 to 1.090. There is **no stored USTRY row between
the two**, a gap of about six and a half hours (the scanner gap below), so the store cannot say
when inside that window the depth went.

An independent read of the order book, `raw/horizon-ustry-usdc-orderbook.json`, was taken from
`https://horizon.stellar.org/order_book` for USTRY
(`GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC`) against USDC at Horizon ledger
65761926 (`raw/horizon-ustry-usdc-orderbook.ledger.txt`). It shows 12 bids; three at a price of
1.0 or more, with amounts 0.4350699, 56.9464488 and 14.9999999 as Horizon reports them, and the
next at 0.0236. So the Horizon book agrees with the store that the bid side near the mid price is
nearly empty. It does not cover the AMM side, which `C_max` also counts, and it is not a
recomputation of `C_max`.

What this does **not** establish: the cause, whether it is a withdrawal of one market maker or
something else, and whether it lasts. The Blend pools holding USTRY are not in active status
(`raw/blend-run.log`), so the EXCEEDS row describes what liquidation would face if they reopened,
not a loan that can be liquidated now.

## Other things worth knowing

- **The local scanner wrote nothing for about six hours.** No asset has a stored metric between
  20:39 UTC on 30 November and 02:39 UTC on 1 December; the first pass after the gap reached
  AQUA, ARST, AUDD, BRL and EURC between 02:39 and 02:43, and USTRY only at 03:06. The SOW's D3
  target is 900 seconds of staleness; this gap is far past it. **Cause, found the same morning: the host was asleep.** The
  local store runs on Al's laptop. The `keel-scan` log has no error in the window: the round at
  20:39:29 UTC ends `8 ok, 0 failed`, and the next line is 02:39:35 UTC. macOS's power log
  (`pmset -g log`) records `Entering Sleep state due to 'Idle Sleep'` at 03:44 WIB (20:44 UTC),
  five minutes after that round. So the gap is a property of where the local store runs, not of
  the scanner, and it says nothing about production. The public API's `/v1/health` read
  `degraded` with `latestScanAt: null` on 1 December too; that one is NOT explained by this and is
  not diagnosed here.
- `ledgerGap` is 8 to 10 ledgers, against 64 to 69 on 29 November, because the pool pass ran
  minutes after a scan.
- `suppliedUnits` is an upper bound on collateral (DEC-025, D1).
- The thresholds behind `C_max` are chosen, not calibrated (`08-collateral.md`).
- The monitored set is the local store's, not the public API's (same note as the 29 November
  file). A run against production will give a different row set, and today production does
  not serve `/v1/exposures` at all (HTTP 404).
