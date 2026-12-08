# SOW 2, closing: every requirement and the evidence that answers it

**Status:** DRAFT. Claude drafted it on 7 December 2026; Al reviews and signs. It is finished on
or after 18 December 2026, when the open rows below are closed or stated as not met.
**Rubric:** the 14, 5 and 7 requirements of `sow-2-d1-week1-04-audit-and-overall-breakdown.md`
sections 2 and 4, equal weights, scored in quarters. The SOW itself is not edited.
**Repositories:** keel-backend unless a row says otherwise. An evidence directory is under
`docs/evidences/`.

## 1. Where it stands on 9 December 2026

| Deliverable | Score | Open |
|---|---:|---|
| D1 Lending Exposure Map | 13.5 of 14, **96%** | the dashboard view is not live (12) |
| D2 Depth Collapse Timeline | 4.5 of 5, **90%** | the timeline in the asset view is not live (5) |
| D3 Risk Signal Distribution | 7 of 7, **100%** | none; the live delivery log runs to 18 December |
| Mean | **95%** (95.5) | |

## 2. Deliverable 1

| # | Requirement | Score | Evidence |
|---|---|---:|---|
| 1 | Read every Blend pool through Soroban RPC | 1 | `2026-11-30-blend-pool-recount-sprint-start/` (12 pools, 0 failed); `2026-12-02-blend-exposure-production/`; every pool read as every factory pool under `sow-2-statement-01-blend-v2-pool-count.md` |
| 2 | Reserves and supplied amount per reserve | 1 | the same two; total supplied labelled an upper bound (DEC-025) |
| 3 | The configured oracle contract | 1 | `2026-11-24-blend-oracle-landscape/` |
| 4 | The oracle source class | 1 | `2026-11-24-blend-oracle-classification/` (approved by Al, 30 November) and `-recheck/` |
| 5 | Raw reads stored with ledger provenance | 1 | `2026-12-02-blend-exposure-production/`; the `keel-blend` service every six hours since 2 December (`scripts/blend-ingestion/RUNBOOK.md` section 6.1) |
| 6 | Every row carries `LedgerSeq` and `MethodologyVersion`, decimal strings | 1 | the same, and the contract's `Exposure` schema |
| 7 | The comparison rule documented in `docs/methodology` | 1 | `docs/methodology/12-exposure-comparison.md`, ratified 29 November; DEC-025, DEC-027, DEC-028 |
| 8 | Pool count recorded, all pools at sprint start covered | 1 | `2026-11-04-blend-v2-pool-census/`, `2026-11-30-blend-pool-recount-sprint-start/`, `2026-12-07-blend-pool-coverage/`. Closed 9 December 2026 by Hubble: the factory's whole history holds exactly the 12 census pools, and Hubble holds every ledger of 4 to 23 November (section 5 of the last) |
| 9 | At least 10 reserves cross-checked against getters and the web app at the same ledger | 1 | `2026-11-29-blend-same-ledger-crosscheck/`, `2026-11-29-blend-webapp-same-ledger/` |
| 10 | New read-only API endpoints | 1 | `GET /v1/exposures`, `2026-12-02-blend-exposure-production/` |
| 11 | The endpoint documented in OpenAPI with examples | 1 | `docs/api/keel-openapi.yaml`, contract 1.16.0, with regenerated mocks |
| 12 | Dashboard view of exposure next to depth and `C_max` | **0.5** | built in keel-dashboard, branch `feat/exposure-and-collapse-views`. **Open:** not merged, not live on keels.app |
| 13 | Evidence: the ingestion runbook | 1 | `scripts/blend-ingestion/RUNBOOK.md` |
| 14 | Evidence: every pool's reserves next to Keel's depth at a stated ledger | 1 | `2026-12-02-blend-exposure-production/` (it supersedes `2026-11-24-blend-pools-beside-keel-depth/`) |

## 3. Deliverable 2

| # | Requirement | Score | Evidence |
|---|---|---:|---|
| 1 | The collapse definition | 1 | DEC-030; `docs/methodology/13-collapse-timeline.md`, ratified 3 December |
| 2 | Markers on `/history` | 1 | `2026-12-06-collapse-markers-production/`: 85 assets, 361 events, the feed agrees with every one |
| 3 | A hand-worked fixture and a conformance test | 1 | `testdata/fixtures/collapse-timeline.md` and `collapse-timeline-ustry.md`, read by `internal/conformance/collapse_test.go` |
| 4 | The DEC-003 contract change and regenerated mocks | 1 | `docs/api/keel-openapi.yaml` (`collapseEvents` and `collapseRule` since 1.14.0) and `docs/api/mocks/` |
| 5 | The timeline in the asset view | **0.5** | built in keel-dashboard, the same branch as D1 item 12. **Open:** not live |

## 4. Deliverable 3

| # | Requirement | Score | Evidence |
|---|---|---:|---|
| 1 | RSS/Atom feed | 1 | `2026-12-06-collapse-signals-production/`: `transition`, `collapse_entry` and `collapse_exit` on `/v1/feed.atom`, 49 of 49 collapse events equal to `/history` |
| 2 | SSE stream | 1 | the same, and `2026-12-07-nginx-proxy-and-rate-limit/` (held through the proxy with heartbeats) |
| 3 | The 900 second delivery target | 1 | `2026-12-03-delivery-replay-sprint/`: 251 of 251 replayed, rerun on the merged code; live log on the host (section 4.1): 140 of 140 transitions within 900 s to 8 December, connected 99.98%; `2026-12-08-delivery-log-crosscheck/`: checked against the store, all 391 sprint transitions to 8 December delivered within 900 s, 251 replayed and 140 live, none missing. **To add after 18 December:** the same check to the sprint's end |
| 4 | At least 3 new keel-mcp tools | 1 | keel-mcp `get_exposures`, `get_collapse_events`, `get_band_transitions` |
| 5 | A scoped npm release | 1 | `@keel-official/mcp@0.3.0`, 3 December 2026 |
| 6 | The recorded agent session | 1 | `2026-12-07-agent-session-model/` (a model chose the calls; pull request #31) and `2026-12-07-agent-session-production/` (the scripted byte check) |
| 7 | Rate limits and error handling | 1 | `2026-12-07-nginx-proxy-and-rate-limit/`; `internal/api/errors_test.go` |

**Collapse exits and the 900 seconds.** The live log shows `collapse_exit` delivered 3,600 to
4,500 s after the exit's reading. That is the rule, not a delay: an exit is announced at the
reading that qualifies it under DEC-030, about T = 1 hour after the first clean reading, and the
900 s target of DEC-031 point 4 is stated for transitions. Pull request #32's
`TestHubEmitsACollapseExitOnceAtTheReadingItQualifies` pins that behaviour.

### 4.1 The live delivery log, read by Al

`summarize.py` over `/srv/app/keel/delivery-log/log` on the host, which has run since
2026-12-03T10:33:57Z. Each reading covers the whole log to that moment.

| Read | Covers | Transitions within 900 s | Median / max | Collapse kinds within 900 s | Connected |
|---|---|---:|---|---:|---|
| 7 December | about 4.3 days | 112 of 112 | 17.1 / 40.9 s | 7 of 15 | 371,173 of 371,258 s (99.98%) |
| 8 December, about 16:35 UTC | 453,682 s, 5.25 days | **140 of 140** | **14.7 / 40.9 s** | 10 of 21 | 453,594 of 453,682 s (99.98%) |

All 11 collapse events over 900 s on 8 December are `collapse_exit`, at 3,610 to 4,511 s: the rule
above, not a delay. They are AQUA (6), EURMTL (2), USTRY (2) and USDM (1). The log was
disconnected for 88 s in all, 3 s of them after the 7 December reading (the nginx reload of
that evening is a likely cause, not a checked one). A transition that closed while it was
disconnected would be missing from the log rather than counted late; the final summary on 18
December checks the log against the store's transitions for that.

## 5. Week 4 outputs

| Output | State | Evidence |
|---|---|---|
| Error handling and rate limits | done | `2026-12-07-nginx-proxy-and-rate-limit/` |
| Regression tests | done | pull request #32: a map of the tests behind every SOW 2 surface, and two tests added (a live collapse exit, the stream's asset filter) |
| Demo recording | **not made** | the SOW's Week 4 output is "Full workflow demonstrated from pool selection to exposure, timeline, feed delivery and keel-mcp answer; all artifacts publicly available", and its objective names the same steps. The agent session (`2026-12-07-agent-session-model/`) is the last step only. Pool selection, exposure beside depth and the timeline are dashboard views, so the recording waits on the dashboard going live |
| Evidence | this file | finished on 18 December |

## 6. What is not met, and stays not met

- **Week 1, "first interviews scheduled".** None was scheduled by 27 November (decision sheet
  E4). It cannot be met after the week.

## 7. Before signing

- [x] Al's Hubble query, `2026-12-07-blend-pool-coverage/` section 5, 9 December 2026: 12 pools,
      0 extra, 0 missing, the gap's ledgers complete. D1 item 8 to 1.
- [ ] The dashboard merged and live: D1 item 12 and D2 item 5 to 1.
- [x] Pull requests #31 and #32 merged, 7 December 2026.
- [ ] The delivery log's summary on 18 December added to D3 item 3.
- [x] The demo recording row of section 5 stated, 9 December 2026, from the SOW's Week 4 text.
- [ ] The full workflow recorded once the dashboard is live.
- [x] The evidence READMEs that read DRAFT after their merge: all seven marked "REVIEWED by Al,
      8 December 2026" on Al's statement that day (pull request #34).

## Sign-off

| | Name | Date |
|---|---|---|
| Builder | | |
