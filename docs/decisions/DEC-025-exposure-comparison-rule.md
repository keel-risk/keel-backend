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
