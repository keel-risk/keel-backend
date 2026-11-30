# Blend reserve cross-check at a stated ledger, against two RPC providers

**Date:** 29 November 2026
**Zone:** `docs/evidences/` (YELLOW). Every row of `crosscheck.csv` carries a pool address, an asset contract address and the one ledger all three readings were taken at.
**For:** SOW 2, Deliverable 1: "exposure figures for at least 10 reserves cross-checked against Blend pool contract getters called directly over RPC and against the Blend web app at the same ledger." This file is the getter half. The web app half is `2026-11-24-blend-webapp-crosscheck/`, which is still bracketed.
**Status:** REVIEWED by Al, 30 November 2026. Claude produced the readings and the script; Al checked the result (53 of 53 reserves at the same ledger) and the account of the first run's 20 `DIFFERS`.
**Supersedes, for the getter half only:** `2026-11-24-blend-reserve-crosscheck/`. That file stays as it is; this one closes the two gaps it named in its own "What this does not show".

## Result, stated first

**53 of 53 reserves match at the same ledger**, in all 12 factory pools, 28 of them holding supply. For each reserve, keel, provider A and provider B report the same ledger and the same four integers, and keel's `supplied` and `borrowed` equal the pool contract's conversion of them. Ledgers 65734882 to 65734918. 0 differences, 0 unpaired.

## The two gaps this closes

| Gap in the 24 November check | How it is closed here |
|---|---|
| The stellar CLI prints no ledger, so the reading was bracketed by two keel passes about 14 ledgers apart | `simulateTransaction` is called over raw JSON-RPC. Its response carries `latestLedger`, and a reserve is compared only when keel's ledger, A's and B's are the same number |
| One RPC provider for both sides, so a provider serving wrong state to both would not show | Two providers. A is `https://mainnet.sorobanrpc.com`, keel's default. B is `https://rpc.ankr.com/stellar_soroban`, a different operator: A answers through Cloudflare, B resolves to Ankr's own network and does not |

## Method

`crosscheck.py` beside this file, run from the repository root. For each pool in the census:

1. keel reads that one pool: `keel blend -dry-run -no-discover -seed <a census holding only that pool>`. This is keel's own reader, built from commit `b8c219d`, and it prints each reserve's ledger and the raw `get_reserve` integers.
2. Straight after, both providers are asked `get_reserve` for every reserve of the pool at once. The transaction is built by the stellar CLI with `--build-only` and only simulated: nothing is signed or sent.
3. A reserve is compared only when the three ledgers are equal. Otherwise the pool is read again, up to 8 times. 44 reserves lined up on the first try, 8 on the second, 1 on the third.

Compared per reserve:

- `b_supply`, `b_rate`, `d_supply`, `d_rate` from keel, A and B: all three equal.
- keel's `supplied` against `floor(b_supply × b_rate / 10^12) / 10^decimals` (DEC-025 section 3.1).
- keel's `borrowed` against `ceil(d_supply × d_rate / 10^12) / 10^decimals`, the pool contract's `to_asset_from_d_token`.

## A fault found on the way, and it was in the check

The first run used the floor for `borrowed` too and reported 20 `DIFFERS`. Each was one smallest unit apart, and in every one keel held the ceiling, which is what the contract does (`internal/blend/reader.go`, `borrowedTokens`). The script was wrong and keel was right. The script was corrected and the whole run repeated from the start; `crosscheck.csv` is the repeated run, not the first one patched. The second attempt also stopped once on a transient CLI failure against provider A, so network calls are now retried. A retry cannot turn a mismatch into a match, because the pairing rule runs on what comes back.

## What this does not show

- **It is not the web app.** The app's own reading is still bracketed (`2026-11-24-blend-webapp-crosscheck/`, section 4).
- **It does not show A and B are independent all the way down.** They are different operators on different networks. Both may run the same stellar-rpc software, and neither publishes which validators it follows, so a fault in the software itself, or in the network's state, would show on both.
- **It does not test the price or the exposure in USDC.** The units are checked here. The price is Keel's own (`midPrice`, the SDEX), which is what the exposure comparison uses. The app shows the Blend oracle's price, so a USD comparison with the app would measure the gap between two prices, not the correctness of either reading.
- **The comparison is plain equality, and it was not run against tampered input.** The 24 November check did that test for its own verdict function; this script has no tolerance to test, and the first run above showed it reporting a one unit difference.

## Files

| File | Content |
|---|---|
| `crosscheck.py` | the check |
| `crosscheck.csv` | one row per reserve: pool, status, asset, the shared ledger, the attempt it lined up on, the four integers from keel, A and B, keel's `supplied` and `borrowed`, the verdict |
| `run.log` | the script's output for the run in `crosscheck.csv` |
