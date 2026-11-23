# SOW 2 Memo 02: the exposure comparison rule, tested against February 2026

**Status:** DRAFT, for Al's decision. It supersedes memo 01 on one point (section 5, D4)
and adds the test memo 01 said was missing.
**Decisions recorded 23 November 2026** (Al, in discussion; see the last table). One item
is still open: the verdict when exposure cannot be converted to USDC (for example, no mid
price because `priceSource` is "none").
**Date:** 23 November 2026
**Applies to:** `Docs/Keel SOW 2 Instawards Statement of Work.docx`, Deliverable 1, the
exposure comparison rule (OPEN).
**This memo defines no rule.** `docs/methodology/` is RED. Nothing below is a fixture.
Every figure is either quoted from a file that already exists (with its path) or is
labelled as an estimate with its inputs.

## 1. What the evidence check found

I looked for the YieldBlox pool's USTRY balances at the incident in `docs/evidences/`
and `docs/report/`. **That search was too narrow and the first version of this memo
drew a wrong conclusion from it:** the attacker's collateral size is recorded, in
`docs/methodology/10-validation.md` and `docs/decisions/DEC-001-ustry-identity.md`, as a
secondary source figure. The row below is corrected.

| Needed for the test | In the repository? | Where / why not |
|---|---|---|
| The pool's total USTRY supplied at ledger 61340262 | **No** | Not recorded. The 4 November census is of November, and by then USTRY collateral was disabled and the position gone (36.68 USTRY supplied today) |
| The attacker's USTRY collateral size | **Secondary sources only, and they disagree** | About **149,876** USTRY (BlockSec; `10-validation.md` line 377, `DEC-001` line 71) or **153,003** (13,003 then a further 140,000; `DEC-001` lines 71 and 103). DEC-001 grades it "Medium, sources disagree. Verify on-chain", and it has not been verified on chain. The on-chain amounts that are recorded are the **borrows**: 61,249,278.3064502 XLM (`2026-08-31-ustry-reserve-config-history.md` section 4) and, from secondary sources, 1,000,196.70 USDC taken first (`10-validation.md` line 366, `DEC-001` lines 69 and 83) |
| USTRY `c_factor` in February | **No** | Four routes tried and failed (same file, section 5). The sign is known (above zero), the value is not. A secondary estimate of 0.95 to 0.98 exists (`2026-08-25-oracle-and-pool-config.md` section 6, marked "ESTIMATE ONLY") |
| Keel's USTRY figures before and at the attack | **Yes** | The engine serves ledgers 61340172, 61340262 and 61340263 (DEC-023), and the daily order book series covers all of February |

So the test cannot be run on a position verified on chain. It can be run the other way
round: **for each date, what exposure would the rule have flagged?** That needs only
Keel's own figures, which exist. A third part (section 4) then asks where the actual
position falls, using the two recorded secondary figures and an independent estimate.

The route that would close the gap is the one the evidence file already names: a Hubble
query for the pool's `ResData` for USTRY at ledger 61340172 and for the attacker's
position (`2026-08-31-ustry-reserve-config-history.md` section 6, item 1). It would settle
which of the two recorded figures is right. Hubble is deferred by DEC-002; this is a
concrete second use for it, not a decision to undefer it. Al decided on 23 November 2026
not to wait for it.

## 2. What exposure would each option have flagged

`C_max` is the engine's own, with the pool where the engine used one.

| Ledger | Closed (UTC) | Band | `C_max` | Liquidation term | Manipulation term |
|---|---|---|---:|---:|---:|
| 61340172 | 2026-02-22 00:01:24 | LOW | **56,869.91** | 111,631.65 | 56,869.91 |
| 61340262 | 2026-02-22 00:10:15 | CRITICAL | **0** | 0.418 | **0** (reachable) |
| 61340263 | 2026-02-22 00:10:21 | CRITICAL | **0** | 0.418 | **0** (reachable) |

Source: `GET /v1/asset/USTRY:GCRYUGD5.../depth?ledger={L}`, 23 November 2026. The first two
rows closed 8 minutes 51 seconds apart (00:01:24 to 00:10:15), which this memo calls
"about nine minutes".

Across the 28 daily samples of February the order book only `C_max` (no pool, so a
lower bound on the engine's) stays between **53,189.94 and 57,341.12**
(`USTRY...-bookseries-2026-02-01_2026-03-01-cap400-repaired.csv`, `depth_sell_0.1 × 0.5`
against `mc_cost_0.5 × 0.25`, the manipulation term binding on every ordinary day).

**What that means for either option.**
- **At the attack ledger both flag almost any exposure.** Option A flags any exposure
  above zero, because `C_max` is 0. Option B, with a threshold of 1, flags above $0.836
  on the liquidation side (`D_sell(10%)` is 0.836) and above zero on the manipulation
  side (the cost is 0).
- **About nine minutes earlier A flags any exposure above $56,870.** B, with a threshold of 1 on
  the raw figures, flags above $223,263 (liquidation) or $227,480 (manipulation). The gap
  between those is the factor `h` and `m` apply. Section 4 shows why it matters.

## 3. The finding that overturns memo 01's D4

Memo 01 proposed, for a near zero `C_max`, "show no ratio below a floor and say why".
**That would have blanked the exploit ledger.** At 61340262 `C_max` is exactly 0: the
ratio is a division by zero, and any floor rule that hides ratios when `C_max` is small
hides precisely the reading the product exists to show.

The corrected requirement: **when `C_max` is zero or below a floor and exposure is above
it, the verdict is categorical and loud**, for example `EXCEEDS (C_max = 0)`. A ratio is
shown only when `C_max` is large enough for it to be meaningful, and the verdict never
disappears with it. The same applies to Option B's manipulation term, where a cost of 0
means "the exposure can be moved for free" and is not a ratio at all.

## 4. Where the actual position falls (secondary sources and an estimate, not a finding)

**Do not quote this as a result.** Nothing in it is verified on chain.

**Corrected on 23 November 2026, after the first version of this memo.** That version
estimated the position from the XLM borrow alone and said its size was not recorded. It
was wrong in three ways. (a) The size is recorded, in two secondary figures. (b) The
estimate left out the 1,000,196.70 USDC borrow that DEC-001 and `10-validation.md` record
as taken before the XLM borrow. (c) It priced XLM at 0.179, which the evidence file itself
says is not a reading, while `10-validation.md` records a traceable one: 0.1612003 USDC per
XLM, from operation 263452928864530433 at 2026-02-21 23:36:28 UTC. The consequence of
getting (c) wrong shows in the consistency check below.

**Route 1, recorded figures.** About 149,876 USTRY (BlockSec) or 153,003 USTRY
(13,003 then 140,000), sources in section 1. They disagree by 2 percent.

**Route 2, solving the health factor for the collateral.** The inputs:

| Input | Value | Source |
|---|---|---|
| XLM borrow | 61,249,278.3064502 XLM | evidence `2026-08-31` section 4 (exact) |
| USDC borrow | 1,000,196.70 USDC | `10-validation.md` line 366 and `DEC-001` (secondary), taken first |
| XLM price | 0.1612003 (traced) | `10-validation.md` lines 361 and 376, op 263452928864530433. The first version's 0.179 is kept below as a sensitivity |
| Health factor after the borrow | 1.0985 | Blockaid, as recorded in evidence `2026-08-25` section 6 (secondary) |
| XLM `l_factor` | 0.75 | read today, candidate February value (evidence `2026-08-25` section 4) |
| USDC `l_factor` | 0.95 | the same table, same caveat |
| USTRY `c_factor` | 0.95 to 0.98 | estimate only (same section 6) |
| Prices | 106.7372828 poisoned; 1.057903 true | report section 2; API at ledger 61340172 |

Blend's health factor is collateral value times `c_factor`, over liability value divided
by `l_factor`, summed over every liability. Solving for the collateral and valuing it at
the true price, and comparing with the two recorded figures valued the same way. Every
row is at ledger 61340172, where `C_max` is $56,869.91 and the raw depth and manipulation
cost are $223,263.31 and $227,479.65:

| Route | USTRY | Value at 1.057903 | `R_A` | `R_liq` raw | `R_man` raw |
|---|---:|---:|---:|---:|---:|
| Recorded, BlockSec | 149,876.10 | $158,554 | 2.79 | 0.71 | 0.70 |
| Recorded, 13,003 + 140,000 | 153,003 | $161,862 | 2.85 | 0.72 | 0.71 |
| Health factor, traced price, both legs, `c` 0.95 | 154,021 | $162,939 | 2.87 | 0.73 | 0.72 |
| Health factor, traced price, both legs, `c` 0.98 | 149,306 | $157,951 | 2.78 | 0.71 | 0.69 |
| Sensitivity: price 0.179, both legs, `c` 0.98 to 0.95 | 164,571 to 169,768 | $174,101 to $179,599 | 3.06 to 3.16 | 0.78 to 0.80 | 0.77 to 0.79 |
| Sensitivity: first version (0.179, XLM leg only), `c` 0.98 to 0.95 | 153,515 to 158,363 | $162,404 to $167,532 | 2.86 to 2.95 | 0.73 to 0.75 | 0.71 to 0.74 |
| Sensitivity: traced price, XLM leg only, `c` 0.98 to 0.95 | 138,249 to 142,615 | $146,255 to $150,873 | 2.57 to 2.65 | 0.66 to 0.68 | 0.64 to 0.66 |

**A consistency check that separates the input sets.** If the recorded token figures are
right, the health factor implies a `c_factor`. With the traced price and both legs it is
**0.976** (149,876 USTRY) and **0.956** (153,003 USTRY), inside the 0.95 to 0.98 estimate.
With the first version's inputs (0.179, no USDC leg) the 149,876 figure implies **1.004**,
a collateral factor above 1, which cannot be right. I have not checked whether the pool
contract forbids a value above 1. So the traced price with both legs is the input set the
rest of the record supports, and the first version's was not.

**What the table says.** Across all seven rows `R_A` lies between **2.57 and 3.16** and
both raw ratios stay at or below **0.80**. No input set tried changes the qualitative result.
Nothing here is verified on chain, and the three routes are not independent of each
other: the health factor itself is a secondary figure.

**What this says, if the inputs hold.** About nine minutes before the manipulation,
Option A would already have said the position was roughly three times the safe size,
while Option B read against the raw figures with a threshold of 1 would have said it was
inside them. B only catches up if its thresholds are set below 1, and those would be new
chosen constants standing in for `h` and `m`, which is the thing A already carries.

**Why this is a lower bound for a reserve level rule.** The comparison would use the
reserve's whole USTRY supply, and the attacker's position was part of it, so the reserve
level ratio is at least the figure above, not less.

**What it does not say.** That A would have been right to flag on ordinary days. A pool
holding more than about $57,000 of USTRY on a normal day is also over `C_max`, so A
flags it too, and I cannot tell from the repository how many such days there would have
been or whether that is a true or a false alarm. That needs the pool's USTRY supply over
February, which is the Hubble query in section 1.

## 5. Revised view (Al can overrule)

Unchanged: **Option A as the headline**, both terms beside it, **per asset summed across
pools (D2b)**, **exposure as total supplied labelled an upper bound (D1a)**.
Changed: **D4 is a categorical verdict, never a blank.** And the case for A is stronger
than in memo 01, because the one real position we can reason about is flagged by A and
passed by B at a threshold of 1, under every input set tried in section 4.

What still speaks against A, and is not answered by this test: a headline such as 917 for
XLM (memo 01, section 3) invites a reading the methodology's limitations 3 and 4 do not
support, and the February result depends on secondary sources and an estimate, not on a
position verified on chain. If Al wants the rule adopted on verified evidence, the Hubble
query comes first. (Al decided on 23 November 2026 not to wait for it; section 7.)

## 6. A discrepancy found on the way

`docs/report/blend-february-2026.md` section 2 states that the position "was then used as
collateral to borrow about $61 million in XLM". The recorded on-chain fact is **61.25
million XLM**, about $10.97 million at the price the evidence file names as approximate,
and the SOW itself gives $10.97 million as the pool's loss. The evidence file warned about this exact
confusion (`2026-08-31` section 4: "Whoever revisits that ratio should quote
61,249,278.3064502 XLM at a named price and ledger"). The report is the client facing
document and the number is wrong by a factor of about five and a half, so it should be
corrected, which is Al's call because the report states what a number means. I have not
edited it. `docs/context/Keel_PRD.md` (RED) is cited there as the source of the phrase.

**Note added after Al's decision, about the price the corrected sentence rests on.** Al
decided on 23 November 2026 to correct the report to 61,249,278.3064502 XLM, about
$10.97 million at the approximate price in the evidence file, and the report now says so.
Two other places in the repository reach a similar total by a different route, and a
reader comparing them will see three numbers:

| Basis | Total |
|---|---:|
| XLM leg alone at 0.179 (the evidence file's approximate price, no reading taken) | about $10,963,621 |
| XLM leg alone at 0.1612003 (traced to op 263452928864530433) | $9,873,402 |
| XLM leg at 0.1612003 plus the 1,000,196.70 USDC leg (`10-validation.md` line 376, `DEC-001` line 284) | $10,873,599 |

The corrected sentence uses the first row. The decision stands as Al recorded it; this
note only records that the second and third rows exist, in case Al prefers the traced
price. It also bears on section 4: the position estimate there now uses the traced price
and both legs, because that is the input set the rest of the record supports.

## 7. Decisions for Al

| Decision | Memo 01 view | This memo |
|---|---|---|
| Option | A | A, stronger case (section 4) |
| D1 exposure | total supplied, labelled upper bound | unchanged |
| D2 per pool or per asset | per asset summed, pool rows below | unchanged |
| D3 two ledgers | show both; flag above N ledgers | unchanged, N is Al's |
| D4 near zero `C_max` | no ratio below a floor | **replaced: categorical verdict, never blank** |
| D5 aggregate or per position | read as aggregate | unchanged; still not stated in the methodology |
| D6 caveats shown | the methodology's own plus limitations 3 and 4 | unchanged |
| Whether to run the Hubble query before adopting | not raised | **new: yes or no** |
| Whether to correct the report's "$61 million" | not raised | **new, Al's call** |

| Decision | Al's choice |
|---|---|
| Option (A, B, or another) | A as the verdict, B as detail. The headline verdict is based on `R_A = exposure_USDC / C_max` with threshold 1, and always shows the binding term: liquidation (h = 0.5) or manipulation (m = 0.25); when the manipulation term is unreachable, liquidation is the binding term. `R_liq` and `R_man` are shown in a "Detail" view as information only. They have no thresholds, and no new threshold constant is introduced |
| D1 | Total supplied (the reserve's `b_supply` converted to USDC), labelled "upper bound" |
| D2 | Per asset is the headline: exposure is summed across all pools holding the asset and compared against that asset's single `C_max`. Per-pool rows appear below as a breakdown only, never as a verdict |
| D3 (and N) | Show both ledger numbers (the pool read and the Keel read) and the gap between them. No N: no threshold, no refusal, no flag |
| D4 (categorical verdict wording) | Four categorical verdicts. The verdict is never blank and there is no floor. Evaluated in this order, first match wins: (1) exposure = 0 gives `NO EXPOSURE`, whatever `C_max` is (including absent), and `C_max` is still shown beside it, so a `C_max` of 0 stays visible; (2) `C_max` absent (nil) gives `UNKNOWN`, never `EXCEEDS`, never treated as 0; (3) `C_max` = 0 gives `EXCEEDS (C_max = 0)`, no ratio; (4) `R_A` > 1 gives `EXCEEDS`, `R_A` <= 1 gives `WITHIN`, with the boundary inclusive (`R_A` exactly 1 is `WITHIN`, because `C_max` is the maximum safe amount). A very large `R_A` (for example USDx, about 161,000,000) is still shown, because it is correct. In the Detail view, a ratio whose denominator is 0 is absent and shown categorically (a manipulation cost of 0 with `reachable: true` is shown as "can be moved for free", not as a ratio). This memo's "below a floor" wording is rejected: a floor would be a new chosen constant. Hiding zero-exposure rows was considered and rejected: an empty reserve can receive deposits, so its `C_max` is still informative |
| D5 | `C_max` is the aggregate capacity of the whole market for the asset, not a per-position limit. `08-collateral.md` does not state this yet; Al will add it |
| D6 | Three caveats, always visible beside the headline, never only in Detail: (1) "chosen, not calibrated" (already required by the methodology); (2) when the manipulation term is unreachable, a statement that the verdict comes from the liquidation term only; (3) limitations 3 and 4 of `11-limitations.md`: path payments and centralised exchange liquidity are not counted, so the ratio may overstate the risk |
| Hubble query before adopting | No. The rule is adopted now. The February 2026 result in section 4 stays labelled as an estimate. The Hubble query (section 1) is a follow-up item; using it would need its own decision against DEC-002, which is not made here |
| Correct the report | Yes. The recorded fact is 61,249,278.3064502 XLM, about $10.97 million at the approximate price named in `2026-08-31-ustry-reserve-config-history.md` |

## 8. Reproduce

```
curl "https://api.keels.app/v1/asset/USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC/depth?ledger=61340172"
curl "https://api.keels.app/v1/asset/USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC/depth?ledger=61340262"
```

and for the order book series, `depth_sell_0.1 × 0.5` and `mc_cost_0.5 × 0.25` from
`docs/evidences/USTRY.GCRYUGD5-USDC.GA5ZSEJY-bookseries-2026-02-01_2026-03-01-cap400-repaired.csv`.
The arithmetic of section 4 is the health factor identity above with the inputs in its
table; none of it is stored in the repository as a fixture.
