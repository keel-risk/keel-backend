# SOW 2 Statement 01: Blend v2 pool count

**Status:** DRAFT. Claude drafted, Al reviews and signs.
**Date:** 22 November 2026
**Applies to:** `Docs/Keel SOW 2 Instawards Statement of Work.docx` (3 November 2026), Deliverable 1.
**The SOW itself is not edited.** It is the evidence every tracker scores against, so it
stays as written. This statement records a finding that makes Deliverable 1 more
accurate and says how the SOW's Deliverable 1 wording should be read in its light.

## 1. What the SOW says

- Objective: "a Lending Exposure Map that reads every active Blend pool through Soroban RPC".
- Deliverable 1: "reads every active Blend pool on mainnet through Soroban RPC".
- Deliverable 1 success target: "all active Blend v2 pools at sprint start covered, with
  the pool count recorded in Week 1".
- Week 1 output: "Working ingestion for all active Blend pools with ledger-stamped raw reads".
- Evidence, Deliverable 1: "Demonstration of every active Blend pool's reserves".
- Drafting note: "Count active Blend v2 pools from the pool factory and state the number
  in Deliverable 1. DefiLlama tracks 5 yield pools, which is not yet confirmed as the
  lending pool count."

## 2. What the pool factory shows

Source: `docs/evidences/2026-11-04-blend-v2-pool-census/` (commit `d04d108`).

- The Blend v2 pool factory `CDSYOAVXFY7SM5S64IZPPPYB4GVGGLMQVFREPSQQEZVIWXX5R23G4QSU`
  has deployed **12 pools**.
- At ledgers 65299691 to 65299698 (2026-11-04T09:28Z) **none is in active status**
  (status 0 or 1): 4 on-ice, 3 frozen, 5 never left setup.
- Two pools hold material balances: Fixed (`CAJJZSGM…`) and YieldBlox (`CCCCIQSD…`).
  Both are on-ice, which disables new borrowing but leaves supply, withdrawal and repayment
  open. On-ice is a status, not an empty pool.
- DefiLlama's 5 Blend v2 yield rows are **5 reserves in 2 pools**, not 5 pools.

## 3. Why this matters

Read literally, "all active Blend v2 pools" is satisfied by zero pools at the census
ledger. A Lending Exposure Map scoped that way would show nothing, while the Fixed pool
alone held about 51.1 million USDC supplied and 39.4 million USDC borrowed. The exposure
the SOW sets out to measure lives in pools that are not in active status.

## 4. How Deliverable 1 is read from here

Wherever the SOW says "active Blend pool", Keel reads "every pool deployed by the Blend v2
pool factory, whatever its status", with each pool's status reported beside its reserves.
The success target is then: every factory pool at sprint start covered, the count re-run
from the factory in Week 1, and the status of each pool stated at the ledger it was read.

This widens coverage and does not narrow it: every pool the literal reading would cover
is still covered. No other part of the SOW (budget, Deliverables 2 and 3, out of scope,
timeline) changes.

## 5. Not settled by this statement

- The exposure comparison rule for Deliverable 1 remains OPEN and RED (Al).
- The TVL figure in the Problem Statement ($141.08 million, DefiLlama, 20 October 2026)
  differs from the census morning reading ($126.7 million, 4 November 2026). It is
  re-checked on submission day with `recheck.sh` and is not amended here.

## Sign-off

| | Name | Date |
|---|---|---|
| Builder | Al | 23 November 2026 |

