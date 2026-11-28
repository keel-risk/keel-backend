# DEC-028: Every Blend reserve appears in the exposure response, and a coverage status says whether it was compared

**Status:** **ACCEPTED** by Al, 2026-11-24. Drafted by Claude the same day; the decision and
its five points are Al's.
**Date drafted:** 2026-11-24
**Kind:** Methodology scope, recorded, plus the shape it requires of the contract. It
decides which reserves the exposure comparison covers and what the response says about the
ones it does not. It changes no formula, no threshold and no verdict row.
**Drafted by:** Claude
**Decided by:** Al, 2026-11-24
**Zone:** `docs/decisions/` (YELLOW). Claude drafts and amends a record here and must not
create or reverse a decision. The scope sentence lives in
`docs/methodology/12-exposure-comparison.md` section 1 (YELLOW under DEC-026, option A):
Claude may draft it because this record states its content (DEC-026 section 2.3), and Al
ratifies it by commit. The field shape lives in `docs/api/keel-openapi.yaml` (YELLOW) and is added with the exposure
endpoint under DEC-003.
**Number:** DEC-028, the next number after DEC-027, checked free in the working tree on
2026-11-24.
**Relates to:** DEC-025 (the exposure comparison rule; its section 3 says the four verdicts
"are not to be stretched"), DEC-027 (D3: a USDC value exists only with a price), statement
02 in `docs/funding/` (signed 2026-11-23), DEC-003 (contract changes).
**Supersedes / reverses:** nothing. It closes `12` section 9 item 12.

---

## 1. The decision

**Al, 2026-11-24. The five points below are taken.**

1. **Every reserve of every Blend v2 pool Keel reads appears in the exposure response**,
   whether or not Keel monitors its asset. No reserve is filtered out because no
   comparison was made for it.
2. **Every asset row carries a required `coverage` value, exactly one of three:**
   - `MONITORED`: Keel monitors the asset, so the comparison of `12` is made.
   - `QUOTE_ASSET`: the asset is the global quote asset. Every absolute figure in Keel is
     denominated in it (`02-pair-selection.md`, Q7), so comparing its exposure with a
     capacity measured in itself has no meaning.
   - `NOT_MONITORED`: Keel does not monitor the asset, so no `C_max` and no `P_mid` exist
     for it.
3. **A verdict exists if and only if `coverage` is `MONITORED`.** The same holds for
   `C_max`, `R_A`, `R_liq`, `R_man`, the binding term, the three caveats of `12` section
   6, `L_keel` and `ledgerGap`. The rule of `12` section 2 that a verdict is never blank
   applies to every `MONITORED` row, and to no other.
4. **A row whose `coverage` is not `MONITORED` still shows what was read:** the supplied
   amount in units of the asset, in total and per pool, labelled "upper bound" as in `12`
   section 1, with `L_pool`, `LedgerSeq` and `MethodologyVersion`. `exposure_USDC` is
   absent, as DEC-027 D3 requires when there is no price.
5. **`QUOTE_ASSET` is decided by the asset's (code, issuer) pair, never by its ticker.** A
   reserve holding an asset with the quote asset's code and a different issuer is
   `NOT_MONITORED`, not `QUOTE_ASSET`. This follows `CLAUDE.md`, which identifies an asset
   by the pair and never matches it on the ticker, and is stated here so that a reader does
   not take it for a separate choice.

## 2. Why a coverage field and not more verdicts

A verdict answers one question: how a reserve's exposure compares with `C_max`. For a
reserve whose asset Keel does not monitor, that question was never asked. Putting "the
question was not asked" into the same value as the answers would mix two kinds of
statement in one field.

The size of the case makes this a scope decision rather than an edge case. `12` section 9
item 12 counts 15 of the 28 census reserves that hold supply as reserves of assets Keel does
not monitor, the quote asset among them. Without a decision, those 15 rows would either
break the never-blank rule of `12` section 2 or fall through to row 2 (`C_max` absent,
`UNKNOWN`).

**Row 2 is the wrong home for them.** `UNKNOWN` under row 2 says that Keel tried to produce
a capacity figure for an asset it monitors and did not get one, which is a failure signal.
If 15 reserves that were never measured were reported the same way, `UNKNOWN` would
describe the majority of rows and would stop meaning a failure. DEC-025 section 3 says the
four verdicts are not to be stretched, and this would stretch row 2.

**Two statuses and not one,** because the reader's response differs. `QUOTE_ASSET` is
permanent: it is not a risk Keel measures, and never will be under the current methodology.
`NOT_MONITORED` is a gap in coverage that a later change to the monitored set can close.

**The rule in point 3 can be enforced by the contract.** With `coverage` as the
discriminator of the asset row, a `MONITORED` row without a verdict and a `NOT_MONITORED`
row with one are not representable. That is stronger than a sentence in a document.

Statement 02 promised that such a reserve is shown "with an explicit status and the reason,
never blank and never zero". The value of `coverage` is that status and that reason, and
points 3 and 4 keep it from ever being read as 0.

## 3. Alternatives rejected

- **`NOT MONITORED` and `QUOTE ASSET` as a sixth and seventh verdict.** Simpler to describe,
  and it puts both statuses in one field. Rejected because it mixes results of a comparison
  with the fact that none was made: a consumer that counts or filters by verdict would treat
  15 unmeasured reserves as findings.
- **Leave unmonitored reserves out of the response.** Rejected by Al. It contradicts
  statement 02, and it hides the reserves where a lender is exposed to an asset Keel does
  not watch, which is information a curator needs.
- **Let unmonitored reserves fall through to row 2 (`UNKNOWN`).** Rejected for the reason in
  section 2: it turns a failure signal into the majority state.
- **Price the quote asset at 1 by definition and show `exposure_USDC` for it.** Rejected: it
  is a new rule, it is in no DEC and no methodology file, and DEC-027 D3 ties a USDC value to
  a price Keel produced. The supplied amount is already a USDC figure for this asset, and it
  is shown.

## 4. Consequences

**For `docs/methodology/12-exposure-comparison.md` (drafted under DEC-026 section 2.3,
ratified by Al):**

1. Section 1: the paragraph on reserves of assets Keel does not monitor loses its
   `[OWNER TO CONFIRM]` marker and states the scope of points 1 to 3, citing this record
   rather than statement 02.
2. Section 2: the never-blank sentence is scoped to `MONITORED` rows.
3. Section 8: the response list gains `coverage`, and states which quantities exist only
   for `MONITORED` rows.
4. Section 9 item 12: closed, pointing here.

**For the exposure fixture draft:** no existing case changes, because every case there is a
monitored asset. One case per non-monitored status is worth adding, so that the
no-verdict rows are checked as carefully as the verdict rows. They are drafted in
`testdata/fixtures-draft/` under DEC-026 section 2.2, and Al verifies every number and moves
them to `testdata/fixtures/` himself.

**For the API contract, when the exposure endpoint is added under DEC-003:**

- The asset row is a `oneOf` discriminated by `coverage`.
- On a `MONITORED` row the verdict is required. On the other two it is not present.
- `exposure_USDC` is nullable on every row, per DEC-027.
- The supplied amount, `L_pool`, `LedgerSeq` and `MethodologyVersion` are required on every
  row.

**For the frontend:**

- A `NOT_MONITORED` or `QUOTE_ASSET` row is not an error, not an empty state, and not a
  zero. It is rendered as its status with the supplied amount.
- A consumer that filters or counts by verdict sees only `MONITORED` rows.
- The two statuses are shown differently from each other, because one is permanent and the
  other is a coverage gap.

## 5. Not decided by this record

1. **Assets that move between statuses over time.** When an asset joins the monitored set,
   its rows before that change stay `NOT_MONITORED`. Whether history shows the change, and
   how, belongs to the history endpoint and is not decided here.
2. **The order of rows in the response.** It must be deterministic (non-negotiable rule 2,
   NFR-9). The key is a contract detail.
3. **Everything still open in `12`:** sections 3 and 5 (`[OWNER TO CHOOSE]`) and section 9
   items 3 to 10. A `MONITORED` reserve without a price stays in the verdict table under `12`
   section 5. It is not `NOT_MONITORED`.

## 6. Amendment history

This record is append-only from its first commit. An amendment adds a row here and text
below the section it concerns, and no earlier sentence is edited or deleted.

| Date | Amendment |
| --- | --- |
| 2026-11-24 | Accepted |