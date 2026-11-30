# DEC-025: The rule that compares a Blend reserve's exposure with Keel's figures

**Status:** **ACCEPTED, 2026-11-23, with one item open (section 3).** Decided by the
project owner in discussion on 23 November 2026 and recorded here from the owner's
written statement of the decisions. Drafted by Claude, first as PROPOSED earlier the same
day; the choices are the owner's, the transcription is not.
**Date drafted:** 2026-11-23
**Kind:** Methodology. It adds a definition to `docs/methodology/` (RED, so Al writes it)
and one derived figure to the API. It changes no existing formula and no threshold, and it
introduces no new threshold constant.
**Depends on:** `docs/methodology/08-collateral.md` (`C_max`, which it reads and does not
change); `docs/funding/sow-2-statement-02-reserves-without-a-keel-figure.md` (signed
23 November 2026); migration 0012 and `internal/blend` (the readings it compares).
**Evidence it rests on:** `docs/funding/sow-2-memo-01-exposure-comparison-rule.md` and
`sow-2-memo-02-exposure-rule-tested-against-february.md`. Memo 02 supersedes memo 01 on D4,
and its section 4 was corrected on 23 November 2026 (see section 2).
**Zone:** `docs/decisions/` (YELLOW).

---

## 1. The decision

For each asset that appears as a reserve in any Blend v2 pool and that Keel monitors, Keel
reports, at a stated pair of ledgers, an exposure, `C_max`, and a verdict, as follows.

### 1.1 Option: A as the verdict, B as detail

- The headline verdict is based on `R_A = exposure_USDC / C_max` with threshold 1.
- The headline always shows the binding term: liquidation (`h` = 0.5) or manipulation
  (`m` = 0.25). When the manipulation term is unreachable, liquidation is the binding term.
- `R_liq` and `R_man` are shown in a "Detail" view as information only. They have **no
  thresholds**. No new threshold constant is introduced.

### 1.2 D1: exposure is total supplied

Exposure is the reserve's `b_supply` converted to USDC, labelled **"upper bound"**.

### 1.3 D2: per asset is the headline

Exposure is summed across all pools holding the asset and compared against that asset's
single `C_max`. Per-pool rows appear below as a breakdown only, never as a verdict.

### 1.4 D3: both ledger numbers, and the gap

Show both ledger numbers (the pool read and the Keel read) and the gap between them. There
is **no threshold N, no refusal and no flag**.

### 1.5 D4: four categorical verdicts, never blank, no floor

Evaluated in this order; the first match wins:

1. exposure = 0 gives `NO EXPOSURE`, whatever `C_max` is (including absent). `C_max` is
   still shown beside it, so a `C_max` of 0 stays visible.
2. `C_max` absent (nil) gives `UNKNOWN`. Never `EXCEEDS`, never treated as 0.
3. `C_max` = 0 gives `EXCEEDS (C_max = 0)`, with no ratio.
4. `R_A` > 1 gives `EXCEEDS`; `R_A` <= 1 gives `WITHIN`. The boundary is inclusive: `R_A`
   exactly 1 is `WITHIN`, because `C_max` is the maximum *safe* amount.

Further rules:

- A very large `R_A` (for example USDx, about 161,000,000) is still shown, because it is
  correct.
- In the Detail view, any ratio whose denominator is 0 is absent and shown categorically.
  For example, a manipulation cost of 0 with `reachable: true` is shown as "can be moved
  for free", not as a ratio.
- Memo 02's "below a floor" wording is rejected: a floor would be a new chosen constant.
- Hiding zero-exposure rows was considered and rejected: an empty reserve can receive
  deposits, so its `C_max` is still informative.

### 1.6 D5: `C_max` is aggregate capacity

`C_max` is the aggregate capacity of the whole market for the asset, not a per-position
limit. `08-collateral.md` does not state this yet. Al will add it.

### 1.7 D6: three caveats, always beside the headline

Never only in Detail:

1. "chosen, not calibrated" (already required by the methodology);
2. when the manipulation term is unreachable, a statement that the verdict comes from the
   liquidation term only;
3. limitations 3 and 4 of `11-limitations.md`: path payments and centralised exchange
   liquidity are not counted, so the ratio may overstate the risk.

### 1.8 Two further decisions

- **Hubble query before adopting: no.** The rule is adopted now. The February 2026 result
  in memo 02 section 4 stays labelled as an estimate. The Hubble query is a follow-up
  item. Using it would need its own decision against DEC-002, which is not made here.
- **Correct the report's "$61 million": yes.** The recorded fact is 61,249,278.3064502 XLM,
  about $10.97 million at the approximate price named in
  `2026-08-31-ustry-reserve-config-history.md`. Done on 23 November 2026 in
  `docs/report/blend-february-2026.md` section 2, and nothing else in that file changed.

## 2. What it rests on

On 22 February 2026, about nine minutes before the manipulation (ledger 61340172), the
engine's `C_max` for USTRY was $56,869.91; at ledger 61340262 it was 0. The attacker's
position is not verified on chain. Two secondary sources give about 149,876 and 153,003
USTRY, and an independent solution of the health factor, using both recorded borrows and a
traced XLM price, gives about 149,000 to 154,000. Across every input set tried, `R_A` at
61340172 lies between about 2.6 and 3.2 and both raw ratios stay at or below 0.80. So A
with a threshold of 1 flags that position before the attack, and B read against raw
figures with a threshold of 1 does not (memo 02, section 4). **It is a result from
secondary sources and an estimate, and it stays labelled so.**

**A fact established on 23 November 2026 about D1.** In the Blend pool contract
(`blend-capital/blend-contracts-v2`, tag `v2.0.0`, commit `c19abee5b9`), both
`add_collateral` (`pool/src/pool/user.rs` line 130) and `add_supply` (line 169) execute
`reserve.data.b_supply += amount`. A user's position keeps `collateral` and `supply`
(uncollateralised) separately, but the reserve keeps one `b_supply`. So `b_supply` includes
supply that users have not enabled as collateral, and the reserve level data cannot
separate the two. This is why D1 is an upper bound. Whether the contract deployed on
mainnet is this version was not checked. **The label stays; Al decides any change to it.**

## 3. Still open (not decided, and not filled in)

- **The verdict when exposure cannot be converted to USDC**, for example when there is no
  mid price because `priceSource` is "none". No verdict is specified for it. The four in
  section 1.5 are not to be stretched to cover it.

### 3.1 Closed, 24 November 2026 (amendment)

**Al, 2026-11-24.** The item above is closed with option B, and one definition is added to
D1. The text of section 3 above is not edited; it describes the record as it stood on
23 November. Read this subsection together with it.

1. **A fifth verdict, `EXPOSURE UNPRICED`.** It sits after item 3 and before item 4 of the
   order in section 1.5, so the order is now: `NO EXPOSURE`, `UNKNOWN`,
   `EXCEEDS (C_max = 0)`, `EXPOSURE UNPRICED`, then `EXCEEDS` or `WITHIN`. The first match
   still wins.
   - It is reached only by a reserve that has supply, a positive `C_max`, and no price. A
     price of 0 is no price (DEC-027 D2).
   - `exposure_USDC` and `R_A` are absent (DEC-027 D3). The supplied amount in units of the
     asset is still shown.
   - It applies only to a row whose `coverage` is `MONITORED` (DEC-028). A row that is
     `QUOTE_ASSET` or `NOT_MONITORED` has no verdict at all, so it cannot be unpriced.
   - Case with no price and no `C_max`: item 2 of section 1.5 (`C_max` absent) comes first
     and wins, so the verdict is `UNKNOWN`. Item 4 here is never reached.
   - **Option A rejected: reuse `UNKNOWN` and add a reason field.** It stretches the meaning
     of `UNKNOWN`, which today says "Keel did not produce a capacity figure", and section 3
     above forbids stretching the verdicts. A reader who looks only at the verdict could not
     tell a missing `C_max` from a missing price, and those call for different responses.
   - The cost is accepted: one more value in the contract enum, and one more for the
     frontend to handle.
2. **D1 is completed by a conversion definition.** Blend's reserve `b_supply` is counted in
   bTokens. Underlying units are `floor(b_supply × b_rate / 10^12)` in the token's smallest
   unit, **rounded down**, and then written in whole tokens. This is a methodology
   definition and not a reading detail, because a cross-check against the pool contract's
   own getters can only agree if the rounding rule is written down. It moves `exposure_USDC`
   by at most one smallest unit of the token per reserve, before the price. A borrowed
   amount is not used by this rule.

### 3.2 Decided, 24 November 2026 (amendment): ledgers per pool, the display of the raw ratios, and the recording of seven earlier items

**Al, 2026-11-24.** Recorded from the owner's written statement of that date. Text above
is not edited. This subsection is read together with sections 1.4, 3.1 and 4.1, and it
introduces no new DEC number.

**Three decisions.**

1. **Pools are read at different ledgers, and each pool row carries its own `L_pool`.**
   Reserves of the twelve pools are read one pool after the other, and each RPC call
   takes its own `latestLedger`, so consistency holds per pool and not across pools
   (decision sheet `sow-2-d1-week1-05-decision-sheet.md` section G, item 5). The decision:
   - every per-pool row shows its own `L_pool`;
   - the asset row shows `L_pool` minimum and `L_pool` maximum over the pools that hold the
     asset;
   - `ledgerGap = max over pools p of | L_pool,p − L_keel |`, an integer count of ledgers;
   - the reader (`internal/blend`) is **not changed**.

   This closes `12` section 9 item 5 (the owner's item B5, which said it stays open until
   the reader was checked; the check is in the decision sheet, section G). It reads D3
   (section 1.4) as "both ledger numbers and the gap" with "the pool ledger" meaning one
   number per pool row. D3's rule that there is no threshold N, no refusal and no flag is
   unchanged. Not adopted, and both are options the decision sheet named: changing the reader
   so that all pools are read at one ledger, and showing one headline `L_pool` (the pool
   furthest from `L_keel`).
2. **`R_liq` and `R_man` use the display rule of `R_A`:** 6 decimal places, rounded up
   (ceiling), the rule of the owner's item A1 (option P1). A1 was stated in `12` section 3
   and in the decision sheet but in no record; it is restated here because this item
   extends it. The number of places is chosen, not calibrated. This replaces the sentence
   in `12` section 3 that left the rounding of the two raw ratios undecided.
3. **The ceiling of all three ratios is taken from the exact quotient, never from an
   intermediate that was already rounded.** A division at the default precision of the
   decimal library followed by a ceiling to 6 places can show `1.000000` beside `EXCEEDS`
   for a ratio such as 1 + 1e-20, because the quotient has already lost the excess before
   the ceiling sees it. The displayed `R_A` must never read 1.000000 or less beside
   `EXCEEDS`, and the same discipline applies to `R_liq` and `R_man`. The verdict is still
   decided by comparing `exposure_USDC` with `C_max` exactly (`12` section 3), and the
   displayed ratio is never an input to it.

**Seven earlier items, recorded here because no DEC stated them.** The text was in `12` and
in the decision sheet section G, which cites itself as the only record. They are the
owner's decisions of 24 November 2026:

| Item | Decision |
| --- | --- |
| B3a | The unpriced row (`EXPOSURE UNPRICED`) sits after item 3 and before item 4 of section 1.5. Already the order stated in section 3.1 item 1 |
| B3b | When the two terms of `C_max` are equal, the binding term named is liquidation, because it is the term that always exists. Both terms are still reported separately, so the tie is visible |
| B6 | `ledgerGap` is an absolute value, and both ledger numbers are always shown, so the direction is recoverable. Item 1 above extends it to the maximum over pools |
| B7 | `R_A` under `NO EXPOSURE` is absent. It exists only when item 4 of section 1.5 is reached, even when `C_max` is positive and the ratio would compute to 0 |
| C8 | The price that converts supply to USDC is Keel's own mid price at the Keel ledger, not the price of the oracle a Blend pool is configured with |
| C9 | `R_liq = exposure_USDC / D_sell(δ_liquidation)` and `R_man = exposure_USDC / MC_orderbookOnly(δ_critical)`, the formulas of memo 01 section 3. They are not comparable with `R_A`, because `h` and `m` separate them, and must not be shown on the same scale |
| C10 | The field list of `12` section 8 is what the response must be able to show. It is transcribed from section 6 of this record, which section 6 itself says is not a decision, and the owner confirms it as that statement |

None of the three decisions or seven items changes a formula, a threshold or a verdict
row. A2 and B4 are in section 3.1. The owner's item A1 is restated in item 2 above.

### 3.3 Decided, 24 November 2026 (amendment): when the raw ratios exist

**Al, 2026-11-24.** A review of `12` after section 3.2 found that no record says on which
verdict rows `R_liq` and `R_man` exist. Section 3.2 item B7 and `12` section 2 fix only
`R_A` ("exists only when item 4 of section 1.5 is reached"), and `12` section 8 said a
ratio is absent "when no verdict row that produces a ratio was reached", which a reader can
take for all three ratios. Text above is not edited. This subsection is read together with
sections 1.5, 1.7, 3.2 and 6, and it introduces no new DEC number.

**The decision.** `R_liq` and `R_man` do not depend on which verdict row was reached. Each
exists when, and only when:

1. `exposure_USDC` exists and is greater than 0 (it exists only with a price, DEC-027 D3);
2. its denominator, `D_sell(δ_liquidation)` for `R_liq` and `MC_orderbookOnly(δ_critical)`
   for `R_man`, exists and is greater than 0.

`R_man` is also absent when the manipulation term is unreachable, as section 1.5 and
section 6 already say. A ratio whose denominator is 0 is shown categorically, and "can be
moved for free" for a manipulation cost of 0 with `reachable` true, as section 1.5 says.

**What follows for each row of section 1.5, with section 3.1 item 1:**

| Row | `R_A` | `R_liq` and `R_man` |
| --- | --- | --- |
| 1 `NO EXPOSURE` | absent (item B7) | absent: `exposure_USDC` is 0, or absent when there is no price |
| 2 `UNKNOWN` | absent | exist only if their denominators exist. Row 2 says Keel did not produce a capacity figure, and whether `D_sell` exists on its own for such a row is a contract matter this record does not decide. Where it does not exist, the ratio is absent by item 2 |
| 3 `EXCEEDS (C_max = 0)` | absent, "no ratio" in section 1.5 item 3 | exist when item 1 and 2 hold. `R_liq` can exist while `C_max` is 0 |
| `EXPOSURE UNPRICED` | absent | absent: there is no `exposure_USDC` |
| 4 `EXCEEDS` or `WITHIN` | shown | exist when item 1 and 2 hold |

"No ratio" in section 1.5 item 3 is read as `R_A`. `R_A` is unchanged: it exists only at
item 4. The absence rule of `12` section 8 is stated by the two conditions above and not by
the verdict row.

**Alternative rejected: the raw ratios exist only at item 4.** It is the simpler rule, and
it hides `R_liq` in the one case where it is most informative: a reserve with supply and a
`C_max` of 0, where `R_liq` says how large the exposure is against the sell depth that
`C_max` was built from. It would also make the shown figures depend on a verdict, and
section 1.1 says the raw ratios are information and not part of the verdict.

**Not changed:** the formulas (item C9), the display rule (item 2 of section 3.2), the
verdict order and the verdict itself. No threshold is introduced.

### 3.4 Decided, 28 November 2026 (amendment): the unreachable manipulation term, and caveat 2 without `C_max`

**Al, 2026-11-28.** Two points the DEC-029 review of the draft fixture found that no record
decides (the clean-room evaluator's ambiguity A3, and the draft's verification item 10).
Text above is not edited. This subsection is read together with sections 1.1, 1.7 and 3.3,
and it introduces no new DEC number.

1. **The manipulation term is reported as absent when it is unreachable.** `08-collateral.md`
   section 1 says the term "was not applied", and section 1.1 here names liquidation as the
   binding term in that case. "Both terms are reported separately" (`12` section 4) therefore
   applies when both terms exist. When the manipulation target is unreachable, the reported
   manipulation term is absent, not the product `MC_orderbookOnly(δ_critical) × m`. Caveat 2
   (section 1.7) says why.
   - Rejected: show the product beside an unreachable flag. `08` section 1 says multiplying an
     unreachable `MC` by `m` "produces a meaningless number", and a figure shown beside the
     headline is read as a figure.
2. **Caveat 2 is not shown when `C_max` is absent**, with the reason recorded here. Caveat 2
   states that the verdict comes from the liquidation term only. Where no `C_max` was produced
   there is no liquidation term and no reachability figure, so the statement has nothing to be
   true of. Caveats 1 and 3 are shown as on every `MONITORED` row. This covers a row-2
   `UNKNOWN` row and a `NO EXPOSURE` row whose `C_max` is absent.
   - Rejected: show caveat 2. It would assert that a verdict came from a term that does not
     exist.
   - Not decided here: whether the response carries a separate reason field for the absence.
     That is a contract matter under DEC-003; the reason is this subsection.

Neither point changes a formula, a threshold or a verdict row.

## 4. What it needs before it can be built

1. **Al writes the definition in `docs/methodology/`** (RED), including the sentence in
   D5 for `08-collateral.md`.
2. **Where the comparison is computed.** If in `internal/domain` (YELLOW) the ordering rule
   of `CLAUDE.md` applies: expected values exist in `testdata/fixtures`, computed by hand
   by Al, **before** the function is written. Claude does not produce those numbers.
3. **A contract change** under DEC-003: a new read only endpoint and its OpenAPI examples,
   with mocks and types regenerated. Not started. Week 2 work starts only after Al has
   written the definition and the fixtures exist.
4. **The stored readings must exist.** Migration 0012 is applied only to a throwaway
   database; it is not applied to the owner's.

### 4.1 Written, 24 November 2026

Item 1 above has been drafted, by Claude under DEC-026, and is **not yet ratified**:
`docs/methodology/12-exposure-comparison.md` defines the comparison and
`docs/methodology/08-collateral.md` section 2 carries the D5 sentence. The document set
moved to `1.3.0-draft` (DEC-014 section 10.1). Two points are not decided by this record
and are left as `[OWNER TO CHOOSE]` in `12`: the precision and rounding of `R_A` (`12`
section 3), and the one open item of section 3 above, with two options and a
recommendation (`12` section 5). If the owner takes the recommended option B there, this
record needs an amendment, because it adds a fifth verdict to section 1.5. Items 2 to 4
are untouched. Hand-computed drafts for item 2 are in `testdata/fixtures-draft/` and are
unverified; they are not the expected values item 2 requires.

**Amended the same day, after a review of `12`.** Besides the two `[OWNER TO CHOOSE]`
points above, `12` carries six sentences marked `[OWNER TO CONFIRM]` (its section 9, items 8
to 13). No accepted decision states them, though each follows from this record or from a
signed statement: the price used to convert supply to USDC, the formulas of `R_liq` and
`R_man` (from memo 01), the field list of its section 8 (taken from section 6 of this
record, which says it is not a decision), a price of 0 being an unpriced case, the reserves
of assets Keel does not monitor (statement 02, which is not a DEC), and row 1 of its verdict
table being stated on total supplied. On that last one: section 1.5 item 1 of this record
reads "exposure = 0" and `12` reads "total supplied = 0". The two are the same whenever a
price exists, and this record's text is unchanged. Each of the six is the owner's to confirm
or delete. None changes a decision in sections 1 to 3.

## 5. What stays refused

No ratio is stored in the `blend_*` tables (they hold raw reads only, per migration 0012).
No verdict is computed in `internal/blend` or `internal/store`. No figure in the memos is a
fixture, and none of memo 02's estimates may be copied into one. No threshold constant is
added for `R_liq`, `R_man`, N or a floor.

## 6. For later reference only (from the owner's brief; not implemented, not a decision)

The Week 2 contract will need, per asset and per pool row: `exposure` (labelled upper
bound), `R_A`, `R_liq`, `R_man`, the binding term, the verdict (`EXCEEDS` / `WITHIN` /
`NO EXPOSURE` / `UNKNOWN`), both ledger numbers and their gap, plus `LedgerSeq` and
`MethodologyVersion` as on every output. All values are decimal strings. A ratio is absent
(not 0) when its denominator is 0, or when the manipulation term is unreachable. The
frontend must never derive one ratio from another or recompute the verdict.

One thing to settle when that contract is written, and not settled here: the four verdicts
in 1.5 include `EXCEEDS (C_max = 0)`, which this list does not name, and a per-pool row is
never a verdict.

## 7. Amendment history

This record is append-only from its first commit.

| Date | Amendment |
| --- | --- |
| 23 November 2026 | Record drafted as PROPOSED. No choice was accepted. Section 3 listed what was open; section 6 listed what Claude had filled in |
| 23 November 2026 | The owner's decisions recorded from the owner's written statement; status changed to ACCEPTED with one item open. Sections 1 to 6 rewritten to match. Removed from the draft because the owner decided otherwise: a threshold N (decided: none), a floor on `C_max` (decided: none, and the floor wording rejected), Claude's four row verdict table (replaced by the owner's four verdicts), and the three items Claude had filled in (A is chosen; the aggregate reading is confirmed by the owner; the verdict wording is the owner's). Hubble before adopting decided: no. Report correction decided: yes, done. Section 2 states the February result from memo 02 as corrected the same day, and the `b_supply` fact from the contract source. The one open item is the verdict when exposure cannot be converted to USDC |
| 24 November 2026 | Section 4.1 added. Item 1 of section 4 drafted as `12-exposure-comparison.md` and `08` section 2, not yet ratified. Two options for the open item of section 3 are in `12` section 5. No decision in sections 1 to 3 was changed |
| 24 November 2026 | A paragraph appended to section 4.1 after a review of `12`: six drafted sentences marked `[OWNER TO CONFIRM]`, one of which restates the wording of section 1.5 item 1 (row 1 stated on total supplied). No earlier sentence was edited and no decision in sections 1 to 3 was changed |
| 24 November 2026 | DEC-027 amends section 1.5 item 1: row 1 is evaluated on total supplied across the asset's pools and not on exposure, a price of 0 is treated as no price, and exposure exists only when a price exists. Read item 1 together with DEC-027. No sentence of this record was edited |
| 24 November 2026 | Section 3.1 added. The open item of section 3 is closed with option B: a fifth verdict, `EXPOSURE UNPRICED`, between items 3 and 4 of section 1.5, only for `coverage` = `MONITORED` (DEC-028). Option A (reuse `UNKNOWN` with a reason) rejected. D1 completed by the bToken to underlying definition, `floor(b_supply × b_rate / 10^12)`. The status line, sections 1 to 3 and section 4.1 are not edited: "four verdicts" in sections 1.5 and 6 and "one item open" in the status line describe the record as of 23 and 24 November and are read together with section 3.1 |
| 24 November 2026 | Section 3.2 added, no new DEC number. Per-pool `L_pool`, asset level `L_pool` minimum and maximum, and `ledgerGap` as the maximum over pools, with the reader unchanged (closes `12` section 9 item 5). `R_liq` and `R_man` shown to 6 places rounded up. The ceiling of all three ratios taken from the exact quotient. Items B3a, B3b, B6, B7, C8, C9 and C10 recorded, which no DEC had stated. No earlier sentence was edited |
| 24 November 2026 | Section 3.3 added, no new DEC number. `R_liq` and `R_man` exist when `exposure_USDC` exists and is above 0 and their denominator exists and is above 0, whichever verdict row was reached (so `R_liq` can exist under `EXCEEDS (C_max = 0)` and cannot under `NO EXPOSURE` or `EXPOSURE UNPRICED`). `R_A` is unchanged (item B7). Alternative rejected: the raw ratios only at item 4. No earlier sentence was edited |
| 28 November 2026 | Section 3.4 added, no new DEC number. The manipulation term is reported as absent when unreachable; caveat 2 is not shown when `C_max` is absent, with the reason recorded. Found by the DEC-029 review of the draft fixture. No earlier sentence was edited |
| 28 November 2026 | The point section 3.4 item 2 left to the contract is settled in DEC-003 section 13: the response carries the reason in `caveatsNotShown` (contract 1.11.0). No sentence of this record was edited |
