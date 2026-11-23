# SOW 2, Deliverable 1, Week 1, Part 2: status on 24 November 2026, and what blocks it

**Status:** DRAFT. Claude wrote it; Al reviews.
**Date:** 24 November 2026
**Updates:** `sow-2-d1-week1-01-pool-reader.md`, which Al signed on 23 November and which
is therefore not edited. Where this part disagrees with that one, this part is newer.
**The SOW itself is not edited.**

## 1. Week 1, item by item

| SOW Week 1 item | State on 24 November | Evidence |
|---|---|---|
| Pool reader on Soroban RPC (pools, reserves, supplied, oracle contract) | **Done** | `internal/blend`, 12 pools read |
| Ledger stamped raw reads, stored | **Done in code, verified on a throwaway database**; not applied to Al's database | migration 0012, `internal/store/blend.go` |
| Pool count recorded | **Done**: 12 factory pools, none active | statement 01 (unsigned) |
| Cross-check of at least 10 reserves | **Done for what it covers.** 28 of 28 match the Stellar CLI (raw integers); 24 of 24 reserves the Blend web app shows match (amounts, factors, index, cap). 4 reserves of one frozen pool are not shown by the app. Not at a stated ledger, and no dollar figure was checked | `docs/evidences/2026-11-24-blend-reserve-crosscheck/`, `docs/evidences/2026-11-24-blend-webapp-crosscheck/` |
| Classify the oracle source per reserve | **Half done, and the class is not decided.** `keel blend -oracles` names the oracle that prices each reserve: 31 of 53 resolved, 17 behind oracles that cannot be read, 2 are the base asset, 3 unconfigured. Nothing is classified | `docs/evidences/2026-11-24-blend-oracle-landscape/` sections 3 and 7 |
| Document the comparison rule in `docs/methodology` | **Decided, not documented.** DEC-025 records the owner's decisions; the methodology text is Al's to write | DEC-025 |
| First interviews scheduled | Not started (supporting, not a funded deliverable) | |

Of the three Week 1 outputs in the SOW, "working ingestion for all active Blend pools with
ledger stamped raw reads" is delivered; "documented comparison rule" is decided and not yet
written down in the methodology; "first interviews scheduled" is open.

## 2. Progress, on the same basis as before

The eight Deliverable 1 items counted on 23 November, each weighted equally. Equal weights
ignore effort, and the two items not started are the heaviest, so this overstates progress.

| Item | 23 Nov | 24 Nov |
|---|---|---|
| Pool count recorded | done | done |
| Ledger stamped raw reads | done | done |
| Oracle contract and source class | half | half (landscape read, class undecided) |
| Ingestion and storage in Go | done | done |
| API endpoints and OpenAPI | none | none |
| Dashboard view | none | none |
| Comparison rule documented | none | **half** (decided in DEC-025, not written in the methodology) |
| Cross-check of 10 reserves | none | **done** (CLI and web app) |
| **Deliverable 1** | about 44% | **about 62%** |

Across the three deliverables (D2 at 0, D3 at about 10) that is about **24%** against about
18% yesterday, on the same caveat. Weighted by effort (my judgement, and heavier on the
endpoints and the dashboard) Deliverable 1 is about **43%**.

## 3. What blocks, and who unblocks it

| # | Blocker | Blocks | Whose |
|---|---|---|---|
| 1 | The exposure rule written in `docs/methodology/`, including the sentence in `08-collateral.md` that `C_max` is aggregate capacity | the Week 2 endpoint | Al (RED) |
| 2 | Hand computed expected values in `testdata/fixtures`, before any comparison function exists | the same | Al (RED) |
| 3 | The one open item of DEC-025: the verdict when exposure cannot be converted to USDC | the verdict logic being complete | Al |
| 4 | How oracles are classified: the taxonomy (a deterministic bond model and a twelve hour feed fit none of SDEX, external feed, NAV), who owns the address to class table, **and whether the class attaches to the oracle or to the (oracle, asked-as asset) pair**: the same XLM is asked of an external symbol feed in the Fixed pool and of an address keyed feed in YieldBlox (evidence section 7.3) | the per reserve class | Al, with the planned oracle review |
| 5 | A zone row for `internal/blend` in `CLAUDE.md`, which is Claude's own brief | a clean P2-9 audit once the files are committed (they now are) | Al |
| 6 | `make up && make migrate`, then `keel blend` once | the first real ingestion on Al's database | Al |
| 7 | Statement 01 signature | statement 01 being in force | Al |
| 8 | Whether pre-sprint work moves the sprint start date: the SOW proposes 1 December and the work began on 22 November | how the 30 day window is reported | Al |
| 9 | Pushing the branch and opening a pull request | review and merge | Al (nothing is pushed) |

Not blocking, and not Claude's: customer interviews, scheduling `keel blend` on the host,
and the deploy.

## 4. What Claude can do without a decision

- (Done on 24 November: the Blend web app comparison. The app needs no wallet but shows no
  ledger, so keel's readings bracket it. See `docs/evidences/2026-11-24-blend-webapp-crosscheck/`.)
- (Done on 24 November: the oracle resolver. It reports each reserve's underlying oracle
  and the asset that oracle is asked for. The class itself waits on blocker 4.)
- Re-run `keel blend -coverage` and the cross-check on submission day.

It cannot write the Week 2 endpoint until blockers 1 and 2 are cleared, by the owner's own
instruction.

## 5. Erratum to part 1, which is signed

Part 1 says, under "How a figure is computed", that supplied and borrowed are both floored
"because the pool contract itself uses `fixed_mul_floor`". **That is wrong for borrowed.** The
contract rounds what it owes depositors down (`fixed_mul_floor`) and what borrowers owe **up**
(`fixed_mul_ceil`): `blend-contracts-v2` tag `v2.0.0`, `pool/src/pool/reserve.rs` lines 174 to
184. keel rounded borrowed down, so its borrowed amounts could be one smallest unit too low. The
web app comparison found it on two reserves; it is fixed in `internal/blend/reader.go` with a
hand worked test, and `docs/evidences/2026-11-24-blend-webapp-crosscheck/README.md` section 2
has the detail.

No stored or published figure was affected: the only database that held readings was a
throwaway, and the raw integers and the Stellar CLI comparison were never wrong. Part 1 is not
edited, because Al signed it.
