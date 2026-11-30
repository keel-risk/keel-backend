# Blend reserve cross-check: keel against the Blend web app, at a stated ledger

**Date:** 29 November 2026. The sweep ran from 14:00:40 to 14:05:57 UTC.
**Zone:** `docs/evidences/` (YELLOW). Every row of `crosscheck-webapp.csv` carries a pool address, an asset contract address, the ledger every RPC response of the app's page reported, and keel's ledger for the same reserve.
**For:** SOW 2, Deliverable 1: "exposure figures for at least 10 reserves cross-checked against Blend pool contract getters called directly over RPC and against the Blend web app at the same ledger." This file is the web app half. The getter half is `2026-11-29-blend-same-ledger-crosscheck/`.
**Status:** REVIEWED by Al, 30 November 2026. Claude produced the sweep and the comparison; Al checked the result (22 of 22 paired pages at the same ledger).
**Supersedes, for "at the same ledger" only:** `2026-11-24-blend-webapp-crosscheck/`, whose section 4 says it is not at a stated ledger. That file stays as it is, and its comparison rules are reused here unchanged.

## Result, stated first

**22 of 22 paired pages match keel at the same ledger**, in 6 pools, ledgers 65734950 to 65735012, 0 differences. Of the 28 reserves that hold supply:

| Count | Outcome |
|---:|---|
| 22 | **MATCH**: the app's page and keel's reading are at one and the same ledger, and every compared figure agrees |
| 2 | **UNPAIRED**: in 6 attempts the app's page never rendered from a single ledger that keel also read at. Not compared (`CCCCIQSD...` with `CB226ZOE...` and `CCCRWH6Q...`) |
| 4 | **NOT SHOWN**: the 4 reserves of the frozen pool `CBYOBT7Z...`. The app renders no reserve data for them, as it did on 24 November (that file, section 3) |
| 0 | DIFFERS |

## How the app's ledger is stated

The app prints no ledger, but it reads the chain itself. Every page load made its JSON-RPC calls (`getLedgerEntries`, `simulateTransaction`, `getFeeStats`) to **`soroban-rpc.creit.tech`**, and every response carries `latestLedger`. `sweep.mjs` records them. So this is also a THIRD RPC operator, beside keel's `mainnet.sorobanrpc.com` and the getter half's `rpc.ankr.com`.

**The pairing rule.** For each page, the app and keel (one pool, `keel blend -dry-run -no-discover`) are read at the same moment. A page is compared only when all of its RPC responses report ONE ledger, and keel's reading of that reserve reports that same ledger. Otherwise both are read again, up to 6 times.

**Compared, per reserve:** total supplied, total borrowed, collateral factor, liability factor, reserve index, supply cap and enabled status. The rules are imported from the 24 November `compare.py`, not copied: a displayed amount such as `73.78k` stands for itself plus or minus half its last digit, and percentages and the index are compared after the app's own rounding. The only change is that keel's side is one reading at the stated ledger, not an interval between a reading before and a reading after.

## What this does not show

- **The displayed amounts are rounded, so agreement is only to the app's precision.** The 24 November README section 1 gives the range, from about 0.00006% to about 0.3% relative. A one unit fault in keel would not show on a coarse display; the getter half compares the exact integers and is where such a fault would show.
- **The app may age interest to the browser's clock.** It reads stored reserve data with `getLedgerEntries` and may accrue rates to the current time in the browser, while keel's `get_reserve` simulation accrues to the ledger's close time. Within one ledger that is a few seconds of interest, far below the display's rounding, but it means "same ledger" is the ledger of the app's data, not necessarily the instant of its arithmetic.
- **It does not cover the frozen pool.** 4 reserves are not shown by the app and 2 never paired, so 22 of 28 are compared here. The getter half covers all 53.
- **It does not compare USD.** The app's `Oracle Price` is recorded in the CSV and not compared. It is the Blend oracle's price, and Keel's exposure uses Keel's own SDEX price, so a comparison would measure the gap between two prices rather than the correctness of a reading.
- **The comparison was not run against tampered input here.** The rules are the 24 November ones, whose first run caught two borrowed amounts one unit off (that README, section 2).

## Files

| File | Content |
|---|---|
| `sweep.mjs` | opens each page with Playwright and headless Chrome, records its RPC responses, reads keel at the same moment, applies the pairing rule. Read only: no clicks, no wallet |
| `webapp-sweep.json` | per page: the attempt that paired, the app's ledgers, keel's ledger, the RPC hosts, the page text and keel's raw output |
| `compare.py` | applies the 24 November rules to the paired pages |
| `crosscheck-webapp.csv` | one row per reserve with supply: both ledgers, the app's figures, keel's, the verdict |
| `sweep.log` | the sweep's one line per page |

## Rebuild

```
npm i --prefix <a directory outside the repository> playwright-core@1.49.1
go build -o <dir>/keel ./cmd/keel
PLAYWRIGHT_DIR=<that directory> KEEL_BIN=<dir>/keel node docs/evidences/2026-11-29-blend-webapp-same-ledger/sweep.mjs
python3 docs/evidences/2026-11-29-blend-webapp-same-ledger/compare.py
```

The target list is read from `2026-11-29-blend-same-ledger-crosscheck/crosscheck.csv`, so run that one first. Google Chrome is expected at its macOS path; change `CHROME` in `sweep.mjs` elsewhere.
