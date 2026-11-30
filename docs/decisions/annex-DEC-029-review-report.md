# DEC-029 review report: exposure comparison draft

**Status:** **Verified under DEC-029: evaluators A and B, owner review by Al on
28 November 2026.** Evaluator A sha256
b4bf73d3eaac14bcc438413e34efc3aca416223261ef85fccd86d9ff9e508fb5. Evaluator B sha256
e14311e0b2a01ecac8f421b0d7811da822009ee67a66562b5709b9fda59d8962. Differences found: 0 of
439 stated fields (`docs/decisions/annex-DEC-029-review-report.md`). Fields the draft did
not state: 112, written in the last section. [A3] decided: the manipulation term is
reported as absent when unreachable (DEC-025 section 3.4, item 1). [C2] decided: caveat 2
is not shown when `C_max` is absent, with the reason in `caveatsNotShown` (DEC-025 section
3.4, item 2; DEC-003 section 13).
Each row is one field of one case. **A** = evaluator A (the session that wrote the draft). **B** = clean-room evaluator. **Draft** = the draft's Expected, transcribed. `missing` = the draft does not state it.

## Summary

| Outcome | Fields |
|---|---|
| agree | 439 |
| draft silent, A = B | 112 |
| A = B, draft differs | 0 |
| A and B differ | 0 |

## 1. Differences to decide (review every row)

None.
## 2. Fields the draft does not state (A and B agree; write them into the fixture or leave undetermined)

| Case | Field | A = B |
|---|---|---|
| 1 | `supplied_per_pool` | 600, 400 |
| 1b | `supplied_per_pool` | 600.0000001, 400 |
| 1c | `supplied_per_pool` | 599.9999999, 400 |
| 1d | `supplied_per_pool` | 400000000000.0000001, 600000000000 |
| 2 | `supplied_per_pool` | 100 |
| 2 | `exposure_per_pool` | 200 |
| 2 | `manipulation_term` | absent |
| 2b | `supplied_per_pool` | 100 |
| 2b | `exposure_per_pool` | 200 |
| 3 | `supplied_per_pool` | 100 |
| 3 | `exposure_per_pool` | 200 |
| 3 | `liquidation_term` | absent |
| 3 | `manipulation_term` | absent |
| 4 | `supplied_per_pool` | 0 |
| 4 | `exposure_per_pool` | 0 |
| 5 | `supplied_per_pool` | 0 |
| 5 | `exposure_usdc` | 0 |
| 5 | `exposure_per_pool` | 0 |
| 5 | `manipulation_term` | absent |
| 5b | `supplied_per_pool` | 0 |
| 5b | `exposure_usdc` | 0 |
| 5b | `exposure_per_pool` | 0 |
| 5b | `liquidation_term` | absent |
| 5b | `manipulation_term` | absent |
| 6 | `supplied_per_pool` | 30, 70 |
| 6 | `liquidation_term` | 0 |
| 6 | `manipulation_term` | absent |
| 7a | `supplied_total` | 1000 |
| 7a | `supplied_per_pool` | 600, 400 |
| 7a | `exposure_per_pool` | 1500, 1000 |
| 7a | `liquidation_term` | 2500 |
| 7a | `manipulation_term` | 4000 |
| 7a | `binding_term` | liquidation |
| 7a | `r_liq` | 0.5 → 0.500000 |
| 7a | `r_man` | 0.15625 → 0.156250 |
| 7a | `caveats` | 1, 3 |
| 7b | `supplied_total` | 1000 |
| 7b | `supplied_per_pool` | 600, 400 |
| 7b | `exposure_per_pool` | 1500, 1000 |
| 7b | `liquidation_term` | 2500 |
| 7b | `manipulation_term` | 4000 |
| 7b | `binding_term` | liquidation |
| 7b | `r_liq` | 0.5 → 0.500000 |
| 7b | `r_man` | 0.15625 → 0.156250 |
| 7b | `caveats` | 1, 3 |
| 7c | `supplied_total` | 1000 |
| 7c | `supplied_per_pool` | 600, 400 |
| 7c | `exposure_per_pool` | 1500, 1000 |
| 7c | `liquidation_term` | 2500 |
| 7c | `manipulation_term` | 4000 |
| 7c | `binding_term` | liquidation |
| 7c | `r_liq` | 0.5 → 0.500000 |
| 7c | `r_man` | 0.15625 → 0.156250 |
| 7c | `caveats` | 1, 3 |
| 7d | `supplied_per_pool` | 500, 300, 200 |
| 7d | `caveats` | 1, 3 |
| 8 | `supplied_per_pool` | 100 |
| 8b | `supplied_per_pool` | 100 |
| 8b | `exposure_usdc` | absent |
| 8b | `exposure_per_pool` | absent |
| 8b | `liquidation_term` | 0 |
| 8b | `manipulation_term` | absent |
| 8b | `binding_term` | liquidation |
| 8b | `r_a` | absent |
| 8b | `r_liq` | absent |
| 8b | `r_man` | absent |
| 8b | `caveats` | 1, 2, 3 |
| 8c | `supplied_per_pool` | 0 |
| 8c | `exposure_per_pool` | absent |
| 8c | `liquidation_term` | 3000 |
| 8c | `manipulation_term` | 5000 |
| 8c | `c_max` | 3000 |
| 8c | `binding_term` | liquidation |
| 8c | `r_liq` | absent |
| 8c | `r_man` | absent |
| 8c | `caveats` | 1, 3 |
| 8d | `supplied_per_pool` | 100 |
| 8d | `exposure_per_pool` | absent |
| 8e | `supplied_per_pool` | 100 |
| 8e | `exposure_per_pool` | absent |
| 8e | `liquidation_term` | absent |
| 8e | `manipulation_term` | absent |
| 9 | `supplied_per_pool` | 100 |
| 9 | `exposure_per_pool` | 1000 |
| 10 | `exposure_per_pool` | absent |
| 10 | `liquidation_term` | absent |
| 10 | `manipulation_term` | absent |
| 10 | `verdict_row` | absent |
| 10b | `exposure_per_pool` | absent |
| 10b | `liquidation_term` | absent |
| 10b | `manipulation_term` | absent |
| 10b | `verdict_row` | absent |
| 11 | `supplied_per_pool` | 5000000 |
| 11 | `exposure_per_pool` | absent |
| 11 | `liquidation_term` | absent |
| 11 | `manipulation_term` | absent |
| 11 | `verdict_row` | absent |
| 11b | `supplied_per_pool` | 5000000 |
| 11b | `exposure_per_pool` | absent |
| 11b | `liquidation_term` | absent |
| 11b | `manipulation_term` | absent |
| 11b | `verdict_row` | absent |
| 12 | `supplied_per_pool` | 300 |
| 12 | `exposure_per_pool` | 600 |
| 12b | `supplied_per_pool` | 1500 |
| 12b | `exposure_per_pool` | 3000 |
| 12b | `manipulation_term` | absent |
| 13 | `supplied_per_pool` | 161000000 |
| 13 | `exposure_per_pool` | 161000000 |
| 14 | `exposure_per_pool` | 0.0000008 |
| 14 | `liquidation_term` | 1 |
| 14 | `manipulation_term` | absent |

## 3. Sample of agreeing traces to read (one per verdict path)

- **Case 1** (MONITORED, row 4): A: 12 s2 row 4 / s3: exposure <= C_max, boundary inclusive | B: Row 4 reached; exposure_USDC <= C_max compared exactly (R_A = 1 is inclusive on the WITHIN side), so WITHIN, per 12 sections 2 and 3.
- **Case 2** (MONITORED, row 3): A: 12 s2 row 3: C_max = 0 | B: Supply exists and C_max = 0, so row 3 gives EXCEEDS (C_max = 0), which needs no price, per 12 section 2.
- **Case 3** (MONITORED, row 2): A: 12 s2 row 2: C_max absent | B: Supply exists and C_max is absent, so row 2 gives UNKNOWN (before the unpriced row), per 12 sections 2 and 5.
- **Case 4** (MONITORED, row 1): A: 12 s2 row 1 (DEC-027 D1): total supplied is 0 | B: Total supplied over all pools is 0, so row 1 gives NO EXPOSURE whatever C_max is and whether or not there is a price, per 12 section 2.
- **Case 8** (MONITORED, row 3'): A: 12 s2/s5: supply, C_max > 0, no price (a price of 0 is no price) | B: Supply exists, C_max > 0 and there is no price (absent or 0), so the row after row 3 gives EXPOSURE UNPRICED, per 12 sections 2 and 5.
- **Case 10** (NOT_MONITORED, row absent): A: 12 s1 (DEC-028 point 3/4): exists only for MONITORED rows; exposure_USDC absent with no price | B: A row that is not MONITORED has no verdict at all, which is not a blank, per 12 section 2.
- **Case 11** (QUOTE_ASSET, row absent): A: 12 s1 (DEC-028 point 3/4): exists only for MONITORED rows; exposure_USDC absent with no price | B: A row that is not MONITORED has no verdict at all, which is not a blank, per 12 section 2.
