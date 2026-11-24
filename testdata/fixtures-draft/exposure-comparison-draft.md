# DRAFT fixture: the exposure comparison rule (UNVERIFIED)

**Status:** **DRAFT. NOT A FIXTURE. NO NUMBER BELOW HAS BEEN VERIFIED BY AL.**
**MethodologyVersion:** 1.3.0-draft (`docs/methodology/12-exposure-comparison.md`)
**Source:** SYNTHETIC. These are round numbers chosen to make every step checkable by
hand. None is an on-chain reading, and none is copied from memo 01 or memo 02.
**Written by:** Claude, under DEC-026, on 24 November 2026. Revised the same day after a
review (cases 8d and 8e, row 1 on total supplied), and revised again after the owner's
decisions of that date: the rounding of `R_A` is 6 places rounded up, the unpriced case is
a fifth verdict `EXPOSURE UNPRICED`, `R_A` is absent under `NO EXPOSURE`, and DEC-028 adds
three `coverage` values. Cases 9, 10, 11 and 11b are new. Revised a third time after the owner's decisions recorded in DEC-025
section 3.2: `R_liq` and `R_man` are shown to 6 places rounded up like `R_A`, the ceiling of
all three is taken from the exact quotient, and `ledgerGap` is the largest
`| L_pool − L_keel |` over the pools. Cases 1d and 7d are new, and the display of `R_liq`
and `R_man` is added to cases 1, 1b, 1c and 9.

**What this file is and is not.** It is a worked example for Al to recompute. Claude chose
the inputs and Claude read the rule, so these numbers are **not independent** of Claude's
reading of it. They become expected values only when Al has recomputed each one himself,
from the rule and not from this file, and has moved the file to `testdata/fixtures/`
himself. Until then the ordering rule of `CLAUDE.md` is not satisfied by this file, and
no function may be written against it. Nothing in `internal/` may read this directory.

**Display rounding.** `R_A`, `R_liq` and `R_man` are each shown to 6 decimal places, rounded
up (ceiling) **from the exact quotient** (`12` section 3, DEC-025 section 3.2). The verdict
never depends on it: it is decided by comparing `exposure_USDC` with `C_max` exactly. Where
a ratio has 6 decimals or fewer, the ceiling is the ratio itself, and a case below shows a
separate "shown" figure only where the two differ.

**Coverage.** Every case from 1 to 9 is a row whose `coverage` is `MONITORED`, the only
kind that has a verdict (DEC-028, point 3). Cases 10, 11 and 11b are the two other
statuses.

---

## Constants used in every case

```
h = 0.5      m = 0.25      δ_liquidation = 0.10      δ_critical = 0.5
C_max = min( D_sell(0.10) × h , MC_ob(0.5) × m )     if Reachable
C_max = D_sell(0.10) × h                              if not Reachable
exposure_USDC = Σ over pools ( supplied_p × P_mid )   only if P_mid exists and is not 0
R_A = exposure_USDC / C_max                           only if row 4 of 12 section 2 is reached
R_liq = exposure_USDC / D_sell(0.10)       R_man = exposure_USDC / MC_ob(0.5)
```

`supplied_p` is taken as already in units of the asset (`12` section 1: the conversion
`floor(b_supply × b_rate / 10^12)` happens before this rule). Default ledgers unless a case
says otherwise: `L_keel` = 1000, and every pool read at `L_pool` = 1003, so `L_pool` minimum
and maximum are both 1003 and `ledgerGap` = |1003 − 1000| = 3. With several pools,
`ledgerGap` = max over pools of `| L_pool,p − L_keel |` (`12` section 7).

The verdict order (`12` section 2, DEC-025 section 3.1), first match wins:

```
1  total supplied = 0                         NO EXPOSURE
2  C_max absent                               UNKNOWN
3  C_max = 0                                  EXCEEDS (C_max = 0)
3' supplied > 0, C_max > 0, no price          EXPOSURE UNPRICED
4  exposure > C_max                           EXCEEDS
4  exposure <= C_max                          WITHIN
```

---

## Case 1: `R_A` is exactly 1

**Input:** pool A supplied 600, pool B supplied 400, `P_mid` = 2.5, `D_sell(0.10)` = 5000,
`MC_ob(0.5)` = 16000, Reachable = true.

```
exposure_USDC = 600 × 2.5 + 400 × 2.5 = 1500 + 1000 = 2500
D_sell × h    = 5000 × 0.5            = 2500
MC_ob × m     = 16000 × 0.25          = 4000
C_max         = min(2500, 4000)       = 2500          binding: liquidation
R_A           = 2500 / 2500           = 1
exposure (2500) <= C_max (2500)       -> row 4, WITHIN
R_liq         = 2500 / 5000           = 0.5
R_man         = 2500 / 16000          = 0.15625
```

**Expected:** `WITHIN`. `R_A` shown `1.000000`, `R_liq` shown `0.500000`, `R_man` shown
`0.156250` (exact values with 6 decimals or fewer). Binding term liquidation. Per-pool rows: A
exposure 1500, B exposure 1000, no verdict on either. Caveats 1 and 3 shown; caveat 2 not
shown (the manipulation term is reachable).

## Case 1b: just above 1 (the rounding case)

**Input:** as case 1, except pool A supplied 600.0000001.

```
pool A exposure = 600.0000001 × 2.5 = 1500.00000025
exposure_USDC   = 1500.00000025 + 1000 = 2500.00000025
C_max           = 2500                                   (unchanged)
exposure (2500.00000025) > C_max (2500)   -> row 4, EXCEEDS
R_A             = 2500.00000025 / 2500 = 1.0000000001
shown, 6 places rounded up: 1.0000000001 -> 1.000001
R_liq           = 2500.00000025 / 5000  = 0.50000000005
R_man           = 2500.00000025 / 16000 = 0.156250000015625
shown, 6 places rounded up: R_liq 0.50000000005 -> 0.500001
                            R_man 0.156250000015625 -> 0.156251
```

**Expected:** `EXCEEDS`. `R_A` shown `1.000001`, `R_liq` shown `0.500001`, `R_man` shown
`0.156251`. The displayed ratio is above 1 beside `EXCEEDS`, which is the property of `12`
section 3.

## Case 1c: just below 1

**Input:** as case 1, except pool A supplied 599.9999999.

```
pool A exposure = 599.9999999 × 2.5 = 1499.99999975
exposure_USDC   = 1499.99999975 + 1000 = 2499.99999975
exposure (2499.99999975) <= C_max (2500)  -> row 4, WITHIN
R_A             = 2499.99999975 / 2500 = 0.9999999999
shown, 6 places rounded up: 0.9999999999 -> 1.000000
R_liq           = 2499.99999975 / 5000  = 0.49999999995
R_man           = 2499.99999975 / 16000 = 0.156249999984375
shown, 6 places rounded up: R_liq 0.49999999995 -> 0.500000
                            R_man 0.156249999984375 -> 0.156250
```

**Expected:** `WITHIN`. `R_A` shown `1.000000`, `R_liq` shown `0.500000`, `R_man` shown
`0.156250`. A displayed 1 beside `WITHIN` is correct here, and it is the cost of rounding up
named in `12` section 3.

## Case 1d: above 1 by less than the default division precision

**Assumption, stated because the case depends on it:** a plain division in the decimal
library keeps 16 places after the point by default (`DivisionPrecision` = 16 in
`github.com/shopspring/decimal`). The case is built so that the excess is below 1e-16 and
a division at that precision loses it. If the library default were different, only the
"wrong path" lines below change, and the expected values do not.

**Input:** pool A supplied 400000000000.0000001, pool B supplied 600000000000, `P_mid` = 1,
`D_sell(0.10)` = 2000000000000, `MC_ob(0.5)` = 8000000000000, Reachable = true. The supplied
amounts have at most 7 decimals, which is the smallest unit of a Stellar asset.

```
pool A exposure = 400000000000.0000001 × 1 = 400000000000.0000001
pool B exposure = 600000000000 × 1         = 600000000000
exposure_USDC   = 1000000000000.0000001    (= 1e12 + 1e-7)
D_sell × h      = 2000000000000 × 0.5      = 1000000000000
MC_ob × m       = 8000000000000 × 0.25     = 2000000000000
C_max           = min(1000000000000, 2000000000000) = 1000000000000   binding: liquidation
exposure (1000000000000.0000001) > C_max (1000000000000) -> row 4, EXCEEDS
```

Exact ratios:

```
R_A   = (1e12 + 1e-7) / 1e12  = 1 + 1e-19    = 1.0000000000000000001
R_liq = (1e12 + 1e-7) / 2e12  = 0.5 + 5e-20  = 0.50000000000000000005
R_man = (1e12 + 1e-7) / 8e12  = 0.125 + 1.25e-20 = 0.1250000000000000000125
shown, 6 places rounded up from the exact quotient:
  R_A   1.0000000000000000001      -> 1.000001
  R_liq 0.50000000000000000005     -> 0.500001
  R_man 0.1250000000000000000125   -> 0.125001
```

The wrong path, shown so that the case does what it is for (a quotient cut at 16 places,
and then a ceiling to 6):

```
R_A   at 16 places = 1.0000000000000000      -> ceiling 6 places: 1.000000   beside EXCEEDS
R_liq at 16 places = 0.5000000000000000      -> ceiling 6 places: 0.500000
R_man at 16 places = 0.1250000000000000      -> ceiling 6 places: 0.125000
```

**Expected:** `EXCEEDS`. `R_A` shown `1.000001`, `R_liq` shown `0.500001`, `R_man` shown
`0.125001`. `R_A` never reads `1.000000` beside `EXCEEDS` (`12` section 3). Binding term
liquidation. Caveats 1 and 3 shown; caveat 2 not shown (reachable).

---

## Case 2: `C_max` = 0, manipulation term unreachable

**Input:** pool A supplied 100, `P_mid` = 2, `D_sell(0.10)` = 0, Reachable = false.

```
exposure_USDC = 100 × 2   = 200
C_max         = D_sell × h = 0 × 0.5 = 0               (unreachable, so liquidation only)
total supplied 100 is not 0    -> row 1 does not match
C_max is not absent            -> row 2 does not match
C_max = 0                      -> row 3 matches
```

**Expected:** `EXCEEDS (C_max = 0)`. `R_A` absent. `R_liq` absent (denominator 0). `R_man`
absent (unreachable). Binding term liquidation. Caveats 1, 2 and 3 all shown.

## Case 2b: `C_max` = 0, manipulation term reachable

**Input:** pool A supplied 100, `P_mid` = 2, `D_sell(0.10)` = 1000, `MC_ob(0.5)` = 0,
Reachable = true.

```
exposure_USDC = 100 × 2                = 200
D_sell × h    = 1000 × 0.5             = 500
MC_ob × m     = 0 × 0.25               = 0
C_max         = min(500, 0)            = 0              binding: manipulation
row 3 matches
R_liq         = 200 / 1000             = 0.2
R_man         : denominator 0, absent
```

**Expected:** `EXCEEDS (C_max = 0)`. `R_A` absent. `R_liq` = 0.2. `R_man` shown as "can be
moved for free", not as a ratio. Binding term manipulation. Caveats 1 and 3 shown; caveat 2
not shown.

---

## Case 3: `C_max` absent (nil)

**Input:** pool A supplied 100, `P_mid` = 2, no `C_max` was produced for the asset.

```
total supplied 100 is not 0            row 1 does not match
C_max is absent                        row 2 matches
exposure_USDC = 100 × 2 = 200          (a price exists, so the figure exists)
```

**Expected:** `UNKNOWN`. Not `EXCEEDS`, not `WITHIN`. `R_A` absent. No binding term.
`exposure_USDC` shown as 200, labelled upper bound.

---

## Case 4: exposure is 0, `C_max` positive

**Input:** pool A supplied 0, `P_mid` = 2, `D_sell(0.10)` = 6000, `MC_ob(0.5)` = 20000,
Reachable = true.

```
total supplied = 0                row 1 matches
exposure_USDC = 0 × 2             = 0          (a price exists, so the figure exists)
D_sell × h    = 6000 × 0.5        = 3000
MC_ob × m     = 20000 × 0.25      = 5000
C_max         = min(3000, 5000)   = 3000       (shown beside the verdict)
row 4 was not reached, so R_A is not produced
```

**Expected:** `NO EXPOSURE`, `C_max` 3000 shown. **`R_A` absent**, although 0 / 3000 would
compute to 0 (`12` section 2: `R_A` exists only when row 4 is reached).

## Case 5: exposure is 0 and `C_max` is 0 at once

**Input:** pool A supplied 0, `P_mid` = 2, `D_sell(0.10)` = 0, Reachable = false.

```
total supplied = 0      row 1 matches, and it is first
C_max         = 0 × 0.5 = 0            row 3 would also match, and does not win
```

**Expected:** `NO EXPOSURE`, `C_max` 0 shown beside it. Not `EXCEEDS (C_max = 0)`. `R_A`
absent.

## Case 5b: exposure is 0 and `C_max` is absent

**Input:** pool A supplied 0, `P_mid` = 2, no `C_max`.

```
total supplied = 0      row 1 matches, and it is first, so row 2 does not apply
```

**Expected:** `NO EXPOSURE`. `C_max` shown as absent, not as 0. `R_A` absent.

---

## Case 6: exposure above 0, `C_max` = 0, two pools

**Input:** pool A supplied 30, pool B supplied 70, `P_mid` = 2, `D_sell(0.10)` = 0,
Reachable = false.

```
pool A exposure = 30 × 2  = 60
pool B exposure = 70 × 2  = 140
exposure_USDC   = 60 + 140 = 200
C_max           = 0                          row 1 no, row 2 no, row 3 yes
```

**Expected:** `EXCEEDS (C_max = 0)` for the asset. The per-pool rows show exposure 60 and
exposure 140 and **no verdict**. `R_A` absent.

---

## Case 7: two ledgers far apart

Inputs as case 1 (`exposure_USDC` 2500, `C_max` 2500), with the ledgers changed.

| Sub-case | `L_keel` | `L_pool` | `ledgerGap` = absolute difference |
|---|---|---|---|
| 7a | 1000 | 1003 | 3 |
| 7b | 1000 | 4000 | 3000 |
| 7c | 4000 | 1000 | 3000 |

```
7a: |1003 − 1000| = 3
7b: |4000 − 1000| = 3000
7c: |1000 − 4000| = 3000
exposure (2500) <= C_max (2500) in all three    -> WITHIN in all three
```

**Expected:** all three are `WITHIN`, `R_A` `1.000000`, both ledger numbers shown, `ledgerGap`
3, 3000 and 3000. **7b and 7c show the same gap**, because the gap is an absolute value, and
they differ only in which ledger number is the larger, which is why both numbers are always
shown (`12` section 7). There is no limit that 3000 passes: DEC-025 D3 sets no threshold N,
no refusal and no flag.

## Case 7d: several pools read at different ledgers

**Input:** as case 1 for the figures (`P_mid` = 2.5, `D_sell(0.10)` = 5000, `MC_ob(0.5)` =
16000, Reachable = true), but three pools, each read at its own ledger, and `L_keel` = 1000.

| Pool | Supplied | `L_pool` | `\| L_pool − L_keel \|` |
|---|---|---|---|
| A | 500 | 1003 | 3 |
| B | 300 | 1006 | 6 |
| C | 200 | 960 | 40 |

```
pool A exposure = 500 × 2.5 = 1250
pool B exposure = 300 × 2.5 = 750
pool C exposure = 200 × 2.5 = 500
exposure_USDC   = 1250 + 750 + 500 = 2500
D_sell × h = 2500, MC_ob × m = 4000, C_max = 2500, binding: liquidation
exposure (2500) <= C_max (2500)   -> row 4, WITHIN
R_A = 2500 / 2500 = 1   R_liq = 2500 / 5000 = 0.5   R_man = 2500 / 16000 = 0.15625

L_pool minimum = min(1003, 1006, 960) = 960
L_pool maximum = max(1003, 1006, 960) = 1006
per pool gaps  = |1003 − 1000| = 3,  |1006 − 1000| = 6,  |960 − 1000| = 40
ledgerGap      = max(3, 6, 40) = 40
check from the asset row alone: max(|960 − 1000|, |1006 − 1000|) = max(40, 6) = 40
```

**Expected:** `WITHIN`, `R_A` shown `1.000000`, `R_liq` shown `0.500000`, `R_man` shown
`0.156250`. Asset row: `L_keel` 1000, `L_pool` minimum 960, `L_pool` maximum 1006,
`ledgerGap` **40**. Each per-pool row shows its own `L_pool` (1003, 1006, 960) and no
verdict. The figure 40 is neither `L_pool` maximum minus minimum (46), nor the distance of
the highest pool (6), nor that of the first pool (3): only the pool furthest from `L_keel`
sets the gap, and here it is the one read before `L_keel`.

---

## Case 8: exposure cannot be converted to USDC

**Input:** pool A supplied 100, no mid price (`priceSource` = none), `D_sell(0.10)` = 6000,
`MC_ob(0.5)` = 20000, Reachable = true, so `C_max` = min(3000, 5000) = 3000.

```
row 1: total supplied 100 is not 0                      no match
row 2: C_max = 3000 is not absent                       no match
row 3: C_max = 3000 is not 0                            no match
row 3' (12 section 5): supply, C_max > 0, no price      matches
exposure_USDC: no price, so absent (DEC-027 D3)
```

**Expected:** `EXPOSURE UNPRICED`. `exposure_USDC` absent and not 0, `R_A` absent, `R_liq`
and `R_man` absent, supplied 100 shown.

| Sub-case | Input change | Expected |
|---|---|---|
| 8b | as 8, but `C_max` = 0 (`D_sell` = 0, Reachable = false) | `EXCEEDS (C_max = 0)`: row 3 needs no price and comes first |
| 8c | as 8, but supplied 0 | `NO EXPOSURE`: row 1 needs no price. `exposure_USDC` absent and not 0 (DEC-027 D3), `R_A` absent |

## Case 8d: a price of 0 with supply

**Input:** pool A supplied 100, `P_mid` = 0, `D_sell(0.10)` = 6000, `MC_ob(0.5)` = 20000,
Reachable = true, so `C_max` = min(3000, 5000) = 3000.

```
row 1: total supplied is 100, not 0                     no match
         (read on exposure_USDC it would be 100 × 0 = 0, match, and give NO EXPOSURE:
          the defect that row 1 stated on supply removes)
row 2: C_max = 3000 is not absent                       no match
row 3: C_max = 3000 is not 0                            no match
row 3': a price of 0 is not a price (DEC-027 D2)         matches
exposure_USDC: no price, so absent and not 0 (DEC-027 D3)
```

**Expected:** `EXPOSURE UNPRICED`. **Not** `NO EXPOSURE`, and not `WITHIN`. `exposure_USDC`
absent, `R_A` absent, supplied 100 shown.

## Case 8e: no price and no `C_max`

**Input:** pool A supplied 100, no mid price, no `C_max` produced.

```
row 1: total supplied is 100, not 0                     no match
row 2: C_max is absent                                  matches, and it comes before row 3'
```

**Expected:** `UNKNOWN`. Not `EXPOSURE UNPRICED`. `exposure_USDC` absent (no price),
supplied 100 shown.

---

## Case 9: a tie between the two terms of `C_max`

**Input:** pool A supplied 100, `P_mid` = 10, `D_sell(0.10)` = 4000, `MC_ob(0.5)` = 8000,
Reachable = true.

```
exposure_USDC = 100 × 10                = 1000
D_sell × h    = 4000 × 0.5              = 2000          liquidation term
MC_ob × m     = 8000 × 0.25             = 2000          manipulation term
C_max         = min(2000, 2000)         = 2000          the two terms are equal
binding term: liquidation (tie rule, 12 section 4)
total supplied 100 not 0, C_max present, C_max not 0, a price exists
exposure (1000) <= C_max (2000)         -> row 4, WITHIN
R_A           = 1000 / 2000             = 0.5
shown, 6 places rounded up: 0.500000
R_liq         = 1000 / 4000             = 0.25
R_man         = 1000 / 8000             = 0.125
```

**Expected:** `WITHIN`. `R_A` shown `0.500000`. Binding term **liquidation**, and both terms
are reported separately as 2000 and 2000, so the tie is visible. `R_liq` 0.25 and `R_man`
0.125 are not on the same scale as `R_A` (`12` section 4): `R_A` is 0.5 and `R_liq` is
0.25, and the factor 2 between them is `1 / h`. Shown, 6 places rounded up: `R_A` `0.500000`,
`R_liq` `0.250000`, `R_man` `0.125000` (exact values with 6 decimals or fewer).

---

## Case 10: `NOT_MONITORED` (DEC-028)

**Input:** a reserve in two pools, pool A supplied 40, pool B supplied 60, of an asset Keel
does not monitor. No `P_mid`, no `C_max`. Both pools read at `L_pool` = 1003.

```
coverage = NOT_MONITORED       the asset is not in Keel's monitored set
total supplied = 40 + 60       = 100   (units of the asset, labelled upper bound)
exposure_USDC: no price exists, so absent (DEC-027 D3, DEC-028 point 4)
the verdict table is not evaluated: a verdict exists only if coverage = MONITORED
```

**Expected:** `coverage` `NOT_MONITORED`. Shown: supplied 100 in total, 40 and 60 per pool,
all labelled upper bound, `L_pool` 1003, `LedgerSeq`, `MethodologyVersion`. **Absent:**
verdict, `exposure_USDC`, `C_max`, `R_A`, `R_liq`, `R_man`, binding term, the three
caveats, `L_keel`, `ledgerGap`. The row is not blank and not 0, and it is not `UNKNOWN`:
row 2 is never evaluated for it.

## Case 11: `QUOTE_ASSET` (DEC-028)

**Input:** a reserve of the global quote asset, identified by its (code, issuer) pair, in
one pool: supplied 5000000, `L_pool` = 1003.

```
coverage = QUOTE_ASSET         the (code, issuer) pair is the quote asset's pair
total supplied = 5000000       (units of the asset, labelled upper bound)
exposure_USDC: absent (DEC-028 section 3 rejects pricing the quote asset at 1)
the verdict table is not evaluated
```

**Expected:** `coverage` `QUOTE_ASSET`. Shown: supplied 5000000, labelled upper bound,
`L_pool` 1003, `LedgerSeq`, `MethodologyVersion`. **Absent:** the same fields as case 10.
The supplied amount is the only figure, and it is not converted: 5000000 of the quote asset
is already a quantity of the asset every absolute figure is written in.

## Case 11b: the quote asset's code under another issuer (DEC-028 point 5)

**Input:** a reserve whose asset has the same code as the quote asset and a different
issuer, in one pool: supplied 5000000, `L_pool` = 1003. Keel does not monitor it.

```
the code matches the quote asset's code, the issuer does not
QUOTE_ASSET is decided by the (code, issuer) pair, never by the ticker (DEC-028 point 5)
the pair is not the quote asset's pair, and the asset is not monitored
coverage = NOT_MONITORED
```

**Expected:** `coverage` `NOT_MONITORED`, not `QUOTE_ASSET`. Fields as in case 10, with
supplied 5000000.

---

## What Al must verify before any of this moves

1. Every product, sum and ratio above, from the rule in `12`, not from this file.
2. That each synthetic `C_max` is what `08` produces from its two terms.
3. The rounding of `R_A`, `R_liq` and `R_man` (6 places, up, from the exact quotient) on
   cases 1b, 1c and 1d, because those are the only cases where the shown figure differs
   from the exact ratio. Case 1d also rests on the library's default division precision
   (16 places), which is an assumption stated in the case. Al recomputes every digit of
   the exact ratios there, which are the longest numbers in this file.
4. Case 4: `R_A` absent under `NO EXPOSURE`, although it would compute to 0.
5. Case 9: the tie rule, and that the two terms are reported as 2000 and 2000.
6. Cases 8c and 8d rest on DEC-027 (D1 row 1 on total supplied, D2 a price of 0 is no
   price, D3 `exposure_USDC` exists only with a price). In this file `exposure_USDC` and
   `R_A` are written as absent for 8c. Al recomputes it.
7. Cases 10, 11 and 11b rest on DEC-028. They carry no number that is computed, only
   absences, so the check is of which fields are absent and which are shown.
8. Pools read at different ledgers is settled by DEC-025 section 3.2, item 1: each pool row
   carries its own `L_pool`, the asset row shows the minimum and the maximum, and
   `ledgerGap` is the largest `| L_pool − L_keel |`. Case 7d exercises it. Cases 10 and 11
   still read all pools at one ledger, so their minimum and maximum are equal.
