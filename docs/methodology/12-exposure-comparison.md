# Keel: Comparing a Blend Reserve's Exposure with `C_max`

**Methodology version:** 1.5.0-draft
**Status:** RATIFIED by Al, 29 November 2026, at `1.3.0-draft` (DEC-014 section 10.2). Transcribes DEC-025 (ACCEPTED, 2026-11-23) as amended by
its sections 3.1, 3.2 and 3.3, DEC-027 (2026-11-24) and DEC-028 (ACCEPTED, 2026-11-24).
Written by Claude under DEC-026 section 2.3. A sentence that states a rule cites the
decision that states it. Four other kinds of source are cited, each by name where it
appears: a methodology file (`02`, `03`, `08`, `11`), `CLAUDE.md`, the contract (DEC-003
section 12 and `docs/api/keel-openapi.yaml`), and **memo 01**
(`docs/funding/sow-2-memo-01-exposure-comparison-rule.md`), which supplies the formulas of
`R_liq` and `R_man` (section 4), confirmed by DEC-025 section 3.2 (item C9). A sentence that
only explains cites nothing.

There is no `[OWNER TO CHOOSE]`, no `[OWNER TO CONFIRM]` and no open item left. The owner
ratified this file by commit on 29 November 2026. Ratifying changed no definition, so the
version stays `1.3.0-draft` (DEC-014 section 10.2). The `-draft` suffix belongs to the whole
set and stays while the thresholds in `09` are chosen rather than calibrated.

An oracle says what the price is. `C_max` (`08-collateral.md`) says what size of
collateral that price can safely support. This file defines the one comparison that sets a
lender's actual exposure against that size, for an asset that appears as a reserve in a
Blend v2 pool. Every reserve of every pool Keel reads is in scope of the response, and the
comparison itself is made for the reserves of assets Keel monitors (DEC-028, points 1 to 3).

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
  Every absolute figure is in USDC (`02-pair-selection.md`, Q7). It is Keel's own mid
  price, not the price of the oracle a Blend pool is configured with (DEC-025 section 3.2,
  item C8).
- `C_max` is `08-collateral.md`, read and not changed. It is the aggregate capacity of the
  whole market for the asset, so it is compared with the total, never with one position
  (`08` section 2; DEC-025, D2 and D5).
- The headline is per asset (D2). Per-pool rows are a breakdown, **never a verdict**.

**From bTokens to units of the asset (a definition).** `supplied_p` is the amount in units
of the asset. Blend's reserve `b_supply` is counted in bTokens, and the conversion is

```
supplied_units = floor( b_supply × b_rate / 10^12 )     in the token's smallest unit
```

written in whole tokens afterwards. **Supply is rounded down** (DEC-025 section 3.1, item
2). A borrowed amount is not used by this rule. The implementation is
`internal/blend/reader.go`, `suppliedTokens`.

**Which reserves are compared.** Every reserve of every Blend v2 pool Keel reads appears in
the response. Each asset row carries a required `coverage`, exactly one of `MONITORED`
(Keel monitors the asset, so the comparison of this file is made), `QUOTE_ASSET` (the asset
is the global quote asset, in which every absolute figure is denominated, so comparing it
with a capacity measured in itself has no meaning) and `NOT_MONITORED` (no `C_max` and no
`P_mid` exist) (DEC-028, points 1 and 2).

- A verdict exists if and only if `coverage` is `MONITORED`. The same holds for `C_max`,
  `R_A`, `R_liq`, `R_man`, the binding term, the three caveats of section 6, `L_keel` and
  `ledgerGap` (DEC-028, point 3).
- A row that is not `MONITORED` still shows the supplied amount in units of the asset, in
  total and per pool, labelled "upper bound", with `L_pool`, `LedgerSeq` and
  `MethodologyVersion`. `exposure_USDC` is absent (DEC-028, point 4; DEC-027 D3).
- `QUOTE_ASSET` is decided by the asset's (code, issuer) pair and never by its ticker. An
  asset with the quote asset's code and another issuer is `NOT_MONITORED` (DEC-028,
  point 5).

## 2. The five verdicts

Evaluated in this order, for a row whose `coverage` is `MONITORED` (DEC-028, point 3). **The
first match wins** (DEC-025, D4). The fifth verdict and its position are DEC-025 section 3.1.

| # | Condition | Verdict | `R_A` |
|---|---|---|---|
| 1 | total supplied over all pools = 0 (DEC-027, D1) | `NO EXPOSURE`, whatever `C_max` is, including absent. `C_max` is still shown beside it, so a `C_max` of 0 stays visible | absent |
| 2 | `C_max` is absent (nil) | `UNKNOWN`. Never `EXCEEDS`, and never treated as 0 | absent |
| 3 | `C_max` = 0 | `EXCEEDS (C_max = 0)` | absent, no ratio |
| after 3 | supply, `C_max` > 0, and no price (DEC-025 section 3.1; a price of 0 is no price, DEC-027 D2) | `EXPOSURE UNPRICED` | absent |
| 4 | `R_A` > 1 | `EXCEEDS` | shown |
| 4 | `R_A` <= 1 | `WITHIN` | shown |

Every `MONITORED` row carries exactly one of these values. A verdict is never blank. A row
that is not `MONITORED` has no verdict at all, and that is not a blank (DEC-028, point 3).
There is no floor on `C_max` and no threshold other than 1 (DEC-025, D4, and the rejection
of a floor).

**`R_A` exists only when row 4 is reached.** Under `NO EXPOSURE` it is absent, even when
`C_max` is positive and the ratio would compute to 0 (DEC-025 section 3.2, item B7). "No
ratio" in row 3 is `R_A`. `R_liq` and `R_man` follow a different rule, which does not depend
on the verdict row (section 4; DEC-025 section 3.3).

**Where `R_A` = 1 falls.** On the `WITHIN` side. The boundary is inclusive, because `C_max`
is the maximum *safe* amount: an exposure exactly equal to it does not exceed it
(DEC-025, D4, item 4).

**A very large `R_A` is shown as it is** (DEC-025, section 1.5). DEC-025 gives USDx, about 161,000,000, as the
example: it is correct, so it is not capped, hidden or replaced by a category.

**Hiding zero-exposure rows was considered and rejected.** An empty reserve can receive
deposits, so its `C_max` is still informative (DEC-025, section 1.5).

Row 1 is stated on the total supplied amount and not on `exposure_USDC` (DEC-027, D1,
which amends DEC-025 section 1.5 item 1). It therefore needs no price, so a reserve with no
supply is `NO EXPOSURE` whether or not it has a price, and a reserve with supply and a price
of 0 does not reach it: a price of 0 is no price (DEC-027, D2), and such a reserve reaches
the unpriced row of section 5. Row 3 needs no price either, because any positive supply
exceeds a capacity of 0. Both follow from the order in DEC-025 and are stated here so that
they are not rediscovered as a special case. The row after row 3 is the one that needs a
price (section 5).

## 3. Precision and rounding of the three ratios

DEC-025 says `R_A` exactly 1 is `WITHIN`. It does not say how many decimals a ratio carries
or how it is rounded. **`R_A`, `R_liq` and `R_man` are each shown to 6 decimal places,
rounded up (towards the larger value, ceiling)** (DEC-025 section 3.2, items A1 and 2, option
P1).

**The ceiling is taken from the exact quotient.** The rounding is applied to the exact
result of the division, never to a quotient that was first computed at a limited precision
and then rounded. A quotient cut at the default precision of the decimal library can lose an
excess smaller than that precision before the ceiling sees it, and the ceiling of what is
left reads `1.000000` beside `EXCEEDS` for a ratio such as 1 + 1e-20 (DEC-025 section 3.2,
item 3). The same applies to `R_liq` and `R_man`.

**The verdict never depends on the shown figure.** It is decided by comparing
`exposure_USDC` with `C_max` exactly, as decimals, without dividing and without rounding
(DEC-025, D4). `R_A` is a figure shown to the reader. It is never the input of the verdict,
and nothing downstream may recompute the verdict from it (DEC-025 section 6).

| Ratio | Shown | Verdict |
|---|---|---|
| exactly 1 | `1.000000` | `WITHIN` |
| 1.0000000001 | `1.000001` | `EXCEEDS` |
| 1 + 1e-20 | `1.000001` | `EXCEEDS` |
| 0.9999999999 | `1.000000` | `WITHIN` |

Why up: `11-limitations.md` principle 1 says that in every ambiguous case the interpretation
with the higher risk assessment is chosen. The displayed `R_A` can therefore never read
1.000000 or less beside `EXCEEDS`, and can never read above 1 beside `WITHIN`. The cost is
that a ratio just under 1 can display as `1.000000` beside `WITHIN`, as in the last row.

The number of places (6) is **chosen, not calibrated** (DEC-025 section 3.2, item A1), and
the property above does not depend on it. The count and the rounding mode are stated in the
response. They apply to all three ratios.

## 4. The binding term and the Detail view

Whenever `C_max` exists, the headline names the binding term (DEC-025, 1.1). Where `C_max`
is absent (row 2) there is no term to name, and none is shown:

- **liquidation**, when `D_sell(δ_liquidation) × h` is the smaller term of `C_max`, or
  when the manipulation term is unreachable;
- **manipulation**, when `MC_orderbookOnly(δ_critical) × m` is the smaller term.

Where the two terms are equal, liquidation is named, because it is the term that always
exists (DEC-025 section 3.2, item B3b). Both terms are still reported
separately, so a tie is visible as two equal figures and not hidden by the name.

When the manipulation term is unreachable it is reported as **absent**, not as the product
`MC_orderbookOnly(δ_critical) × m`, because that product is not the cost of reaching anything
(`08` section 1). "Both terms are reported separately" applies when both exist (DEC-025
section 3.4, item 1).

The Detail view shows two raw ratios as information only. They have **no thresholds**.
DEC-025 names `R_liq` and `R_man`. Their formulas are those of memo 01 section 3,
confirmed by the owner (DEC-025 section 3.2, item C9):

```
R_liq = exposure_USDC / D_sell(δ_liquidation)
R_man = exposure_USDC / MC_orderbookOnly(δ_critical)
```

**These raw ratios are not comparable with `R_A`.** The factors `h` and `m` separate them:
`R_A` divides by `C_max`, which is the smaller of `D_sell × h` and `MC_orderbookOnly × m`,
and the raw ratios divide by `D_sell` and `MC_orderbookOnly` themselves. A value of 0.4 in
`R_liq` is not a value of 0.4 in `R_A`. They must not be shown on the same scale (DEC-025
section 3.2, item C9). They share the display rule of `R_A`, 6 places rounded up from the
exact quotient (section 3), and that shared rule is a rounding rule only, not a shared scale.

**When the two raw ratios exist.** They do not depend on which verdict row was reached
(DEC-025 section 3.3). Each exists when, and only when, `exposure_USDC` exists and is
greater than 0, and its own denominator exists and is greater than 0. So `R_liq` can exist
under `EXCEEDS (C_max = 0)`, and neither exists under `NO EXPOSURE` or `EXPOSURE UNPRICED`.
`R_A` is not governed by this rule: it exists only at row 4 (section 2).

A ratio whose denominator is 0 is absent and shown categorically. A manipulation cost of 0
with `Reachable` true is shown as "can be moved for free", not as a ratio. `R_man` is also
absent when the manipulation term is unreachable (DEC-025, D4 and section 6).

## 5. When exposure cannot be converted to USDC

DEC-025 section 3 left this open. DEC-025 section 3.1 closes it with a fifth verdict,
**`EXPOSURE UNPRICED`** (item A2, option B). This happens
when `P_mid` is unavailable, for example when `priceSource` is `none`
(`03-reference-price.md`), or when it is 0, which is not a price (DEC-027, D2). In both cases
`exposure_USDC` is absent (DEC-027, D3).

The verdict sits **after row 3 and before row 4** of section 2 (DEC-025 section 3.1 and
section 3.2, item B3a). Rows 1 to 3 do not need a price, so a reserve with no supply, or with a
`C_max` that is absent or 0, keeps the verdict it would have had. Only a reserve that has
supply, a positive `C_max`, and no price reaches it, and only when its `coverage` is
`MONITORED` (DEC-025 section 3.1; DEC-028, point 3). When there is no price and no `C_max`,
row 2 comes first and the verdict is `UNKNOWN`.

`exposure_USDC`, `R_A`, `R_liq` and `R_man` are absent. The supplied amount in units of the
asset is always shown, so the reader still sees the quantity that could not be priced.

Neither `EXCEEDS` nor `WITHIN` applies. A missing price is a missing number, not evidence in
either direction, and treating it as 0 would report `NO EXPOSURE` for a reserve that has
supply.

The alternative of reusing `UNKNOWN` with a reason field was rejected: it stretches
`UNKNOWN`, which says "Keel did not produce a capacity figure", and a reader of the verdict
alone could not tell a missing `C_max` from a missing price (DEC-025 section 3.1).

## 6. The three caveats

Always shown **beside the headline**, never only in the Detail view (DEC-025, D6), on every
row whose `coverage` is `MONITORED` and on no other (DEC-028, point 3):

1. The default parameters are **chosen, not calibrated** (`08-collateral.md`).
2. When the manipulation term is unreachable, a statement that **the verdict comes from the
   liquidation term only** (`08-collateral.md` section 1, the unreachable warning). It is **not
   shown when `C_max` is absent**: with no `C_max` there is no liquidation term and no
   reachability figure for the statement to describe (DEC-025 section 3.4, item 2).
3. **Path payments and centralised exchange liquidity are not counted**
   (`11-limitations.md`, limitations 3 and 4), so the ratio may overstate the risk.

The exposure is labelled "upper bound" as in section 1. That is a label on a figure and is
not one of the three.

## 7. The two ledgers

Every comparison reads two things taken at different moments: the pool reading, and the
Keel reading that produced `C_max` and `P_mid`. Show **both ledger sequence numbers and
the gap between them** (DEC-025, D3). `L_keel` and the gap exist for `MONITORED` rows only
(DEC-028, point 3). `L_pool` is shown on every row (DEC-028, point 4).

**There is one `L_pool` per pool, not one per comparison.** The pools are read one after the
other, each remote call takes its own ledger, and consistency holds within a pool and not
across pools, so the pools that hold an asset can have been read at different ledgers
(DEC-025 section 3.2, item 1). The reader is not changed. Therefore:

- **every per-pool row carries its own `L_pool`**, on every row whatever its `coverage`
  (DEC-028, point 4);
- **the asset row shows `L_pool` minimum and `L_pool` maximum** over the pools that hold the
  asset, on every row whatever its `coverage`. For an asset in one pool they are equal;
- **the gap is the largest over the pools**, and it exists for `MONITORED` rows only:

```
ledgerGap = max over pools p holding the asset of | L_pool,p − L_keel |   (an integer count of ledgers)
```

The gap is not `L_pool` maximum minus `L_pool` minimum, and not the distance of one chosen
pool. It is the distance of the pool furthest from `L_keel`, which is the larger of
`| L_pool minimum − L_keel |` and `| L_pool maximum − L_keel |`, so the two asset level
numbers and `L_keel` are enough to check it. The gap is an absolute value, and every ledger
number is shown beside it, so the direction is recoverable per pool (DEC-025 section 3.2,
item B6).

There is **no threshold N, no refusal, and no flag**, and the gap never changes the
verdict, the ratio or any caveat. A gap of 3 ledgers and a gap of 3,000 ledgers produce
the same verdict from the same inputs; the reader is shown the number and judges it.

This gap is unrelated to `MaxLedgerSpan` (DEC-011), which bounds a different thing, the
span of one reconstructed snapshot. The two are not compared and not combined.

`LedgerSeq` and `MethodologyVersion` appear on the output as on every other output
(`CLAUDE.md`, rule 1).

## 8. What the response carries

The list of fields below is what the output must be able to show. It is transcribed from
DEC-025 section 6, which describes itself as "for later reference only ... not a decision",
and the owner confirmed it as that statement (DEC-025 section 3.2, item C10). The contract
is not specified here.

All amounts and ratios are decimal strings. A ratio is **absent, not 0**, when its
denominator is 0, when the manipulation term is unreachable (`R_man`), when `exposure_USDC`
is absent because there is no price (DEC-027, D3), when `exposure_USDC` is 0 (DEC-025
section 3.3), and, for `R_A` only, when row 4 was not reached (section 2). An absent ratio is
never read as 0 and never derived by the reader from another figure.

Per asset: `coverage` (required, DEC-028 point 2), `exposure_USDC` (labelled upper bound,
absent when there is no price), the supplied amount in units of the asset, `L_pool`
minimum and maximum over the pools (section 7), `LedgerSeq` and `MethodologyVersion`. For a
`MONITORED` row only: `C_max`, `R_A`, `R_liq` and `R_man` where they exist (sections 2 and
4), the binding term where `C_max` exists, the verdict, `L_keel` and the gap (the largest
over the pools), the three caveats (DEC-028, point 3).

Per pool row: the pool, **that pool's own `L_pool`**, the supplied amount in units of the
asset, and that pool's exposure in USDC where a price exists. **No `C_max`, no ratio, no
binding term, no caveat and no verdict.** `C_max` is the capacity of the whole market for
the asset, so a per-pool row is a breakdown and never a comparison (DEC-025, D2, D5 and
section 1.3; this is also the field set of the schema `ExposurePool` in contract 1.10.0,
DEC-003 section 12.1). The contract that carries these belongs to `docs/api/` under DEC-003
and is not specified here.

## 9. Open items and how each was settled

The numbers are kept so that references to them hold. Every decision of Al's of
24 November 2026 that this file rests on is recorded in DEC-025 sections 3.1 and 3.2, and
the table in section G of `docs/funding/sow-2-d1-week1-05-decision-sheet.md` is the earlier
record of the same decisions.

1. **CLOSED.** Section 3, precision and rounding: 6 places, rounded up, for `R_A`, `R_liq`
   and `R_man`, taken from the exact quotient (DEC-025 section 3.2, items A1, 2 and 3).
2. **CLOSED.** Section 5, the verdict when exposure cannot be converted: a fifth verdict,
   `EXPOSURE UNPRICED` (DEC-025 section 3.1; item A2).
3. **CLOSED.** Where the unpriced row sits: after row 3 and before row 4 (DEC-025 section
   3.1 and section 3.2, item B3a). The tie rule for the binding term: liquidation is named,
   and both terms are reported separately (DEC-025 section 3.2, item B3b).
4. **CLOSED.** bTokens to underlying units is a methodology definition, section 1
   (DEC-025 section 3.1, item 2; item B4).
5. **CLOSED.** Pool readings at different ledgers. Each per-pool row carries its own
   `L_pool`, the asset row shows `L_pool` minimum and maximum, and `ledgerGap` is the
   largest `| L_pool − L_keel |` over the pools. The reader is not changed (DEC-025 section
   3.2, item 1; item B5). The check of the reader that preceded it is in section G of the
   decision sheet.
6. **CLOSED.** Sign of the gap: an absolute value, with every ledger number shown
   (DEC-025 section 3.2, item B6).
7. **CLOSED.** The ratio under `NO EXPOSURE`: `R_A` is absent. It exists only when row 4 is
   reached (DEC-025 section 3.2, item B7).
8. **CLOSED.** The price used to convert supply to USDC is Keel's own mid price at the Keel
   ledger, not the Blend oracle's (DEC-025 section 3.2, item C8).
9. **CLOSED.** The formulas of `R_liq` and `R_man` are those of memo 01, with the sentence in
   section 4 that they are not comparable with `R_A` (DEC-025 section 3.2, item C9).
10. **CLOSED.** The field list of section 8 is what the response must be able to show
    (DEC-025 section 3.2, item C10).
11. **CLOSED by DEC-027, D2.** A price of 0 is no price (section 5), which makes it the
    unpriced case and not `NO EXPOSURE`.
12. **CLOSED by DEC-028.** Reserves of assets Keel does not monitor appear in the response
    with a `coverage` status and no verdict (section 1).
13. **CLOSED by DEC-027, D1.** Row 1 of section 2 is stated on total supplied and not on
    `exposure_USDC`, which DEC-025 used.
14. **CLOSED by DEC-025 section 3.3.** On which verdict rows `R_liq` and `R_man` exist: when
    `exposure_USDC` and their denominator exist and are above 0, whichever row was reached
    (section 4).
15. **CLOSED by DEC-025 section 3.4.** The manipulation term is reported as absent when it is
    unreachable (section 4), and caveat 2 is not shown when `C_max` is absent (section 6).

---

## Version history

| Version | Change |
|---|---|
| 1.3.0-draft | Written, 24 November 2026, as the transcription of DEC-025 under DEC-026. New definition: the comparison of a Blend reserve's exposure with `C_max`. **Two choices are open** (`[OWNER TO CHOOSE]`, sections 3 and 5) and drafted sentences await confirmation (`[OWNER TO CONFIRM]`, section 9 items 8 to 13, of which 11 and 13 are now closed). Revised the same day after a review: row 1 of section 2 restated on supply, the bToken conversion item corrected, section 9 renumbered into order. Revised again the same day to follow DEC-027 (priced-exposure package): `exposure_USDC` exists only with a price, row 1 on total supplied, a price of 0 is no price; section 9 items 11 and 13 closed, four `[OWNER TO CONFIRM]` sentences remain (items 8, 9, 10, 12). The version stays 1.3.0-draft because the draft has not been ratified; whether a ratified change to a verdict rule bumps it is DEC-014's rule and the owner's call. No change to `08`'s formulas, no new threshold constant |
| 1.3.0-draft (second revision) | 24 November 2026. Owner decisions recorded and applied, the version unchanged: `R_A` shown to 6 places rounded up; a fifth verdict `EXPOSURE UNPRICED` after row 3 (DEC-025 section 3.1); the bToken to underlying conversion written as a definition in section 1; the `coverage` scope of DEC-028 in sections 1, 2, 6, 7 and 8; the sentence in section 4 that `R_liq` and `R_man` are not comparable with `R_A`; `R_A` absent under `NO EXPOSURE`. Section 9 items 1 to 4, 6 to 10 and 12 closed, item 5 open. No `[OWNER TO CHOOSE]` or `[OWNER TO CONFIRM]` remains. Whether this bumps the version is DEC-014's rule and the owner's call at ratification. No change to `08`'s formulas, no new threshold constant |
| 1.3.0-draft (third revision) | 24 November 2026. Cited DEC-025 section 3.2 in place of "owner decision of 24 November 2026" everywhere, and dropped the second non-DEC citation from the header. Section 3 now fixes the display of all three ratios (6 places, rounded up) and takes the ceiling from the exact quotient. Section 7: one `L_pool` per pool, `L_pool` minimum and maximum on the asset row, and `ledgerGap` as the largest `| L_pool − L_keel |` over the pools, with the reader unchanged. Section 8 lists `R_liq`, `R_man` and the per-pool `L_pool`. Section 9 item 5 closed, so no item is open. Version unchanged. No change to `08`'s formulas, no new threshold constant |
| 1.3.0-draft (fourth revision) | 24 November 2026. After a review of the draft: section 4 and section 8 now say when `R_liq` and `R_man` exist (DEC-025 section 3.3, a new section 9 item 14); the binding term is named whenever `C_max` exists, not "always"; the per-pool row of section 8 lists its fields and no ratio, `C_max`, caveat or verdict, as the contract does; the status line no longer claims that every sentence cites a DEC, and a stray word in section 5 is removed. Section 9 has no open item. Version unchanged. No change to `08`'s formulas, no new threshold constant |
| 1.3.0-draft (fifth revision) | 28 November 2026. After the DEC-029 review: section 4 states that an unreachable manipulation term is reported as absent, section 6 that caveat 2 is not shown when `C_max` is absent, both citing DEC-025 section 3.4; section 9 item 15 added and closed. Version unchanged. No change to `08`'s formulas, no new threshold constant |
| 1.3.0-draft (ratified) | 29 November 2026. Ratified by Al, by commit. No definition, formula, threshold or verdict row changed: the status line now reads RATIFIED and the sentence that the draft awaits ratification is replaced. The version stays `1.3.0-draft` under DEC-014 section 10.2, because section 10 moves the document version only when a definition is written or changed. Rejected: `1.3.0`, which would say the whole set is settled while `09`'s thresholds are chosen, and `1.4.0-draft`, on the ground that the five revisions above changed rules under one label; they did, but all before anything was in force |
| 1.4.0-draft | Header synced to the version in force, 2 December 2026. **No content change in this file.** `1.4.0-draft` is the version in which `13-collapse-timeline.md` was written under DEC-030 and DEC-026. Under DEC-014 section 10 the document set carries one version and the engine version is unchanged |
| 1.5.0-draft | Header synced to the version in force, 3 December 2026. **No content change in this file.** `1.5.0-draft` is the version in which section 11 of `13-collapse-timeline.md` was written under DEC-031 and DEC-026. Under DEC-014 section 10 the document set carries one version and the engine version is unchanged |
