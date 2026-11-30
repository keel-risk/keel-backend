# SOW 2 Memo 01: options for the exposure comparison rule

**Status:** DRAFT, for Al's decision. Claude prepared the options and the worked examples.
**Decisions recorded 23 November 2026** (Al, in discussion; see the last table). One item
is still open: the verdict when exposure cannot be converted to USDC (for example, no mid
price because `priceSource` is "none").
**Superseded in part by memo 02** (`sow-2-memo-02-exposure-rule-tested-against-february.md`,
same day): its D4 recommendation below ("show no ratio below a floor") is WRONG, because it
would hide the exploit ledger where `C_max` is exactly 0. Read memo 02 first; the rest of
this memo still stands.
**Date:** 23 November 2026
**Applies to:** `Docs/Keel SOW 2 Instawards Statement of Work.docx`, Deliverable 1:
"The rule that compares exposure against Keel's figures is a methodology decision
documented in docs/methodology before Week 1 ends (OPEN)."
**This memo defines no rule.** `docs/methodology/` is RED: Al writes the definition.
Nothing below is a fixture, and no number in it should be copied into one. The
figures are illustrations computed by Claude from live data on the day named.

## 1. What the methodology already fixes

`docs/methodology/08-collateral.md` defines the number the comparison would use:

```
C_max = min( D_sell(δ_liquidation) × h , MC_orderbookOnly(δ_critical) × m )
        (the second term is dropped when δ_critical is unreachable through the order book)
δ_liquidation = 0.10   h = 0.5   δ_critical = 0.5   m = 0.25
```

Three statements in it bind the comparison whichever way it goes:

- "Both terms must be reported separately, not only their minimum." The API already
  does this (`maxSafeCollateralLiquidation`, `maxSafeCollateralManipulation`).
- Every absolute figure is in USDC (the quote asset is global, `02-pair-selection.md`
  section 1), so exposure has to be converted to USDC before it can be compared.
- The defaults are "chosen, not calibrated", and that must appear beside the figure.

## 2. The data behind the examples

- **Pools:** `keel blend -dry-run -no-discover` on 23 November 2026, pool ledgers
  65618051 to 65618054. Amounts are the pool contract's own, rounded as it rounds them (supply down, debt up).
- **Keel figures:** `GET https://api.keels.app/v1/asset/{assetId}/depth`, Keel ledgers
  65618006 to 65618019. Exposure in USDC is `supplied × midPrice` from that response.
- **Ledger gap:** 32 to 48 ledgers between the two reads, which is a few minutes
  (assuming roughly five seconds per ledger; that rate is not measured here).
- **Matching:** by contract address (`keel blend -coverage`), never by ticker.

Reproduce with those two commands. The examples need a pool, so they are limited to
the 13 reserves with supply that Keel monitors (statement 02).

## 3. The two options

**Option A: one ratio against `C_max`.** `R_A = exposure_USDC / C_max`. Over 1 means
the supplied amount exceeds what Keel says the market can safely carry.

**Option B: each term separately.** `R_liq = exposure_USDC / D_sell(0.10)` and
`R_man = exposure_USDC / MC_orderbookOnly(0.5)`, shown side by side, with no combined
figure. `R_man` does not exist when the order book cannot reach δ_critical.

### Worked examples

| Pool (status) | Asset | Supplied (tokens) | Exposure USDC | `C_max` | `R_A` | `D_sell(10%)` | `R_liq` | `MC_ob(δ0.5)` | `R_man` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Fixed (on-ice) | XLM | 698,779,436.50 | 89,134,362.91 | 97,245.11 | 916.59 | 194,490.22 | 458.30 | unreachable | n/a |
| YieldBlox (on-ice) | XLM | 657,397.11 | 83,855.75 | 97,245.11 | 0.86 | 194,490.22 | 0.43 | unreachable | n/a |
| Fixed (on-ice) | EURC | 73,860.04 | 80,179.17 | 58,150.45 | 1.38 | 190,226.15 | 0.42 | 232,601.80 | 0.34 |
| YieldBlox (on-ice) | USDGLO | 669.97 | 671.64 | 34.07 | 19.71 | 68.14 | 9.86 | unreachable | n/a |
| YieldBlox (on-ice) | AQUA | 1,703,318.22 | 360.03 | 5,066.45 | 0.07 | 16,534.31 | 0.02 | 20,265.81 | 0.02 |
| (frozen pool `CBYOBT7Z`) | USDx | 635.15 | 641.51 | 0.000003978 | about 161,000,000 | 4,256.84 | 0.15 | 0.0000159 | about 40,000,000 |

### What the examples show

1. **A is B, rescaled and combined.** In every row `R_A = max(R_liq / h, R_man / m)`
   (XLM Fixed: 458.30 / 0.5 = 916.6; EURC Fixed: 0.34 / 0.25 = 1.38). So choosing A is
   choosing to apply `h` and `m` and to report only the binding term, which the API
   already reports separately. Choosing B gives the reader the raw ratios and then
   needs a threshold for each, which the methodology does not have.
2. **A has a natural threshold, 1.** B has none unless you define two. A new threshold
   is a new chosen constant, and limitation 5 says thresholds are already chosen, not
   calibrated.
3. **Ratios become absurd when `C_max` is near zero.** USDx's `C_max` is 0.000003978,
   so its ratio is in the hundred millions. The number is correct and means nothing to a
   reader. Either option needs a rule for this.
4. **The XLM ratio is large and will be quoted.** 917 times is what Keel's own figures
   give, and limitations 3 and 4 of `11-limitations.md` say it can overstate the risk:
   path payments through intermediate assets are not counted, and centralised exchange
   liquidity is invisible, so "true effective liquidity may exceed what Keel reports".
   The depth here is also the XLM/USDC pair only.

## 4. Decisions that apply to either option

These are not choices between A and B. Each one changes the number.

| # | Decision | Candidates | Why it matters |
|---|---|---|---|
| D1 | What counts as exposure | (a) total supplied; (b) supplied weighted by the reserve's collateral factor; (c) only supply used as collateral | A reserve's `b_supply` is the whole pool's supply of that asset. I have not confirmed whether it includes supply that is not enabled as collateral, and the reserve level data cannot separate it; (c) would need per user positions. Until confirmed, (a) is an upper bound and should be labelled so |
| D2 | Per pool or per asset | (a) one row per reserve per pool; (b) the asset's total across every pool, against the one `C_max` | The depth is shared: XLM in the Fixed pool and in YieldBlox compete for the same book. Per pool rows understate the load on it |
| D3 | Two ledgers | Show both; refuse or flag when they differ by more than N ledgers | Pool and Keel reads are not the same ledger (32 to 48 apart here). The SOW says "at a stated ledger". N is a chosen constant |
| D4 | A near zero `C_max` | Show exposure and `C_max` with no ratio below a floor; or cap the displayed ratio | See finding 3 above |
| D5 | Aggregate or per position | Whether `C_max` is the size of one position or the capacity of the market for the whole asset | The methodology does not say. `D_sell` is the entire sell side of the book, so I read `C_max` as an aggregate capacity, which is what makes comparing a pool's total supply to it meaningful. If it is per position, the ratio overstates and the rule needs another form |
| D6 | The stated caveats | Which of "chosen, not calibrated", the unreachable manipulation term, and limitations 3 and 4 appear beside every figure | Methodology section 1 already requires the first. The others are what keep a ratio like 917 from being read as a measurement of risk |

## 5. My view, which Al can overrule

**Option A as the headline, with both terms shown beside it.** The reasons: it has a
threshold the methodology already supplies, it adds no new chosen constant, it is the
methodology's own `C_max` and so one definition is used everywhere, and B's two ratios
cost nothing to show next to it because the API returns both terms already.
**D2(b)** (per asset, summed across pools) as the headline with per pool rows below it,
because the depth is shared. **D1(a)** labelled as an upper bound until D1 is confirmed.
**D4:** show no ratio when `C_max` is below a floor and say why.

**What speaks against A:** it hides which constant produced the verdict (one number
that mixes `h` and `m`), and a headline like 917 invites the reading "the pool is 917
times over", which limitations 3 and 4 do not support. If that risk matters more than
having one number, B with two stated thresholds is the safer presentation.

I have not tested either option against the YieldBlox exploit. The census is of
November, and I have not checked whether the pool's February 2026 reserve balances are
recorded elsewhere in `docs/evidences/` (`2026-08-25-oracle-and-pool-config.md` and
`2026-08-31-ustry-reserve-config-history.md` are the likely places). A rule that would
not have flagged the February position is not a rule worth keeping, so that test should
come before either option is adopted.

## 6. What happens after the decision

1. Al chooses A or B, and D1 to D6, and writes the definition in `docs/methodology/`.
2. Where the comparison is computed matters. If it goes in `internal/domain` (YELLOW),
   the ordering rule in `CLAUDE.md` applies: a function may only be written after its
   expected values exist in `testdata/fixtures`, which Al computes by hand first.
3. Claude then implements the endpoint and the OpenAPI examples (Week 2), bumping the
   contract under DEC-003.

| Decision | Al's choice |
|---|---|
| Option (A, B, or another) | A as the verdict, B as detail. The headline verdict is based on `R_A = exposure_USDC / C_max` with threshold 1, and always shows the binding term: liquidation (h = 0.5) or manipulation (m = 0.25); when the manipulation term is unreachable, liquidation is the binding term. `R_liq` and `R_man` are shown in a "Detail" view as information only. They have no thresholds, and no new threshold constant is introduced |
| D1 exposure | Total supplied (the reserve's `b_supply` converted to USDC), labelled "upper bound" |
| D2 per pool or per asset | Per asset is the headline: exposure is summed across all pools holding the asset and compared against that asset's single `C_max`. Per-pool rows appear below as a breakdown only, never as a verdict |
| D3 ledger gap rule | Show both ledger numbers (the pool read and the Keel read) and the gap between them. No threshold N, no refusal, no flag |
| D4 near zero `C_max` | Four categorical verdicts. The verdict is never blank and there is no floor. Evaluated in this order, first match wins: (1) exposure = 0 gives `NO EXPOSURE`, whatever `C_max` is (including absent), and `C_max` is still shown beside it; (2) `C_max` absent (nil) gives `UNKNOWN`, never `EXCEEDS`, never treated as 0; (3) `C_max` = 0 gives `EXCEEDS (C_max = 0)`, no ratio; (4) `R_A` > 1 gives `EXCEEDS`, `R_A` <= 1 gives `WITHIN`, with the boundary inclusive (`R_A` exactly 1 is `WITHIN`, because `C_max` is the maximum safe amount). A very large `R_A` is still shown, because it is correct. In the Detail view, a ratio whose denominator is 0 is absent and shown categorically (a manipulation cost of 0 with `reachable: true` is shown as "can be moved for free"). The "below a floor" wording is rejected: a floor would be a new chosen constant. Hiding zero-exposure rows was considered and rejected: an empty reserve can receive deposits, so its `C_max` is still informative |
| D5 aggregate or per position | `C_max` is the aggregate capacity of the whole market for the asset, not a per-position limit. `08-collateral.md` does not state this yet; Al will add it |
| D6 caveats shown | Three caveats, always visible beside the headline, never only in Detail: (1) "chosen, not calibrated" (already required by the methodology); (2) when the manipulation term is unreachable, a statement that the verdict comes from the liquidation term only; (3) limitations 3 and 4 of `11-limitations.md`: path payments and centralised exchange liquidity are not counted, so the ratio may overstate the risk |
