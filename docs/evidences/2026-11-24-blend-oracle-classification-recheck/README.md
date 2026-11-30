# Re-check of the 22 classification rows the resolver cannot follow

**Date:** 24 November 2026
**Zone:** `docs/evidences/` (YELLOW)
**Status:** REVIEWED by Al, 30 November 2026. Claude produced the re-check; Al checked the 22 rows the resolver cannot follow.
**Builds on:** `../2026-11-24-blend-oracle-classification/` (approved 30 November 2026).

## Why this exists

The classification table has 53 rows. The Go resolver (`internal/blend/oracle.go`) follows the pool's
oracle to a final oracle for **31** of them, and a fresh run on 24 November agrees with the table on all 31
(0 disagreements). For the other **22** the resolver stops, because the pool's oracle is a wrapper that
exposes no getters, or the reserve is the aggregator's base asset, or the aggregator does not list it. Their
final oracle in the table came from reading contract code and storage, which this check did not repeat.
So here is a second, independent test of those rows by **observation**: it asks the chain, today.

## What was done

For each of the 22 rows, two Soroban simulation calls (`scripts/blend-oracle-classification/verify-unresolved-rows.py`,
Stellar CLI 27.1.0, nothing signed, public source account):

1. the **pool's own oracle**, `lastprice(reserve asset)`: what Blend itself would read;
2. the **table's final oracle**, `lastprice(key asked)`: what the table says stands behind it.

If the table is right about the route, the two answers should be the same number at the same moment.
Prices are compared after scaling by each oracle's `decimals`, because a wrapper may rescale (it does:
7 against 14 decimals in one row). Raw results: `results.json`, summary: `recheck.csv`.

## Result

| Table class | Result | Rows |
|---|---|---:|
| `external_feed` | AGREE | 5 |
| `external_feed` | NOT REPRODUCIBLE | 3 |
| `fixed_peg` | PEG ANSWERS | 7 |
| `nav` | AGREE | 1 |
| `sdex` | AGREE | 6 |

- **`AGREE`** (sdex 6, external_feed 5, nav 1): the wrapper returns exactly the figure the table's final
  oracle returns. For `nav` the two calls were 5 seconds apart and the price is the same constant, 1.0.
- **`PEG ANSWERS`** (fixed_peg 7): the pool oracle returns **1.0 with a timestamp at or after the moment
  of the read**, for every one of the seven. That confirms the price is constant and always fresh. It does
  **not** confirm why: that these are `admin_declared_*` or `base_identity` comes from the contract code the
  other session read, and was not reproduced here.
- **`NOT REPRODUCIBLE`** (external_feed 3): the three FxDAO-routed rows (USDx, EURx and GBPx in the
  `CBYOBT` pool, all through one wrapper) return `Error(Contract, #2)` from the pool's oracle today,
  and the final oracle could not be called directly. The classification README already records
  `unreadable_now` and `proxy_has_no_quota` for this route. This check therefore adds **no** support for
  those three and **does** agree that they cannot be read now.

## What it does and does not show

- It shows that for 19 of 22 rows the table's final oracle is what the pool's oracle actually prices
  from, **today**, and that its unit and decimals are as recorded.
- It does not show the **class** is the right label. That a Reflector DEX oracle is `sdex`, or an Etherfuse
  oracle `nav`, is the taxonomy, which is the owner's (classification README section 5).
- It does not show how the figure behaves over time (stale, wrong, or manipulated). One read is one read.
- The 31 resolver rows and these 22 rows together cover all 53 rows. Of them, 3 stay unsupported by any
  reproduction.

## Rebuild

```
go build -o keel ./cmd/keel && ./keel blend -oracles -no-discover > oracles.txt
python3 scripts/blend-oracle-classification/verify-unresolved-rows.py oracles.txt <output directory>
```

`oracles-now.txt` here is that report at ledgers around 65645620.
