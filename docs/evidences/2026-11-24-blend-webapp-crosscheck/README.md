# Blend reserve cross-check: keel against the Blend web app

**Date:** 24 November 2026 local time. Every timestamp below is UTC and falls on 23 November.
**Zone:** `docs/evidences/` (YELLOW). Each row of `crosscheck-webapp.csv` carries a pool
address, an asset contract address and the ledger of both keel readings.
**For:** SOW 2, Deliverable 1: "exposure figures for at least 10 reserves cross-checked against
Blend pool contract getters called directly over RPC and against the Blend web app at the same
ledger." The getter half is `docs/evidences/2026-11-24-blend-reserve-crosscheck/`.

## Result, stated first

**24 of 24 reserves the app shows match keel**, across 6 pools, with 0 differences. The
**4 reserves of the seventh pool are not shown by the app at all**, so they are not compared
(section 3). That covers "at least 10 reserves" against the web app.

| Pool | Name in the app | Status | Reserves compared |
|---|---|---|---:|
| `CAE7QVOM...` | Orbit Pool | admin frozen | 4 |
| `CAJJZSGM...` | Fixed Pool | on-ice | 3 |
| `CC4HHXPK...` | Solv Pool | on-ice | 3 |
| `CCCCIQSD...` | YieldBlox Pool | on-ice | 8 |
| `CDMAVJPF...` | Etherfuse Pool | admin frozen | 5 |
| `CDZVHCO7...` | Spectra PTs Pool | admin on-ice | 1 |
| `CBYOBT7Z...` | Forex Pool | frozen | 0 of 4: not shown |

The comparison caught two real differences on its first run. Both were keel's fault, they are
fixed, and section 2 says what they were. **That is also the evidence the comparison can fail.**

## 1. What was compared, and how

For each of the 28 reserves that hold supply, the app has a page
(`https://mainnet.blend.capital/asset/?poolId=...&assetId=...`) that needs no wallet. Its terms
of service, shown on the same page, name that address as the web interface of Script3 Ltd.
Compared, per reserve: **total supplied, total borrowed, collateral factor, liability factor,
reserve index, supply cap and enabled status.**

**No ledger is shown by the app,** so keel read every reserve before and after the app was read
(`keel blend -dry-run`), and a figure matches only if what the app displays is consistent with a
keel value somewhere between the two readings.

| Step | UTC, 23 November 2026 |
|---|---|
| keel pass A (`keel-before.txt`) | 19:16:59 to 19:17:25 |
| the app, 28 reserve pages (`webapp-sweep.json`) | 19:18:11 to 19:19:49 |
| keel pass B (`keel-after.txt`) | 19:20:02 to 19:20:25 |

**The tolerance is the app's own rounding, not a number chosen here.** The app shows `698.78M` or
`723.94k`, and that stands for the shown number plus or minus half of its last digit. An amount
matches when that interval overlaps the interval between keel's two readings. Percentages and the
index are compared exactly after the app's own rounding to two decimals. The app's liability
factor is the reciprocal of the contract's `l_factor` (75% shows as 133.33%) and it shows `∞%`
when `l_factor` is 0, which six reserves have; both are written into the comparison.

**How tight that is varies.** The relative tolerance of the displayed supplied amounts runs from
about 0.00006% (a figure shown to seven decimals) to about 0.3% (a figure shown as `9.99M`), so for
the coarsest displays the check confirms agreement only to that precision.

## 2. What the first run found: borrowed amounts were rounded the wrong way

Two borrowed amounts differed by one smallest unit of the token, in both pass A and pass B:

| Reserve (pool `CCCCIQSD...`) | The app | keel, before the fix |
|---|---|---|
| `CB226ZOE...` (USDGLO) | 0.0094427 | 0.0094426 |
| `CBLV4ATS...` (USTRY) | 0.2770708 | 0.2770707 |

**Cause.** keel rounded both supplied and borrowed down. The pool contract rounds what it owes
depositors down and **what borrowers owe up**: in `blend-capital/blend-contracts-v2`, tag `v2.0.0`
(commit `c19abee5b9`), `pool/src/pool/reserve.rs` has `to_asset_from_d_token` using
`fixed_mul_ceil` (line 175) and `to_asset_from_b_token` using `fixed_mul_floor` (line 183).
The week 1 record, which says both are floored "because the pool contract itself uses
`fixed_mul_floor`", is wrong about borrowed; it is signed and not edited, and
`docs/funding/sow-2-d1-week1-02-status-and-blockers.md` records the erratum.

**Why the Stellar CLI comparison could not see it.** It compares the raw integers (`b_supply`,
`d_supply`, rates), which were right. The error was in the conversion to tokens, which only a
comparison with a rounded figure in tokens exposes.

**The fix** is in `internal/blend/reader.go` (`borrowedTokens` rounds up, `suppliedTokens` down),
with a hand worked test. The whole comparison was then redone from scratch with the fixed code
(the sweep and both keel passes above are the second run), and the two differences are gone.
Migration 0012's comments were corrected too; as far as is known it had been applied only to a throwaway database.

## 3. The app does not show the reserves of a frozen pool

For `CBYOBT7Z...` (Forex Pool, status frozen) no asset page rendered in 25 seconds on the first
attempt or in 10 seconds on the second. The pool's own page, read at 19:22 UTC with a 30 second wait
(`frozen-pool-observation.json`), shows:

> This pool is frozen. Supplying and borrowing are suspended. You CAN withdraw and repay.
> This pool's oracle is currently experiencing issues. Please check back later.

and the browser console reports, twice, `Price fetcher call failed: Error: Price fetcher
simulation not successful`. The control, Fixed Pool, rendered fully in the same session with no
errors. The oracle that pool is configured with is `CDCFT5QD...` (family B in
`docs/evidences/2026-11-24-blend-oracle-landscape/`: it exposes `lastprice` and `decimals` but no getter for what it wraps).

**What this establishes:** at that time the app could not obtain prices for that pool and so
showed no reserves. **What it does not:** why the price fetch fails (the oracle's state, a stale
price, or a fault of the app), and whether the failure is permanent.

**A correction to what this section first said.** It first called this "exactly the case" of
DEC-025's open item, the verdict when exposure cannot be converted to USDC. It is not. That item
is written about Keel's own price (for example a `priceSource` of `none`), and Keel converts
exposure at its own mid price from the Keel read, not at the pool's oracle price. A pool whose
oracle fails does not by itself leave Keel's exposure unpriced. Of the four reserves here, two
(the native asset and USDx, `CDIKURWH...`) are assets Keel monitors, so Keel has its own price
for them; the other two (`CBCO65UO...`, `CBN3NCJS...`) are not among Keel's 85 assets, which is
the separate matter of statement 02. This is a fact about the app and about that pool's oracle,
and it is not evidence about the open item.

## 4. What this does not show

- **It is not at a stated ledger.** The app prints none. The bracket of keel readings is about
  three and a half minutes, and the app was read inside it.
- **It is not proof the app and keel use different data.** The app's RPC provider was not
  identified. It is independent code (a JavaScript web app against Go), so it catches a decoding or
  arithmetic fault in keel, as section 2 shows, and not an RPC provider serving wrong state to both.
- **The USD figures were not compared.** The oracle price of each asset is recorded in the CSV, but
  keel reads no price yet, so no exposure in dollars was checked.
- **A pool level check was attempted and discarded.** The app's per pool "Market size" was meant to
  test whether it equals total supplied value at the app's prices. The first capture read the
  placeholder `$0` before the page filled in, so those seven captures were discarded, and a later
  read of the control pool (`$131.58M`) was not taken at the same moment as the asset prices, so no
  valid sum could be made. It was not redone.
- **Six pools out of seven.** The seventh is the frozen one of section 3.

## 5. Reproduce

```
python3 compare.py before                      # keel pass A
# read the app (sweep-logic.js is the logic; save the result as webapp-sweep.json)
python3 compare.py after                       # keel pass B
python3 compare.py compare                     # writes crosscheck-webapp.csv, prints the summary
```

`sweep-logic.js` was generated from `targets.json` after the sweep and **has not itself been
executed**; the sweep was run with the same navigation and wait condition and the same pairs
written inline. The app's contents move, so a later run compares different numbers.

## 6. Files

| File | What it is |
|---|---|
| `compare.py` | the comparison, with the rule for each verdict in its header |
| `crosscheck-webapp.csv` | one row per reserve: both keel ledgers, the app's figures, the verdict |
| `keel-before.txt`, `keel-after.txt` | the raw output of the two keel passes, with their start and finish times |
| `webapp-sweep.json` | the raw text of the 28 app pages, with the time each was read |
| `frozen-pool-observation.json` | the raw text and console errors of the frozen pool and the control pool |
| `targets.json` | the 28 pool and asset pairs |
| `sweep-logic.js` | the sweep's logic, generated afterwards and not executed |
