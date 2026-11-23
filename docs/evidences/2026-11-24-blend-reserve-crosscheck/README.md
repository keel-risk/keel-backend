# Blend reserve cross-check: keel against the Stellar CLI

**Date:** 24 November 2026
**Zone:** `docs/evidences/` (YELLOW). Every figure is in `crosscheck.csv` beside a pool
contract address, an asset contract address and a ledger sequence.
**For:** SOW 2, Deliverable 1, success target: "exposure figures for at least 10 reserves
cross-checked against Blend pool contract getters called directly over RPC and against
the Blend web app at the same ledger."

## Result, stated first

**28 of 28 reserves that hold supply match**, across 7 pools, with 0 differences and 0
inconclusive. That covers the "at least 10 reserves" against the contract getter. **The
second half of the target, the Blend web app, is NOT done here;** it was done later the same day
and is in `docs/evidences/2026-11-24-blend-webapp-crosscheck/`. Nothing below should be read as
having satisfied it.

| Pool | Status | Reserves compared | keel ledgers |
|---|---|---:|---|
| `CAE7QVOMBLZ53CDRGK3UNRRHG5EZ5NQA7HHTFASEMYBWHG6MDFZTYHXC` | admin frozen | 4 | 65634511 to 65634521 |
| `CAJJZSGMMM3PD7N33TAPHGBUGTB43OC73HVIK2L2G6BNGGGYOSSYBXBD` | on-ice | 3 | 65634512 to 65634521 |
| `CBYOBT7ZCCLQCBUYYIABZLSEGDPEUWXCUXQTZYOG3YBDR7U357D5ZIRF` | frozen | 4 | 65634514 to 65634523 |
| `CC4HHXPKR3FIXUQEC53MAK2IVWD6APAEBBXP5XCIW5FISN6PQOAC6UXG` | on-ice | 3 | 65634514 to 65634524 |
| `CCCCIQSDILITHMM7PBSLVDT5MISSY7R26MNZXCX4H7J5JQ5FPIYOGYFS` | on-ice | 8 | 65634515 to 65634524 |
| `CDMAVJPFXPADND3YRL4BSM3AKZWCTFMX27GLLXCML3PD62HEQS5FPVAI` | admin frozen | 5 | 65634515 to 65634525 |
| `CDZVHCO7LDUJZSME3PJPJXAKT7F6W5IXSOXTJ2QEK3Y2X2CDUREBUMUY` | admin on-ice | 1 | 65634516 to 65634525 |

All 28 reserves of the pools above that hold supply were compared, not a sample. The other
25 reserves hold none. No pool is in an active status (statement 01).

## What was compared

Both sides call the pool's own `get_reserve` over Soroban RPC (`https://mainnet.sorobanrpc.com`),
read only, never signed:

- **keel:** `internal/blend`, written in Go, through `keel blend -dry-run`.
- **The CLI:** `stellar contract invoke ... --send=no -- get_reserve --asset ...`, the
  `stellar` CLI 27.1.0, written in Rust.

The fields compared are the integers the contract returns: `b_supply`, `d_supply`,
`b_rate`, `d_rate`. The USDC conversion is not part of this check.

## Why the CLI reading is bracketed, and what that proves

The CLI does not print the ledger it read, so "the same ledger" cannot be stated for it.
Instead keel reads every reserve before (pass A) and after (pass B) the 28 CLI calls, a
window of about 14 ledgers. A reading is a `MATCH` only if:

1. `b_supply` and `d_supply` are identical in all three readings. They change only when a
   user supplies, withdraws, borrows or repays, never through interest, so identical values
   mean no user acted in the window; and
2. each rate of the CLI lies between the two keel readings. Rates only move forward as
   interest accrues, so a CLI value inside the bracket was read inside the window.

A reserve whose supply differed between pass A and pass B would be `INCONCLUSIVE` and
never a match. None was.

**The check is not vacuous.** Rates moved between pass A and pass B on **20 of the 28**
reserves, and on 13 the CLI `b_rate` lies strictly between them. The verdict function
rejects tampered input: a supply off by one gives `DIFFERS`, a rate outside the bracket
gives `DIFFERS`, a supply that moved between the keel reads gives `INCONCLUSIVE` (checked
by hand on the day, not kept as a test).

## What this does not show

- **It is not a different data source.** Both paths use the same RPC provider and the same
  contract function. They are independent in code (Go against Rust), so they catch a
  decoding or arithmetic fault in keel. They would not catch an RPC provider returning
  wrong state to both.
- **It is not the Blend web app.** That comparison needs the app's own figures at a stated
  ledger and has not been made.
- **It is not "the same ledger" for the CLI**, only a bracket of about 14 ledgers.
- **It does not test the USDC conversion** or the exposure rule. Those are not defined yet.
- **It does not cover pools with no supply,** which the reader reads but has nothing to
  compare.
- **The pool status of every pool is non-active.** Reading an active pool is untested
  because none exists.

## Reproduce

```
python3 docs/evidences/2026-11-24-blend-reserve-crosscheck/crosscheck.py
```

Needs `go`, the `stellar` CLI and network access; it takes about two minutes and rewrites
`crosscheck.csv`. State moves, so a later run compares different numbers and may report
`INCONCLUSIVE` for a reserve a user acted on in the window. That is the check working.

## Files

| File | What it is |
|---|---|
| `crosscheck.py` | the script, with the rule for each verdict in its header |
| `crosscheck.csv` | one row per reserve: both keel ledgers, the three readings of each integer, the verdict |
