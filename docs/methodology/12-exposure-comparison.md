# Keel: Comparing a Blend Reserve's Exposure with `C_max`

**Methodology version:** 1.3.0-draft
**Status:** DRAFT. Transcribes DEC-025 (ACCEPTED, 2026-11-23) as amended by DEC-027
(ACCEPTED, 2026-11-24). Written by Claude under DEC-026 section 2.3. Two kinds of mark, and every unmarked sentence cites the decision that
states it:

- `[OWNER TO CHOOSE]`: a choice no accepted decision makes. Section 3 (precision and
  rounding) and section 5 (the verdict when exposure cannot be converted to USDC, which
  DEC-025 section 3 leaves open). Each has options and one recommendation.
- `[OWNER TO CONFIRM]`: a sentence Claude drafted that no accepted decision states, though
  it follows from one or from a signed statement. The owner confirms it or deletes it.
  Sections 1, 4 and 8, and the unmonitored-asset paragraph of section 1, listed in
  section 9 items 8, 9, 10 and 12. Items 11 and 13 were closed by DEC-027.

An oracle says what the price is. `C_max` (`08-collateral.md`) says what size of
collateral that price can safely support. This file defines the one comparison that sets a
lender's actual exposure against that size, for an asset that appears as a reserve in a
Blend v2 pool.

It defines no new formula for `C_max`, introduces no threshold constant other than the
value 1 that is part of the definition of a ratio, and changes no existing definition.

---

## 1. What is compared

For each asset that is a reserve in at least one Blend v2 pool and that Keel monitors:

```
exposure_USDC = sum over pools p holding the asset of ( supplied_p × P_mid )
R_A           = exposure_USDC / C_max
```

- `exposure_USDC`, and each per-pool exposure `supplied_p × P_mid`, **exists only when
  `P_mid` exists**. With no price it is absent, including when total supplied is 0. A ratio
  built on an absent `exposure_USDC` (`R_A`, `R_liq`, `R_man`) is absent too. A `P_mid` of 0
  is no price (DEC-027, D3 and D2).
- `supplied_p` is the reserve's total supplied amount in that pool (DEC-025, D1: total
  supplied, not total collateral). It is labelled **"upper bound"**, wherever it is shown,
  because a pool's reserve keeps one `b_supply` that includes supply no user has enabled as
  collateral, and reserve level data cannot separate the two (DEC-025 section 2).
- `P_mid` is the USDC mid price of the asset at the Keel ledger (`03-reference-price.md`).
  Every absolute figure is in USDC (`02-pair-selection.md`, Q7). `[OWNER TO CONFIRM]`
  DEC-025 says exposure is "converted to USDC" and, in its open item, speaks of "no mid
  price because `priceSource` is none". That implies Keel's own mid price and does not name
  it.
- `C_max` is `08-collateral.md`, read and not changed. It is the aggregate capacity of the
  whole market for the asset, so it is compared with the total, never with one position
  (`08` section 2; DEC-025, D2 and D5).
- The headline is per asset (D2). Per-pool rows are a breakdown, **never a verdict**.

**Stated assumption.** `supplied_p` here is the amount in units of the asset. Converting
Blend's reserve `b_supply`, which is counted in bTokens, to underlying units happens before
this rule. As implemented it is `floor(b_supply × b_rate / 10^12)` in the token's smallest
unit, so **supply is rounded down** (`internal/blend/reader.go`, `suppliedTokens`; migration
`0012`). No methodology file defines it and no DEC states it. See section 9, item 4.

**Reserves of assets Keel does not monitor.** `[OWNER TO CONFIRM]` For such a reserve no
`C_max` exists and this comparison is not made. What the response shows for it is not defined
here. Statement 02 (`docs/funding/`, signed 23 November 2026) says it is shown with an
explicit status and the reason, never blank and never zero, but a signed statement is not an
accepted DEC, so it is not written here as a definition. See section 9, item 12.

## 2. The four verdicts

Evaluated in this order. **The first match wins** (DEC-025, D4).

| # | Condition | Verdict | Ratio |
|---|---|---|---|
| 1 | total supplied over all pools = 0 (DEC-027, D1) | `NO EXPOSURE`, whatever `C_max` is, including absent. `C_max` is still shown beside it, so a `C_max` of 0 stays visible | absent |
| 2 | `C_max` is absent (nil) | `UNKNOWN`. Never `EXCEEDS`, and never treated as 0 | absent |
| 3 | `C_max` = 0 | `EXCEEDS (C_max = 0)` | absent, no ratio |
| 4 | `R_A` > 1 | `EXCEEDS` | shown |
| 4 | `R_A` <= 1 | `WITHIN` | shown |

Every output carries exactly one of these values. A verdict is never blank. There is no
floor on `C_max` and no threshold other than 1 (DEC-025, D4, and the rejection of a floor).

**Where `R_A` = 1 falls.** On the `WITHIN` side. The boundary is inclusive, because `C_max`
is the maximum *safe* amount: an exposure exactly equal to it does not exceed it
(DEC-025, D4, item 4).

**A very large `R_A` is shown as it is.** DEC-025 gives USDx, about 161,000,000, as the
example: it is correct, so it is not capped, hidden or replaced by a category.

**Hiding zero-exposure rows was considered and rejected.** An empty reserve can receive
deposits, so its `C_max` is still informative.

Row 1 is stated on the total supplied amount and not on `exposure_USDC` (DEC-027, D1,
which amends DEC-025 section 1.5 item 1). It therefore needs no price, so a reserve with no
supply is `NO EXPOSURE` whether or not it has a price, and a reserve with supply and a price
of 0 does not reach it: a price of 0 is no price (DEC-027, D2), and such a reserve reaches
the unpriced row of section 5. Row 3 needs no price either, because any positive supply
exceeds a capacity of 0. Both follow from the order in DEC-025 and are stated here so that
they are not rediscovered as a special case. Section 5 inserts one more row, which needs a
price, after row 3.

## 3. Precision and rounding of `R_A`  `[OWNER TO CHOOSE]`

DEC-025 says `R_A` exactly 1 is `WITHIN`. It does not say how many decimals `R_A` carries
or how it is rounded. The question is not cosmetic: a ratio of 1.0000000001 rounded to six
decimals reads 1.000000, and a reader sees `1.000000` beside `EXCEEDS`.

**Whichever option is chosen, one rule holds and is stated here because it follows from
D4 without any choice:** the verdict is decided by comparing `exposure_USDC` with `C_max`
exactly, as decimals, without dividing and without rounding. `R_A` is a figure shown to
the reader. It is never the input of the verdict, and nothing downstream may recompute the
verdict from it (DEC-025 section 6).

| | Option P1 (recommended) | Option P2 |
|---|---|---|
| Shown precision | 6 decimal places | 6 decimal places |
| Rounding mode | **up** (towards the larger value, ceiling) | half up (round half away from zero) |
| Ratio exactly 1 | `1.000000`, `WITHIN` | `1.000000`, `WITHIN` |
| Ratio 1.0000000001 | `1.000001`, `EXCEEDS` | `1.000000`, `EXCEEDS` |
| Ratio 0.9999999999 | `1.000000`, `WITHIN` | `1.000000`, `WITHIN` |

Recommendation: **P1.** It follows `11-limitations.md` principle 1 (in every ambiguous
case choose the interpretation with the higher risk assessment). Under P1 the displayed
`R_A` can never read 1.000000 or less beside `EXCEEDS`, and can never read above 1 beside
`WITHIN`. The cost is that a ratio just under 1 can display as `1.000000` beside
`WITHIN`, as in the last row. Under P2, `1.000000` can appear beside `EXCEEDS`, as in the
middle row.

The number of places (6) is **chosen, not calibrated.** Al may choose a different count;
the property above does not depend on it. Whatever is chosen is stated in the response.

## 4. The binding term and the Detail view

The headline always names the binding term (DEC-025, 1.1):

- **liquidation**, when `D_sell(δ_liquidation) × h` is the smaller term of `C_max`, or
  when the manipulation term is unreachable;
- **manipulation**, when `MC_orderbookOnly(δ_critical) × m` is the smaller term.

Where the two terms are equal, liquidation is named, because it is the term that always
exists. **This tie rule is Claude's drafting and is not in DEC-025.** See section 9.

The Detail view shows two raw ratios as information only. They have **no thresholds**.
`[OWNER TO CONFIRM]` DEC-025 names `R_liq` and `R_man` but gives no formula for them. These
are the ones of memo 01 section 3 (a memo, not a DEC):

```
R_liq = exposure_USDC / D_sell(δ_liquidation)
R_man = exposure_USDC / MC_orderbookOnly(δ_critical)
```

A ratio whose denominator is 0 is absent and shown categorically. A manipulation cost of 0
with `Reachable` true is shown as "can be moved for free", not as a ratio. `R_man` is also
absent when the manipulation term is unreachable (DEC-025, D4 and section 6).

## 5. When exposure cannot be converted to USDC  `[OWNER TO CHOOSE]`

DEC-025 section 3 leaves this open and says the four verdicts "are not to be stretched
to cover it". This happens when `P_mid` is unavailable, for example when `priceSource` is
`none` (`03-reference-price.md`), or when it is 0, which is not a price (DEC-027, D2). In both cases `exposure_USDC` is absent
(DEC-027, D3).

The new case sits **after row 3 and before row 4** of section 2. Rows 1 to 3 do not need a
price, so a reserve with no supply, or with a `C_max` that is absent or 0, keeps the
verdict it would have had. Only a reserve that has supply, a positive `C_max`, and no
price reaches this row. **This placement is Claude's drafting.** See section 9.

Whichever option is chosen, the outcome is an **explicit value in the response**, never a
blank. The supplied amount in units of the asset is always shown, so the reader still
sees the quantity that could not be priced.

| | Option A: reuse `UNKNOWN`, add a reason | Option B (recommended): a fifth verdict |
|---|---|---|
| Verdict value | `UNKNOWN` | `EXPOSURE UNPRICED` |
| What tells the cases apart | a separate reason value: `C_MAX_ABSENT` or `EXPOSURE_NOT_PRICED` | the verdict itself |
| `exposure_USDC`, `R_A` | absent | absent |
| Number of verdicts | four, as DEC-025 | five |
| What it needs | a reason field in the contract | a DEC-025 amendment (fifth verdict) and a contract enum value |

Recommendation: **B.** DEC-025 section 3 says the four verdicts are not to be stretched,
and Option A stretches `UNKNOWN`, which today means one thing: `C_max` was not produced.
Under A a reader who looks only at the verdict cannot tell "Keel has no capacity figure"
from "Keel has no price", and those call for different responses. The cost of B is real: a
fifth value for the frontend to handle, and DEC-025 has to be amended before it is built.

Neither option is `EXCEEDS` and neither is `WITHIN`. A missing price is a missing
number, not evidence in either direction, and treating it as 0 would report `NO EXPOSURE`
for a reserve that has supply.

## 6. The three caveats

Always shown **beside the headline**, never only in the Detail view (DEC-025, D6):

1. The default parameters are **chosen, not calibrated** (`08-collateral.md`).
2. When the manipulation term is unreachable, a statement that **the verdict comes from the
   liquidation term only** (`08-collateral.md` section 1, the unreachable warning).
3. **Path payments and centralised exchange liquidity are not counted**
   (`11-limitations.md`, limitations 3 and 4), so the ratio may overstate the risk.

The exposure is labelled "upper bound" as in section 1. That is a label on a figure and is
not one of the three.

## 7. The two ledgers

Every comparison reads two things taken at different moments: the pool reading, and the
Keel reading that produced `C_max` and `P_mid`. Show **both ledger sequence numbers and
the gap between them** (DEC-025, D3).

```
ledgerGap = | L_pool − L_keel |        (an integer count of ledgers)
```

There is **no threshold N, no refusal, and no flag**, and the gap never changes the
verdict, the ratio or any caveat. A gap of 3 ledgers and a gap of 3,000 ledgers produce
the same verdict from the same inputs; the reader is shown the number and judges it.

This gap is unrelated to `MaxLedgerSpan` (DEC-011), which bounds a different thing, the
span of one reconstructed snapshot. The two are not compared and not combined.

`LedgerSeq` and `MethodologyVersion` appear on the output as on every other output
(`CLAUDE.md`, rule 1).

## 8. What the response carries

`[OWNER TO CONFIRM]` The list of fields below is transcribed from DEC-025 section 6, which
describes itself as "for later reference only ... not a decision". It is recorded here as a
statement of what the output must be able to show, and the contract is not specified.

All amounts and ratios are decimal strings. A ratio is **absent, not 0**, when its
denominator is 0, when the manipulation term is unreachable, when `exposure_USDC` is absent
because there is no price (DEC-027, D3), or when no verdict row that produces a ratio was
reached. An absent ratio is never read as 0 and never derived by the
reader from another figure.

Per asset: `exposure_USDC` (labelled upper bound, absent when there is no price), the supplied amount in units of the
asset, `C_max`, `R_A`, the binding term, the verdict, both ledger numbers and the gap, the
three caveats, `LedgerSeq` and `MethodologyVersion`. Per pool row: the same quantities for
that pool, and no verdict. The contract that carries these belongs to `docs/api/` under
DEC-003 and is not specified here.

## 9. Open items this text does not settle

1. **Section 3**, precision and rounding: `[OWNER TO CHOOSE]`.
2. **Section 5**, the verdict when exposure cannot be converted: `[OWNER TO CHOOSE]`.
3. **Where the verdict row for an unpriced exposure sits** (section 5), and the **tie rule
   for the binding term** (section 4): drafting choices of Claude, stated so Al can reverse
   them. Neither is in DEC-025.
4. **bTokens to underlying units** (section 1). It is implemented and recorded in code and
   in migration `0012`: supply is `floor(b_supply × b_rate / 10^12)`, rounded down, and a
   borrowed amount (not used by this rule) is rounded up, as the pool contract does. It is
   in no methodology file and in no DEC. Whether it is a methodology definition or a
   reading detail is the owner's. It moves `exposure_USDC` by at most one smallest unit of
   the token per reserve, before the price.
5. **Pool readings at different ledgers.** The text assumes one pool ledger per
   comparison. If the twelve pools are read at different ledgers, section 7 has more than
   one `L_pool` to show. DEC-025 does not say which is shown.
6. **Sign of the gap.** The text shows an absolute value and both ledger numbers, so the
   direction is recoverable. DEC-025 says "the gap" only.
7. **The ratio under `NO EXPOSURE`.** Section 2 shows it as absent. With a positive
   `C_max` it is computable and equals 0. DEC-025 does not say which is shown.
8. **`[OWNER TO CONFIRM]` The price used to convert supply to USDC** (section 1): Keel's mid
   price at the Keel ledger, inferred from DEC-025 section 3, not named by it.
9. **`[OWNER TO CONFIRM]` The formulas of `R_liq` and `R_man`** (section 4): from memo 01,
   not from a DEC.
10. **`[OWNER TO CONFIRM]` The field list of section 8**, taken from a section of DEC-025
    that says it is not a decision.
11. **CLOSED by DEC-027, D2.** A price of 0 is no price (section 5), which makes it the
    unpriced case and not `NO EXPOSURE`. The number is kept so that references to it hold.
12. **`[OWNER TO CONFIRM]` Reserves of assets Keel does not monitor** (section 1): 15 of the
    28 census reserves that hold supply, USDC among them. Statement 02 governs them and is
    not a DEC. Whether a DEC should record it is the owner's.
13. **CLOSED by DEC-027, D1.** Row 1 of section 2 is stated on total supplied and not on
    `exposure_USDC`, which DEC-025 used. The number is kept so that references to it hold.

---

## Version history

| Version | Change |
|---|---|
| 1.3.0-draft | Written, 24 November 2026, as the transcription of DEC-025 under DEC-026. New definition: the comparison of a Blend reserve's exposure with `C_max`. **Two choices are open** (`[OWNER TO CHOOSE]`, sections 3 and 5) and drafted sentences await confirmation (`[OWNER TO CONFIRM]`, section 9 items 8 to 13, of which 11 and 13 are now closed). Revised the same day after a review: row 1 of section 2 restated on supply, the bToken conversion item corrected, section 9 renumbered into order. Revised again the same day to follow DEC-027 (priced-exposure package): `exposure_USDC` exists only with a price, row 1 on total supplied, a price of 0 is no price; section 9 items 11 and 13 closed, four `[OWNER TO CONFIRM]` sentences remain (items 8, 9, 10, 12). The version stays 1.3.0-draft because the draft has not been ratified; whether a ratified change to a verdict rule bumps it is DEC-014's rule and the owner's call. No change to `08`'s formulas, no new threshold constant |
