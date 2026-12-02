# SOW 2, Deliverable 1, Week 1, Part 5: decision sheet for Al

**Status:** ANSWERED by Al, 29 November 2026. Every choice below is Al's.
**Date:** 24 November 2026
**Update, 3 December 2026:** Al decided E5: the sprint started on 21 November 2026, the day the
funds were disbursed. Section G3 records it with the week dates and what they change.
**Update, 29 November 2026:** Al answered D1 to D6 (section D head and section G2). D4 part (b)
was chosen in conversation the same day: the class attaches to the pair (route, asset asked),
not to an oracle alone. Section E carries a status note of the same date. The two updates
below are dated 24 November and are kept as written; their line "D1 to D6 are not decided"
was true on that date.
**Update, 24 November 2026 (later the same day):** Al decided A1, A2, B (3a to 7) and C (8, 9,
10) and C12 was closed by DEC-028. Sections A to C below are kept as written, each with a
**DECIDED** or **CLOSED** line at its head, and section G records the decisions. D1 to D6
are not decided and are unchanged. Section H lists what rests on the exposure rule.
**Update, 24 November 2026 (third, after review of the draft fixture):** item 5 (pools read at
different ledgers) is closed by DEC-025 section 3.2, and the existence of the raw ratios
`R_liq` and `R_man` is closed by DEC-025 section 3.3 (finding B-1). Nothing is committed.
**Purpose:** what is left in Deliverable 1 Week 1 that only Al can do, with the choices, what each one
changes, and where the answer goes. Answer by number; "take the recommendation" is a valid answer for any
item.
**Sources:** `docs/methodology/12-exposure-comparison.md` (sections 3, 5, 9), DEC-025, DEC-026, DEC-027,
`docs/evidences/2026-11-24-blend-oracle-classification/README.md` (section 5), and the re-check in
`docs/evidences/2026-11-24-blend-oracle-classification-recheck/`.

## A. The exposure comparison rule (`12`): two open choices

**DECIDED, 24 November 2026.** A1: P1. A2: B, and the DEC-025 amendment is written (DEC-025
section 3.1). See section G.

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

**DECIDED, 24 November 2026.** 3a, 3b, 4, 6 and 7 are closed. Item 5 is closed by DEC-025
section 3.2 (per-pool ledger, gap as the maximum over pools; section G, item 5). Item 7 is
refined by DEC-025 section 3.3: `R_A` is absent unless row 4 is reached, while `R_liq` and
`R_man` follow their own existence rule.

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

**CLOSED, 24 November 2026.** Items 8, 9 and 10 are confirmed (section G). Item 12 is closed
by DEC-028, which is why the table below still lists it: it was written before DEC-028.

Confirm, edit, or delete each. Items 11 and 13 were closed by DEC-027.

| Item | Sentence | Source it rests on |
|---|---|---|
| 8 | The price used to turn supply into USDC is Keel's own mid price at the Keel ledger | DEC-025 says "converted to USDC" and does not name the price |
| 9 | `R_liq = exposure_USDC / D_sell(delta_liquidation)` and `R_man = exposure_USDC / MC_orderbookOnly(delta_critical)`, shown as information with no threshold | memo 01, not a DEC |
| 10 | The list of fields the response must be able to show (section 8) | DEC-025 section 6, which says it is "not a decision" |
| 12 | Reserves of assets Keel does not monitor get no comparison and are shown with a status and a reason, never blank and never zero. 15 of the 28 reserves with supply are in this group, USDC among them | statement 02 (signed 23 November), which is not a DEC. Whether a DEC should record it is yours |

**Ratifying `12`** is then one act: clear the markers, remove "DRAFT", and decide A1, A2 and the version
rule (DEC-014 section 10). Until then Week 1's "comparison rule documented" stays at three quarters.
After 24 November the choices are made, and what is left is the ratification act itself:
clear "DRAFT", decide the version under DEC-014 section 10, and commit.

## D. Oracle classification (`docs/evidences/2026-11-24-blend-oracle-classification/`)

**DECIDED, 29 November 2026.** D1, D2, D3, D5 and D6: the recommendation. D4: (a) yes, and
(b) the class attaches to the pair (route, asset asked). See section G2. These are not the
"D1 to D3" of that README's section 5, which are earlier decisions of 24 November.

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
| E1 | Recompute every case of `testdata/fixtures-draft/exposure-comparison-draft.md` by hand from `12` and DEC-025 sections 3.1 to 3.3, DEC-027 and DEC-028, then move the file to `testdata/fixtures/` yourself | `testdata/fixtures/` is RED. The draft's numbers are not independent of Claude's reading of the rule. Cases 12, 12b, 13, 14 and 10b are new, and case 14 (floor then ceiling) is the most error prone. Caveat 2 when `C_max` is absent (cases 3, 5b, 8e) is undecided and is item 10 of the draft's verifier list |
| E2 | Add the `CLAUDE.md` zone rows: `docs/methodology/` YELLOW, `testdata/fixtures-draft/` YELLOW (the text is DEC-026 section 3), `docs/funding/`, `internal/blend`, `scripts/blend-ingestion/`, `scripts/blend-exposure-evidence/`, and correct the `docs/context/` row that still calls methodology "red". Set DEC-026's status line to ACCEPTED | loosening Claude's own brief is yours, and P2-9 reports these paths until they exist |
| E3 | Apply the weekly run: `scripts/blend-ingestion/RUNBOOK.md` section 6 | the host and its credentials are yours (`scripts/deploy/`) |
| E4 | Interviews: `docs/funding/sow-2-d1-week1-06-interview-kit.md` is drafted. Choose who, send, schedule, record | contact and outreach are yours |
| E5 | Whether pre-sprint work moves the sprint start date from 1 December | how the 30 day window is reported |
| E6 | Push the branch and open a pull request | nothing is pushed |

**Status of E, 29 November 2026.** The table above is kept as written on 24 November.

| # | Status |
|---|---|
| E1 | Done. The fixture was verified under DEC-029 (two evaluators and owner review) and moved to `testdata/fixtures/exposure-comparison.md` in commit `0e90d8f` |
| E2 | Done in substance. `CLAUDE.md` has rows for `docs/methodology/`, `testdata/fixtures-draft/`, `docs/funding/` and `internal/blend`, and DEC-026 is ACCEPTED. `scripts/blend-ingestion/` and `scripts/blend-exposure-evidence/` have no row of their own and inherit GREEN from `scripts/` |
| E3 | Open. On 29 November the stored pool readings were found about five days old (`docs/evidences/2026-11-29-blend-exposure-first-run/`) |
| E4 | Open |
| E5 | Open |
| E6 | In part. keel-frontend pull request #15 is open. This repository's branch `feat/sow2-d1-blend-exposure` is not pushed |

## G. Decisions of 24 November 2026, as recorded

Al's written decisions. They are recorded here because no DEC states B3a, B3b, B6, B7, C8,
C9 or C10, and `12` cites this section for them. Whether any of them becomes a DEC is Al's.
A1, A2 and B4 are also in DEC-025 section 3.1 (A2 and B4) or in `12` section 3 (A1).

| Item | Decision |
|---|---|
| A1 | P1: `R_A` shown to 6 decimal places, rounded up (ceiling) |
| A2 | B: a fifth verdict `EXPOSURE UNPRICED`. Option A rejected. Recorded in DEC-025 section 3.1 |
| B3a | The unpriced row sits after row 3 and before row 4: confirmed |
| B3b | A tie between the two terms names liquidation, and both terms are reported separately: confirmed |
| B4 | `floor(b_supply × b_rate / 10^12)`, rounded down, is a methodology definition and not a reading detail, because a cross-check against the pool contract's getters agrees only if the rounding is written. Recorded in DEC-025 section 3.1 |
| B5 | Pools read at different ledgers. First sent to the reader; closed by DEC-025 section 3.2: each pool row shows its own `L_pool`, the asset row shows the minimum and maximum, and the gap is the maximum over pools of `\|L_pool - L_keel\|`. The reader check below is the evidence and the reader is unchanged |
| B6 | The gap is an absolute value, with both ledger numbers shown: confirmed |
| B7 | `R_A` under `NO EXPOSURE` is absent. It exists only when row 4 is reached. DEC-025 section 3.3 keeps this for `R_A` and gives `R_liq` and `R_man` their own rule (below) |
| B-1 | `R_liq` and `R_man` exist if and only if `exposure_USDC` exists and is above 0 and their own denominator exists and is above 0, whatever the verdict row. `R_man` is also absent when manipulation is unreachable. Recorded in DEC-025 section 3.3. Rejected: raw ratios only at row 4, which hides `R_liq` where `C_max` = 0 |
| C8 | The conversion price is Keel's mid price at the Keel ledger, not the Blend oracle's price: confirmed |
| C9 | Formulas of `R_liq` and `R_man` from memo 01: confirmed, with one sentence in `12` section 4 that the raw ratios are not comparable with `R_A` and must not be shown on the same scale. Display: 6 places, rounded up from the exact quotient (DEC-025 section 3.2). Existence: DEC-025 section 3.3 |
| C10 | The field list of `12` section 8 is what the response must be able to show: confirmed |
| C12 | Closed by DEC-028 |
| D1 to D6 | **Not decided** on 24 November. Decided on 29 November: section G2 |

## G2. Decisions of 29 November 2026, as recorded

Al's answers to section D, given in the answer form (section F) and, for D4 part (b), in
conversation the same day. Recorded in the classification README too (its section 5).

| Item | Decision |
|---|---|
| D1 | `base_identity` (USDC priced against USDC, 2 reserves) is part of `fixed_peg`; `peg_basis` carries the difference |
| D2 | The `CB4OFHAY` reserve whose asset is an oracle contract stays `fixed_peg` with its flag. The pool operator is to be asked whether it is intended |
| D3 | The table keeps each oracle's own price unit (`price_unit`); conversion is a later step |
| D4 | (a) Spectra is `nav`, with `price_unit` marking it is not USD, and RedStone is `external_feed`, with `heartbeat_s` as an attribute. (b) The class attaches to the pair (route, asset asked): the oracle the pool is configured with, followed through `path` to the final oracle, and `key_asked`. Not to an oracle alone, because six of the oracles pools call return different classes for different assets (for example `CAVRP26C`: 4 `external_feed`, 6 `nav`), and the `fixed_peg` rows have no final oracle to attach a class to |
| D5 | The table is approved as the Week 1 classification, with the 3 FxDAO rows (USDx, EURx, GBPx) marked as unsupported, as the recommendation set out. The marking is not yet in the table (it still reads `unreadable_now` with no `unsupported` mark), so the condition is open. **Met later on 29 November:** the three routes carry the attribute `unsupported` (classification README, section 5) |
| D6 | The Spectra source (Business Source License 1.1) and the Orbit bridge source (no licence file) stay out of the repository; their commits and hashes are in the README |

**Item 5, the reader check (read only, `internal/blend/reader.go` and `rpc.go`; no code
changed). CLOSED by DEC-025 section 3.2; kept as the evidence.** Reserves of all pools are **not** read in one RPC response. Each `Invoke` is one
`simulateTransaction` and takes its own `latestLedger`. A pool takes a `get_config`, a
`get_reserve_list` and one `get_reserve` per reserve, so a pool of 5 reserves is 7 calls. The
reader compares every call's ledger with the first call's and retries up to three times for
one consistent ledger, and otherwise returns the last reading with `Consistent` false. Pools
are read in a plain loop in `cmd/keel/blend.go`, one after the other. So **consistency is
per pool and not across pools**, which agrees with the ledgers 65645424 to 65645432 recorded
on 24 November. Each `ReserveReading` carries its own ledger and each `PoolReading` carries
the first call's. The choice this sheet left to Al is made in DEC-025 section 3.2: the
methodology shows per-pool ledgers and the maximum gap, so the reader needs no change.

## G3. Decision of 3 December 2026: the sprint start date (E5)

Added on 3 December 2026. The E table above is kept as written; its line "E5 | Open" was true
on 29 November.

**Al, in discussion on 3 December 2026: the sprint started on 21 November 2026, the day the
funds were disbursed.** The proposed 1 December and the question of whether pre-sprint work
counts are both superseded: no work in this sprint is pre-sprint, because the first Blend
commit is dated 24 November.

**The weeks, read as four consecutive seven day weeks from day one.** That reading is the
drafting's, and it is stated because the SOW names weeks without dates. It ends on the day the
work is to be submitted, 18 December 2026, which is the reason to believe it.

| Week | Dates (2026) |
|---|---|
| 1 | 21 to 27 November |
| 2 | 28 November to 4 December |
| 3 | 5 to 11 December |
| 4 | 12 to 18 December |

**What the date changes, measured against the SOW's own deadlines.** Each is a fact about
dates already in the repository, not a judgement.

| SOW clause | Deadline | What happened | Result |
|---|---|---|---|
| D1: the comparison rule "documented in docs/methodology before Week 1 ends" | 27 November | `12-exposure-comparison.md` written 24 November as a draft, ratified 29 November | documented in time; ratified two days into Week 2 |
| D1: "the pool count recorded in Week 1" | 27 November | statement 01 signed 23 November (12 pools); first `keel blend` pass stored 24 November | met |
| D1: "all active Blend v2 pools at sprint start covered" | | the census reads the factory's `deploy` events through 4 November; the RPC event window checked on 30 November reaches back to about 23 November | **not shown for 4 to 23 November**: a pool deployed in that window is not ruled out. The weekly pass of E3 closes it |
| D2: the collapse definition "documented in docs/methodology before Week 2 starts" | 28 November | decision sheet 1 December, DEC-030 accepted and `13` drafted 2 December | **late by five days**, and `13` is not yet ratified |
| Week 1 output: "first interviews scheduled" | 27 November | none scheduled | **missed** (E4) |
| Week 2 outputs: Exposure Map live on the API and dashboard; collapse markers on `/history`; contract bump | 4 December | `/v1/exposures` answers 404 in production on 3 December; PR #15 open; markers wait for the fixtures; contract 1.14.0 proposed in PR #5 | **at risk**: Week 2 ends tomorrow |

**Records this makes stale, kept as written.** `docs/evidences/2026-11-30-blend-pool-recount-sprint-start/`
is titled "at sprint start" and is a Week 2 recount; its count, 12 pools, is unchanged from Week 1.
Part 4 section 4 says the percentages "measure work done before the sprint"; from this decision
they measure work inside it.

## H. What rests on the exposure rule, and which records state it

`CLAUDE.md` asks that an acceptance criterion depending on a methodology decision cites the
decision. The SOW is read only and statement 02 is signed, so neither is edited. This table
is the citation.

| Criterion | Source | Rests on |
|---|---|---|
| Exposure placed beside Keel's depth and `C_max` for the same asset | SOW 2 D1; statement 02 section 1 | DEC-025 (D1 to D6, section 3.1), DEC-027 (D1 to D3) |
| Every reserve shown, including those with no Keel figure | statement 02 section 4 | DEC-028 (points 1 to 5), which closes `12` section 9 item 12. Statement 02 section 5 says "the exposure comparison rule remains OPEN": true when signed, and superseded by DEC-025 and DEC-028 |
| A verdict is never blank | `12` section 2 | DEC-025 D4, scoped to `MONITORED` rows by DEC-028 point 3 |
| A reserve with no price is not safe and not zero | `12` section 5 | DEC-025 section 3.1, DEC-027 D2 and D3 |
| Supplied amount labelled "upper bound" | `12` section 1 | DEC-025 D1 and section 2 |
| Raw reads match the pool contract's getters | SOW 2 D1 cross-check | DEC-025 section 3.1 item 2 (the rounding rule) |
| Each output carries `LedgerSeq` and `MethodologyVersion` | `CLAUDE.md` rule 1 | `12` sections 7 and 8 |
| Two ledger numbers and their gap | `12` section 7 | DEC-025 D3 and section 3.2 (per-pool `L_pool`, maximum gap); owner decision B6 (section G) |
| Raw ratios `R_liq` and `R_man` shown beside `R_A` | `12` section 4 | DEC-025 section 3.2 (display) and section 3.3 (when they exist) |
| `R_A` absent unless the verdict is decided by comparison | `12` section 2 | DEC-025 section 1.5 item 3, read as `R_A` by section 3.3 |
| Coverage count beside the table ("13 of 28") | statement 02 section 4 | DEC-028; the counts are re-run with `keel blend -coverage` |

## F. Answer in this form

```
A1: P1 | P2
A2: A | B (and: draft the DEC-025 amendment: yes/no)
B (3a, 3b, 4, 5, 6, 7): keep as drafted | list the numbers to change
C (8, 9, 10, 12): confirm | edit | delete, per item
D1: yes
D2: yes
D3: yes
D4: yes
D5: yes
D6: yes
E: which of E1 to E6 are done
```
