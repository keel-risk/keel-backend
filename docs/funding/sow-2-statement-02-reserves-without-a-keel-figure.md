# SOW 2 Statement 02: reserves that have no Keel figure

**Status:** DRAFT. Claude drafted, Al reviews and signs.
**Date:** 23 November 2026
**Applies to:** `Docs/Keel SOW 2 Instawards Statement of Work.docx` (3 November 2026), Deliverable 1.
**The SOW itself is not edited.** It is the evidence every tracker scores against, so it
stays as written. This statement records a finding and says how Deliverable 1's
wording should be read in its light.

## 1. What the SOW says

- Deliverable 1: "a dashboard view that places each reserve's exposure next to Keel's
  depth and maximum safe collateral figures for the same asset."
- Evidence, Deliverable 1: "Demonstration of every active Blend pool's reserves next to
  Keel's depth figures at a stated ledger."

## 2. What the data shows

Source: `keel blend -coverage` (`cmd/keel/blend_coverage.go`), run on 23 November 2026.
Reserves are the census of 4 November 2026
(`docs/evidences/2026-11-04-blend-v2-pool-census/pools.json`, ledgers 65299691 to
65299698). Monitored assets are the 85 returned by `GET https://api.keels.app/v1/assets`
the same day. A reserve is matched to a monitored asset by the contract address the
asset derives to (`internal/blend/sac.go`), never by ticker.

- 53 reserve rows exist across the 12 pools; **28 hold supply**.
- **13 of the 28** are an asset Keel monitors: native XLM (5 rows), USTRY (3), EURC (2),
  AQUA (1), USDGLO (1), USDx (1).
- **15 of the 28 are not**: USDC (4), CETES (3), EURx, GBPx, PYUSD, oUSD, SolvBTC,
  xSolvBTC, TESOURO and `wPT-steakUSDC(USDC)-2026/11/02` (1 each).

**USDC is not an oversight.** It is the quote asset of all 85 pairs (one quote issuer,
`GA5ZSEJY...`), so Keel measures how much of each asset USDC can buy and never measures
USDC itself. It is also a material reserve: the Fixed pool held about 51.1 million
USDC supplied on 4 November, which at a price near one dollar (an assumption, not
read from any source here) is about 51 million dollars. A reading of "each reserve next to Keel's figure for the
same asset" cannot be met for it, because no such figure exists.

## 3. Why this matters

Read literally, the success target is unreachable for 15 of the 28 reserves that hold
anything, including a reserve of that size. The two honest options for a reserve with no Keel
figure are to leave its figure blank or to state that there is none. A blank reads as
"fine" to a person scanning a table, and a zero would be a measurement nobody made. Both
are the failure Keel's own rules name: a null is unknown, never zero and never safe.

## 4. How Deliverable 1 is read from here

Wherever the SOW says "next to Keel's figures for the same asset", Keel reads: **every
reserve is shown with its exposure, and a reserve whose asset Keel does not measure is
shown with an explicit status and the reason** (`quote asset` for USDC, `not monitored`
for the others), not with a blank and not with zero. Coverage is reported beside the
table as a count ("13 of 28 reserves with supply have a Keel figure").

This does not narrow what is delivered: every reserve the literal reading would show is
still shown. No other part of the SOW (budget, Deliverables 2 and 3, out of scope,
timeline) changes. Adding monitored assets is not proposed here.

## 5. Not settled by this statement

- The exposure comparison rule remains OPEN and RED (Al).
- Whether USDC, or any of the other 14, should ever become a monitored asset. That would
  need a different quote and is a scope decision for a later Instaward, not this sprint.
- The census is of 4 November. The count is re-run with `keel blend -coverage` on
  submission day and again after Week 1 reads, because reserves with supply move.

## Sign-off

| Role | Name | Date | Decision |
| --- | --- | --- | --- |
| Builder | Al | 23 November 2026| Accepted |
