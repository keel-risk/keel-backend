# SOW 2, Deliverable 1, Week 1, Part 3: status on 24 November 2026, after the methodology draft

**Status:** DRAFT. Claude wrote it; Al reviews.
**Date:** 24 November 2026
**Updates:** `sow-2-d1-week1-02-status-and-blockers.md` (part 2), which this part supersedes
where they differ. Part 1 is signed and is not edited. **The SOW itself is not edited.**
**Corrected 24 November 2026, after an independent audit** (`sow-2-d1-week1-04-audit-and-overall-breakdown.md`, part 4). The class count, the statement 01 status and the evidence path below were wrong or stale and are fixed. **The percentages in section 3 are superseded by part 4.**
**How the figures were reached:** from reading the files named below. `scripts/audit-verification.sh`
and `scripts/verify-sow.sh` were **not run**, so no percentage here is an audit result, and
the code written by other sessions was not re-read beyond what their records say.

## 1. What changed since part 2

- **DEC-026** (accepted by Al on 24 November, option A): Claude may draft in
  `docs/methodology/` (YELLOW), and unverified hand computations go to
  `testdata/fixtures-draft/` (YELLOW).
- **The exposure rule is written down**, as a draft: `docs/methodology/12-exposure-comparison.md`,
  plus the D5 sentence in `08-collateral.md` section 2. The document set moved to
  `1.3.0-draft` under DEC-014 section 10.1; the engine version stays `1.0.8-draft`.
- **A fixture draft exists**: `testdata/fixtures-draft/exposure-comparison-draft.md`, synthetic
  inputs, every step shown, **unverified**.
- **The oracle classification draft exists**: `docs/evidences/2026-11-24-blend-oracle-classification/`
  (first written to `docs/evidence/`, moved on 24 November), a 53 reserve table with an evidence package per
  final oracle, revised after Al's answers on D1 to D3 and still awaiting Al's explicit
  approval.

## 2. Week 1 items, one by one

| SOW Week 1 item | State | Evidence |
|---|---|---|
| Pool reader on Soroban RPC | **Done** | `internal/blend`, 12 pools |
| Ledger stamped raw reads, stored | **Done in code**, verified on a throwaway database; not applied to Al's | migration 0012 |
| Pool count recorded | **Done**; statement 01 is signed (Al, 23 November 2026) | statement 01 |
| Cross-check of at least 10 reserves | **Done**: 28 of 28 against the Stellar CLI, 24 of 24 against the web app | `2026-11-24-blend-reserve-crosscheck/`, `2026-11-24-blend-webapp-crosscheck/` |
| Classify the oracle source per reserve | **Drafted, not approved.** 16 `sdex`, 20 `external_feed`, 10 `nav` (proposed), 7 `fixed_peg`. The taxonomy and the reviewer's check are open | `docs/evidences/2026-11-24-blend-oracle-classification/` |
| Document the comparison rule in `docs/methodology` | **Drafted, reviewed once, not ratified.** Two points are `[OWNER TO CHOOSE]` and six sentences are `[OWNER TO CONFIRM]` | `12-exposure-comparison.md`, DEC-025 section 4.1 |
| First interviews scheduled | Not started (supporting, not funded) | |

Of the three Week 1 outputs in the SOW: "working ingestion for all active Blend pools with
ledger stamped raw reads" is delivered; "documented comparison rule" is drafted and waits on
Al; "first interviews scheduled" is open.

## 3. Progress, on the same basis as parts 1 and 2

The eight Deliverable 1 items, each weighted equally, done = 1 and half done = 0.5. Equal
weights ignore effort, and the two items not started are the heaviest, so this overstates
progress. The 0.75 values are judgement: a draft that exists with its evidence, not yet
approved.

| Item | 23 Nov | 24 Nov (part 2) | 24 Nov (this part) |
|---|---|---|---|
| Pool count recorded | done | done | done |
| Ledger stamped raw reads | done | done | done |
| Oracle contract and source class | half | half | **0.75** (draft table, unapproved) |
| Ingestion and storage in Go | done | done | done |
| API endpoints and OpenAPI | none | none | none |
| Dashboard view | none | none | none |
| Comparison rule documented | none | half | **0.75** (drafted, unratified) |
| Cross-check of 10 reserves | none | done | done |
| **Deliverable 1** | about 44% | about 62% | **about 69%** (5.5 of 8) |

Across the three deliverables (D2 at 0, D3 at about 10): about **26%**, against 24% in part 2.
Weighted by effort (my judgement, heavier on the endpoints and the dashboard) Deliverable 1
is about **47%**.

**Week 1 outputs alone:** delivered 1, drafted 0.75, open 0, so about 58%. Leaving out the
interviews, which are supporting and not funded, about 88%.

## 4. What blocks, and who unblocks it

| # | Blocker | Blocks | Whose |
|---|---|---|---|
| 1 | Ratify `12-exposure-comparison.md` and choose the two open points: precision and rounding of `R_A` (`12` section 3, Claude recommends P1), and the verdict when exposure cannot be converted to USDC (`12` section 5, Claude recommends option B). Option B needs an amendment to DEC-025, which adds a fifth verdict | the Week 2 endpoint | Al |
| 2 | Recompute every number in the fixture draft by hand from the rule, then move the file to `testdata/fixtures/` himself. The draft is not independent of Claude's reading of the rule | any comparison function being written | Al (RED) |
| 3 | Settle `12` section 9, items 3 to 13, which DEC-025 does not state. Items 3 and 5 to 7: where the unpriced row sits, the tie rule, pool readings at different ledgers, the sign of the gap, the ratio under `NO EXPOSURE`. Item 4: the bTokens to underlying conversion is implemented (`floor(b_supply × b_rate / 10^12)`) but is in no methodology file and no DEC. Items 8 to 13 are `[OWNER TO CONFIRM]`: the price used, the `R_liq` and `R_man` formulas, the field list, a price of 0, assets Keel does not monitor (15 of the 28 reserves holding supply), and row 1 stated on supplied amount | the verdict logic being complete | Al |
| 4 | Approve the classification table and decide the taxonomy: a deterministic bond model and a twelve hour feed fit none of SDEX, external feed, NAV, and whether the class attaches to the oracle or to the (oracle, asked-as asset) pair. Then the oracle reviewer's check | the per reserve class | Al, then the reviewer |
| 5 | Apply the `CLAUDE.md` rows: `docs/methodology/` (YELLOW) and `testdata/fixtures-draft/` (DEC-026 section 3), and the one for `internal/blend`. The classification evidence was written to `docs/evidence/` (singular), a path the zone map did not name; it was moved to `docs/evidences/`, which the map does name. The context directory row still says methodology is "red". As of this writing none of these rows exists, and P2-9 will report the paths once they are tracked | a clean P2-9 audit | Al, because it is a loosening of Claude's own brief |
| 6 | DEC-026's status line still reads PROPOSED, while its amendment history says accepted. Claude does not edit it; the record is append-only and the status is Al's | an unambiguous record | Al |
| 7 | `make up && make migrate`, then `keel blend` once | the first real ingestion on Al's database | Al |
| 8 | Statement 01 signature: **done**, signed 23 November 2026 | nothing now | Al |
| 9 | Whether pre-sprint work moves the sprint start date | how the 30 day window is reported | Al |
| 10 | Pushing the branch and opening a pull request | review and merge | Al (nothing is pushed) |

Not blocking, and not Claude's: customer interviews, scheduling `keel blend` on the host,
and the deploy.

## 5. What Claude did that Al should check

- `12` takes three drafting choices that no accepted decision states: the unpriced verdict
  row sits after row 3, a tie between the two terms names liquidation, and the ledger gap is
  an absolute value. Each is listed in `12` section 9 so it can be reversed.
- The fixture brief mentioned "two ledgers past the caveat limit". DEC-025 D3 sets no
  threshold, so no limit was invented; case 7 shows that a gap of 3 and a gap of 3000
  produce the same verdict.
- Eleven methodology headers and the README moved to `1.3.0-draft` with a version-history
  row each, and one row in `01` and `11` follows those files' three column table. No
  definition in those files changed.

## 6. What Claude can do without a decision

- Update this record when any item above moves.
- Re-run `keel blend -coverage` and the cross-check on submission day.
- Add a probe that nothing in `internal/` reads `testdata/fixtures-draft/`, once Al has
  applied the zone rows. It is a tightening, so it is Claude's.

It still cannot write the Week 2 endpoint until blockers 1 and 2 are cleared, by the
owner's own instruction.
