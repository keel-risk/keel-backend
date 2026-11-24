# SOW 2, Part 4: independent audit of Deliverable 1 and Week 1, and the overall breakdown

**Status:** DRAFT. Claude wrote it; Al reviews.
**Date:** 24 November 2026
**Supersedes:** the percentages in parts 2 and 3. Part 1 is signed and is not edited.
**The SOW itself is not edited.**

## 1. How this audit differs from the earlier status documents

Parts 2 and 3 were assembled from reading files and from what other sessions reported. This
part re-checks by running. What was **run on 24 November 2026** and what was only **read**:

| Check | How |
|---|---|
| Build, vet, tests | run: build and vet clean, 586 tests passed, 61 skipped, 0 failed |
| Ingestion | run against mainnet: 12 pools, 53 reserves, 0 failed, 0 inconsistent ledgers |
| Storage | run on a throwaway Postgres: all 12 migrations apply from the current tree, store integration tests pass, two real `keel blend` passes stored 24 pool readings and 106 reserve rows, every reading with a ledger and a methodology version, amounts as `numeric` |
| The owner's database | **not reachable**: port 5433 refused the connection, so migration 0012 is not known to be applied anywhere that matters |
| Cross-checks | recomputed from the stored raw data: 28 of 28 against the Stellar CLI, 24 of 24 shown by the Blend web app (4 reserves of one frozen pool are not shown by the app) |
| Oracle classification table | run: its 53 keys equal the 53 live reserves; its final oracle agrees with the independent resolver on 31 of 31 reserves both can resolve; two claims spot-checked on chain and true (`CCXUCI36` last priced 364.4 days ago; USDGLO and PYUSD priced exactly 1.0 by the YieldBlox adapter). The other 22 rows rest on reads this audit did not reproduce |
| API, dashboard, runbook | read: the OpenAPI contract still has 5 paths, no frontend file mentions exposure, no runbook for `keel blend` exists |
| D2, D3 | read and run: no collapse marker, feed or stream anywhere; `@keel-official/mcp` on npm has only `0.1.0` |

**Not audited:** the hours and budget, the production API beyond its health endpoint, and the
landing page.

## 2. Deliverable 1, against what the SOW text requires

Fourteen requirements from the Deliverable 1 paragraph, its success targets and its evidence
list (sections 4.1 and 6.1 of the SOW). Equal weights; done = 1, quarter steps otherwise.

| # | Requirement | Score | Basis |
|---|---|---:|---|
| 1 | Read every Blend pool through Soroban RPC | 1 | run: 12 pools. No pool is in an active status, so "every active pool" is read as every factory pool (statement 01, signed 23 November) |
| 2 | Reserves and supplied amount per reserve | 1 | run. The amount is total supplied, labelled an upper bound (DEC-025) |
| 3 | The configured oracle contract | 1 | run: 12 of 12 pools |
| 4 | The oracle source class | 0.75 | a 53 row draft table, partly reproduced, not approved, taxonomy open |
| 5 | Raw reads stored with ledger provenance | 0.75 | proven on a throwaway database, not applied to the owner's |
| 6 | Every row carries `LedgerSeq` and `MethodologyVersion`, decimal strings | 1 | run on stored rows |
| 7 | The comparison rule documented in `docs/methodology` | 0.75 | `12-exposure-comparison.md`, committed, a draft with 2 choices open and 6 sentences awaiting confirmation |
| 8 | Pool count recorded, all pools at sprint start covered | 0.75 | 12 recorded; the sprint has not started, so it is re-run on 1 December |
| 9 | At least 10 reserves cross-checked against getters and against the web app at the same ledger | 0.75 | 28 and 24 reserves; the app prints no ledger, so keel's readings bracket it |
| 10 | New read-only API endpoints | 0 | none |
| 11 | Endpoint documented in OpenAPI with examples | 0 | none |
| 12 | Dashboard view of exposure next to depth and `C_max` | 0 | none |
| 13 | Evidence: the ingestion runbook | 0 | none (the week 1 record has a short "how to run it") |
| 14 | Evidence: every pool's reserves next to Keel's depth at a stated ledger | 0 | not built; the nearest are the worked examples in memo 01 |
| | **Total** | **7.75 of 14** | **55%** |

Weighted by effort, which is my judgement (ingestion and storage 20, endpoints 20, dashboard
25, oracle 10, cross-check 7, rule 5, pool count 3, runbook and demonstration 10):
**about 36%**. The equal weight figure flatters the work, because the unbuilt items are the
heaviest.

**Continuity with parts 2 and 3.** On their 8 item rubric this audit also gives 5.0 of 8, or
62.5%. Part 3's 69% came from scoring two drafts at 0.75 and the cross-check at 1. The
difference from 55% is that the 14 item list counts the OpenAPI examples, the runbook and the
demonstration, which the 8 item list folded into "endpoint".

## 3. Week 1

**Planned work (5 items in the SOW):** pool reader 1, classify oracle source 0.75, store raw
reads with provenance 0.75, document the comparison rule 0.75, start interviews 0 = **3.25 of
5, 65%**; leaving out the interviews, which are a supporting commitment and not funded,
**81%**.

**The three outputs the SOW names:** working ingestion with ledger stamped raw reads 0.75
(it works and stores, but nothing is stored where the owner can see it), documented comparison
rule 0.75, first interviews scheduled 0 = **1.5 of 3, 50%**.

**Interviews.** The Customer Development Plan exists (3 November) and every evidence row in it
is "Open". No interview is recorded as scheduled.

## 4. Deliverables 2 and 3, and the overall figure

| Deliverable | Requirements | Score | % |
|---|---:|---:|---:|
| D1 Lending Exposure Map | 14 | 7.75 | **55%** |
| D2 Depth Collapse Timeline: definition, markers on `/history`, hand worked fixture and conformance test, DEC-003 contract change and regenerated mocks, timeline in the asset view | 5 | 0 | **0%** |
| D3 Risk Signal Distribution: RSS/Atom feed, SSE stream, the 900 second delivery target, at least 3 new keel-mcp tools, a scoped npm release, the recorded agent session, rate limits and error handling | 7 | 0.5 | **7%** |

The 0.5 in D3 is the scoped npm name: `@keel-official/mcp` exists and `0.1.0` is published,
but version `0.2.0` is not, and it would carry none of the new tools. A "collapse" match in
the frontend is CSS `border-collapse`, and the band transitions in keel-mcp's existing
`get_risk_history` are computed on the client, not published as a feed.

| Way of counting | Overall |
|---|---:|
| Mean of the three deliverables, requirements counted equally | **21%** |
| The same, with D1 weighted by effort (36%) | **14%** |
| By the SOW's own expected outputs: 11 clauses over the four weeks, 1.5 delivered | **14%** |

**The honest range is about 14 to 21 percent**, and the figure I would quote is "about 15 to 20
percent". The sprint is proposed to start on 1 December 2026, and this work began on
22 November, so the percentages measure work done before the sprint.

By week, counting the SOW's "Expected Output" clauses: week 1 1.5 of 3; week 2 0 of 3 (the
cross-check, a week 2 task in the SOW, is done early and counted under D1); week 3 0 of 3;
week 4 0 of 2, although the ingestion tests and the evidence documents that week 4 asks for
partly exist.

## 5. What the audit found wrong in the existing records

1. Part 3 said the class counts were "7 `unverified_provenance`"; the table has 7
   `fixed_peg`. It also said statement 01 was unsigned; it is signed. Both are corrected in
   part 3, which now points here.
2. "Stored" in parts 1 and 2 was true of a throwaway database and of no database the owner
   can see.
3. The classification evidence was untracked and in `docs/evidence/` (singular), a path the
   zone map does not name. It was moved to `docs/evidences/`.
4. Two third party source files in that evidence (Spectra, Business Source License 1.1; Orbit,
   no licence file) are not stored in the repository. The README records their hashes and
   upstream commits. The licence call is the owner's.
5. P2-9 still reports `docs/funding`, `docs/methodology` and `internal/blend` as having no
   row in the zone map. `CLAUDE.md` rows are the owner's to add.

## 6. What moves the numbers, in order of effect

1. The owner's decisions and fixtures: ratify `12`, choose its two open points, verify the
   fixture draft by hand. They unlock the endpoint, the OpenAPI examples and the dashboard,
   which are 4 of the 14 D1 requirements and the heaviest.
2. `make up && make migrate`, then `keel blend`, so something is stored where it can be seen.
3. Approve the classification table and decide the taxonomy.
4. Start D2 and D3, which are untouched and are 12 of the 26 requirements counted here.
5. The interviews, which are not code.

## 7. Addendum, 24 November 2026: stored on the owner's database

After the owner ran `make up && make migrate` (migration 0012 applied, 11 already present),
`keel blend` was run against that database (`localhost:5433`, database `keel`).

| Check | Result |
|---|---|
| Pass | 12 pools read, 0 failed, 0 on an inconsistent ledger, ledgers 65645424 to 65645432 |
| `blend_pool_readings` | 12 rows, 12 distinct pools, all `ledger_consistent`, all methodology `1.0.8-draft` |
| `blend_reserve_readings` | 53 rows over 17 distinct assets, 0 without a ledger, 0 whose ledger differs from its pool's |
| Amount columns | `numeric` |
| `runs` | one `blend` run (id 141), 12 ok, 0 failed, finished |

**Effect on the scores.** Requirement 5 moves from 0.75 to 1, so Deliverable 1 is **8.0 of 14,
57%**. Week 1 planned work is 3.5 of 5 (70%), or 87.5% leaving out the interviews; the three
named outputs are 1.75 of 3 (58%). The overall range stays about 14 to 21 percent, because the
unbuilt items dominate. Statement 01 still says 12 pools and is unchanged.

What this does not show: the run is a single pass, not scheduled, and the pools are all
inactive, so every reading is of a market with no live lending.
