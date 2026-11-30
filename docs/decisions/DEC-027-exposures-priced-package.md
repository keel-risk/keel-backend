# DEC-027: Exposure comparison, the priced-exposure package

**Status:** ACCEPTED by the owner (Al) in discussion on 24 November 2026. The decision is
in force; the wording below was drafted by Claude and the owner has not yet re-read it.
**Date:** 24 November 2026
**Number:** DEC-027 is assumed to be the next free number after DEC-026. Renumber if taken.
**Relates to:** DEC-026
**Amends:** DEC-025 section 1.5, item 1 (row 1 of the verdict order), which stated the row on
"exposure = 0". The amendment is also entered in DEC-025 section 7; DEC-025's text is not edited.
**Affects:** MethodologyVersion 1.3.0-draft, `docs/methodology/12-exposure-comparison.md`
sections 1, 2 and 5, section 9 items 11 and 13; the draft fixture
`exposure-comparison-draft.md`, cases 8c and 8d.

**Scope of this record.** This DEC records a decision. It does not change `12`
(`docs/methodology`, YELLOW under DEC-026) or any fixture (`testdata/fixtures`, RED). Claude
may draft the rule text in `12` under DEC-026, and the owner ratifies it. The owner alone
recomputes the affected fixture cases and moves them to `testdata/fixtures/`.

---

## Context

The verdict table in `12` section 2 decides an asset's comparison verdict row by row, and
row 1 (`NO EXPOSURE`) was first stated on `exposure_USDC`, following DEC-025 section 1.5. A review of the draft fixture
found that a reserve with supply and a mid price of 0 then gives `exposure_USDC` = 0,
matches row 1, and reports `NO EXPOSURE` for an asset that is supplied and unpriced.

Two candidate fixes were open as `[OWNER TO CONFIRM]`: stating row 1 on total supplied
(section 9 item 13) and treating a price of 0 as no price (section 9 item 11). Evaluating
them together showed that each one alone leaves a wrong verdict, so they are decided as one
package, together with the rule for when a USDC value exists.

## Decision

The three rules below are adopted together. None of them is adopted without the other two.

- **D1.** Row 1 of `12` section 2 is evaluated on total supplied across the asset's pools,
  not on `exposure_USDC`.
- **D2.** A mid price of 0 is treated as no price, the same as `priceSource` = none. Such a
  reserve reaches the unpriced row of `12` section 5 under the same conditions as one with
  no price.
- **D3.** `exposure_USDC`, and each per-pool exposure, exists only when a price exists. With
  no price it is absent, including when total supplied is 0. A ratio built on an absent
  `exposure_USDC` (`R_A`, `R_liq`, `R_man`) is absent too.

## Why the three are one decision

D1 and D2 evaluated separately, with D3 in force, on the two cases that separate them:

| Combination | Case 8d (supplied 100, price 0) | Case 8c (supplied 0, no price) | Result |
|---|---|---|---|
| D1 and D2 | unpriced row | `NO EXPOSURE` | Correct in both |
| D1 only (price 0 is a valid price) | `WITHIN` | `NO EXPOSURE` | False safe verdict |
| D2 only (row 1 on `exposure_USDC`) | unpriced row | unpriced row | False alarm on an empty asset |
| Neither | `NO EXPOSURE` | depends on D3 | The original defect |

The failures differ in cost. Without D2, a supplied asset with no real price is reported as
safe, the worst outcome for a risk engine. Without D1, an asset with no supply is flagged.
Only the full package is correct on both sides.

## Alternatives rejected

- **D1 alone.** Rejected: case 8d becomes `WITHIN`.
- **D2 alone.** Rejected: case 8c reaches the unpriced row although nothing is supplied.
- **For D3, `exposure_USDC` = 0 whenever total supplied is 0, whether or not there is a
  price.** Rejected: it adds a special case ("no price is needed when supply is 0") to the
  definition of a USDC value. Under D1 the verdict of case 8c is `NO EXPOSURE` either way,
  so the special case buys nothing.

## Consequences

**For `12` (drafted by Claude under DEC-026, ratified by the owner):**
1. Section 1: the definition of `exposure_USDC` states D3.
2. Section 2, row 1: restated on total supplied (D1).
3. Section 5, unpriced row: the sentence on a price of 0 loses its `[OWNER TO CONFIRM]`
   marker (D2).
4. Section 9, items 11 and 13: closed by this DEC.
5. `MethodologyVersion` bumped according to the project's versioning rule for a change to
   the verdict rules.

**For the draft fixture (recomputed by the owner, from `12` and not from the draft):**
- Case 8d: expected values under D1 to D3.
- Case 8c: `exposure_USDC` and `R_A`, which the draft leaves unspecified, become absent
  under D3. The verdict stays `NO EXPOSURE`.
- The ordering rule of `CLAUDE.md` is unchanged: no function is written against these cases
  until the owner has verified them and moved them to `testdata/fixtures/`.

**For the API contract (follow-up, not done here):**
- Under D3, `exposure_USDC` and the per-pool exposures can be absent while the verdict is
  present. `docs/api/keel-openapi.yaml` must allow those fields to be absent. If it does
  not, that is a contract change under DEC-003 (version bump, regenerated mocks, regenerated
  frontend types).
- The frontend renders an absent exposure as "unknown / not applicable", not as 0.

## Still open (not decided by this record)

- `12` section 3: display rounding, P1 or P2.
- `12` section 5: unpriced verdict, option A or option B.
- `R_A` under row 1 when `C_max` > 0 (case 4). D3 settles only the cases where
  `exposure_USDC` is absent.
- The tie rule for the binding term.
- Any threshold on `ledgerGap` (DEC-025 D3 stands).

## Reversal

None. This is the first decision on section 9 items 11 and 13.

## Amendment history

This record is append-only from its first commit (`e6433e3`). An amendment adds a row here
and, where needed, text below the section it concerns. No earlier sentence is edited or
deleted.

| Date | Amendment |
| --- | --- |
| 24 November 2026 | The number is confirmed: DEC-027 was free in the working tree when this record was committed, and `12` cites it, so the header's "Renumber if taken" no longer applies. It is kept as written. The scope paragraph's "YELLOW under DEC-026" holds once DEC-026 is in force, which is when its section 3 is applied to `CLAUDE.md`. |
