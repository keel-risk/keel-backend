# SOW 2, Deliverable 1, Week 1, Part 5: decision sheet for Al

**Status:** DRAFT. Claude wrote it; **every choice below is Al's**. Claude's recommendations are
labelled as such and decide nothing.
**Date:** 24 November 2026
**Purpose:** what is left in Deliverable 1 Week 1 that only Al can do, with the choices, what each one
changes, and where the answer goes. Answer by number; "take the recommendation" is a valid answer for any
item.
**Sources:** `docs/methodology/12-exposure-comparison.md` (sections 3, 5, 9), DEC-025, DEC-026, DEC-027,
`docs/evidences/2026-11-24-blend-oracle-classification/README.md` (section 5), and the re-check in
`docs/evidences/2026-11-24-blend-oracle-classification-recheck/`.

## A. The exposure comparison rule (`12`): two open choices

**A1. How `R_A` is rounded when shown (`12` section 3).** The verdict never depends on it: it is decided
by comparing `exposure_USDC` with `C_max` exactly. This is only about the number the reader sees.

| | P1 (Claude recommends) | P2 |
|---|---|---|
| Rounding | 6 places, **up** (ceiling) | 6 places, half up |
| Exposure just over `C_max` (ratio 1.0000000001) | shows `1.000001`, `EXCEEDS` | shows `1.000000`, `EXCEEDS` |
| Exposure just under (0.9999999999) | shows `1.000000`, `WITHIN` | shows `1.000000`, `WITHIN` |
| Effect | the number never reads 1 or less beside `EXCEEDS` | `1.000000` can appear beside `EXCEEDS` |

Why P1: `11-limitations.md` principle 1 (in every ambiguous case choose the reading with the higher risk).
The number of places (6) is chosen, not calibrated. If you choose, the answer is one line in `12` section 3.

**A2. The verdict when exposure cannot be converted to USDC (`12` section 5).** A reserve with supply,
a positive `C_max`, and no price (or a price of 0, DEC-027 D2).

| | A: reuse `UNKNOWN` plus a reason | B (Claude recommends): a fifth verdict `EXPOSURE UNPRICED` |
|---|---|---|
| Verdicts | four, as DEC-025 | five |
| How a reader tells "no `C_max`" from "no price" | a reason field | the verdict itself |
| Needs | a reason field in the contract | an amendment to DEC-025 (fifth verdict) and one more enum value |

Why B: DEC-025 says the four verdicts are not to be stretched, and A stretches `UNKNOWN`. The cost of B is
real: one more value for the frontend. **If you choose B, Claude can draft the DEC-025 amendment** (a record
for you to accept; Claude does not create the decision).

## B. Drafting choices in `12` that no decision states (section 9 items 3 to 7)

Each was drafted by Claude and can be reversed. If you say nothing, they stay as drafted and stay marked.

| # | What the draft says | The alternative | Claude's view |
|---|---|---|---|
| 3a | The unpriced verdict row sits after row 3, so `C_max` = 0 still reads `EXCEEDS (C_max = 0)` for an unpriced reserve | put it before row 3: such a reserve reads unpriced instead | keep: row 3 needs no price, and 0 capacity is the stronger fact |
| 3b | A tie between the liquidation and manipulation terms names **liquidation** | name manipulation | keep: the figure is identical either way, and liquidation always exists |
| 4 | The bTokens-to-underlying conversion (`floor(b_supply * b_rate / 10^12)`) is implemented but in no methodology file | write it into `08` or `12` as a definition | decide whether it is a definition or a reading detail. It moves exposure by at most one smallest unit per reserve |
| 5 | The text assumes one pool ledger per comparison. In fact the 12 pools were read at ledgers 65645424 to 65645432, not at one | show a range, or the pool furthest from the Keel ledger as the headline, and each pool's own ledger in the breakdown | the second: it is the conservative reading and costs nothing |
| 6 | The gap is an absolute value, with both ledger numbers shown so the direction is recoverable | a signed gap | keep |
| 7 | Under `NO EXPOSURE` the ratio is absent | show 0 when `C_max` is positive | keep: a ratio on nothing is noise |

## C. Sentences marked `[OWNER TO CONFIRM]` (four remain)

Confirm, edit, or delete each. Items 11 and 13 were closed by DEC-027.

| Item | Sentence | Source it rests on |
|---|---|---|
| 8 | The price used to turn supply into USDC is Keel's own mid price at the Keel ledger | DEC-025 says "converted to USDC" and does not name the price |
| 9 | `R_liq = exposure_USDC / D_sell(delta_liquidation)` and `R_man = exposure_USDC / MC_orderbookOnly(delta_critical)`, shown as information with no threshold | memo 01, not a DEC |
| 10 | The list of fields the response must be able to show (section 8) | DEC-025 section 6, which says it is "not a decision" |
| 12 | Reserves of assets Keel does not monitor get no comparison and are shown with a status and a reason, never blank and never zero. 15 of the 28 reserves with supply are in this group, USDC among them | statement 02 (signed 23 November), which is not a DEC. Whether a DEC should record it is yours |

**Ratifying `12`** is then one act: clear the markers, remove "DRAFT", and decide A1, A2 and the version
rule (DEC-014 section 10). Until then Week 1's "comparison rule documented" stays at three quarters.

## D. Oracle classification (`docs/evidences/2026-11-24-blend-oracle-classification/`)

**What is now verified, so you do not have to:** the table's 53 rows are exactly the 53 live reserves. The
resolver agrees with the table on all 31 rows it can follow. Of the other 22, **19 were re-observed on chain
today** (the pool's own oracle returns the same figure as the table's final oracle: 12 reproduced price for
price, 7 constant 1.0 pegs answering and current). **3 could not be reproduced** (the FxDAO route for USDx,
EURx and GBPx returns an error today, which the table already records as `unreadable_now`).

**What only you can decide:**

| # | Question | Claude's recommendation |
|---|---|---|
| D1 | Is `base_identity` (USDC priced against USDC, 2 reserves) part of `fixed_peg`? | yes, one rule covers every constant 1.0, and `peg_basis` carries the difference |
| D2 | The `CB4OFHAY` reserve whose asset is an oracle contract: keep it `fixed_peg` with the flag? | yes, and ask the pool operator. It sits in a `setup` pool with zero supply, so no exposure figure moves |
| D3 | The table mixes price units (16 `sdex` rows and the USDC pegs in USDC, 31 rows in USD, 1 in the PT's underlying). Keep each oracle's own unit? | yes, convert in a later step, so the table records what each oracle says |
| D4 | The taxonomy: does a deterministic bond model (Spectra) and a 12 hour feed (RedStone) fit `nav` and `external_feed`, and does a class attach to the oracle or to the (oracle, asked-as asset) pair? | no recommendation: this is a definition. The table currently says `nav` for Spectra (with `price_unit` marking that it is not USD) and `external_feed` for RedStone (with `heartbeat_s` as an attribute) |
| D5 | Approve the table as the Week 1 classification? | after D1 to D4, and with the 3 FxDAO rows marked as unsupported |
| D6 | Licence: the Spectra source (Business Source License 1.1) and the Orbit bridge source (no licence file) are **not stored in the repository**. Their hashes are in the README. Is that how you want it? | yes, it is the cautious choice. If you decide the copies may be kept, say so and they can be added |

After D5, the next step in that README (a runtime resolver through the three wrappers) is Claude's to write,
not before.

## E. Your own work, not choices

| # | What | Why it is yours |
|---|---|---|
| E1 | Recompute fixture cases 8c and 8d by hand from `12` and DEC-027, verify the whole `testdata/fixtures-draft/` file, then move it to `testdata/fixtures/` yourself | `testdata/fixtures/` is RED. The draft's numbers are not independent of Claude's reading of the rule. Case 8c's `exposure_USDC` and `R_A` are now absent (DEC-027 D3) and are not yet recomputed |
| E2 | Add the `CLAUDE.md` zone rows: `docs/methodology/` YELLOW, `testdata/fixtures-draft/` YELLOW (the text is DEC-026 section 3), `docs/funding/`, `internal/blend`, `scripts/blend-ingestion/`, `scripts/blend-exposure-evidence/`, and correct the `docs/context/` row that still calls methodology "red". Set DEC-026's status line to ACCEPTED | loosening Claude's own brief is yours, and P2-9 reports these paths until they exist |
| E3 | Apply the weekly run: `scripts/blend-ingestion/RUNBOOK.md` section 6 | the host and its credentials are yours (`scripts/deploy/`) |
| E4 | Interviews: `docs/funding/sow-2-d1-week1-06-interview-kit.md` is drafted. Choose who, send, schedule, record | contact and outreach are yours |
| E5 | Whether pre-sprint work moves the sprint start date from 1 December | how the 30 day window is reported |
| E6 | Push the branch and open a pull request | nothing is pushed |

## F. Answer in this form

```
A1: P1 | P2
A2: A | B (and: draft the DEC-025 amendment: yes/no)
B (3a, 3b, 4, 5, 6, 7): keep as drafted | list the numbers to change
C (8, 9, 10, 12): confirm | edit | delete, per item
D1..D6: yes | no | change
E: which of E1 to E6 are done
```
