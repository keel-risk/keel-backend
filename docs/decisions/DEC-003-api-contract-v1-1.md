# Keel: API Contract Changes, v1.1.0 then v1.2.0

**Decision:** The API contract moved to 1.1.0 to carry methodology v1.0.1, then to
**1.2.0** to carry v1.0.2-draft and to become handoff-ready for the frontend.
**Status:** NOT FROZEN, but no longer blocking a frontend. Three of the four freeze
conditions in section 7 are met; the fourth needs the frontend builder. The
`criticalDelta` question this document carried as open was SETTLED at 0.5, the value
this contract already used, so no contract change followed. See section 8.6 and its
dated note. See sections 7 and 8.
**Source of the changes:** the pre-development memo, sections 1 and 2, then the audit
findings P1-6 through P1-13 and P1-28 through P1-31. Neither source document is in
the repository; both lived in `docs/internal/`, which is gitignored under DEC-004 as
of 25 August 2026. The finding ids are reproducible from
`bash scripts/audit-verification.sh`; the memo is Al's local copy, and the citations
to it below are kept as provenance rather than as links.
**Affected files:** `docs/api/keel-openapi.yaml`, `docs/api/mocks/`,
`internal/domain/types.go`

> **Note on section 4.** It is left as written, including its claim that
> `MC(delta=1)` is `reachable: true`, which is wrong. Section 8 records the
> correction rather than editing the history of this document. Findings P1-26 and
> P1-27.

---

## 1. Why a minor version and not a patch

Three of these changes break compatibility for a consumer who has already written
code:

| Change | Why it breaks |
|---|---|
| `Asset.type` becomes required | A consumer validating the Asset object strictly will reject both old and new responses until their schema is updated |
| The `manipulationCost` ladder goes from 2 entries to 4 | Code reading `manipulationCost[1]` as delta 1.0 stays correct, but code assuming the array has length 2 becomes wrong |
| `cost` must now be read together with `reachable` | Old code displaying `cost` on its own now displays a misleading number in the `reachable: false` case. This is silent damage, not damage that raises an error |

The third is the most dangerous, because nothing fails. Old code keeps running and
keeps displaying a number. Only the meaning of the number is wrong. This change
therefore has to be communicated to the frontend builder explicitly; a changelog is
not enough.

There is no production consumer yet, so the cost of breaking is zero now and will
not be zero once it is frozen.

---

## 2. The changes and their reasons

### 2.1 `Asset.type` becomes required

Values: `native`, `credit_alphanum4`, `credit_alphanum12`.

The asset type is sent explicitly rather than inferred from the length of `code`. A
code of four characters or fewer may be issued as `credit_alphanum12`, and Horizon
reports it as issued. A consumer guessing from code length will construct an asset
identity different from the asset Keel actually measured.

**The rejected alternative:** letting consumers guess and simply documenting the
rule. Rejected because the rule is not always true, and the error only surfaces on
rare assets, which is precisely the class of asset Keel exists for.

### 2.2 The `manipulationCost` ladder becomes 0.5, 1, 10, 100

Each entry now carries `targetPrice` and `reachable` alongside `cost`.

The large rungs were added because an asset with a broken book is invisible to the
small rungs. On the USTRY fixture the only ask sits far above `P0 x 1.5`, so the 0.5
rung touches no liquidity at all while the rung at 1 absorbs the entire book.
Without the rungs at 10 and 100 it would not be visible that there is nothing above
that at all.

`targetPrice` is sent rather than left for the consumer to recompute, because
`midPrice` on a broken-book asset cannot be trusted as a multiplication base on the
client side. Sending it makes every rung of the ladder readable on its own.

### 2.3 `reachable` and `maxReachablePrice`

This is the core of the change. `cost: "0"` has two opposite meanings:

| cost | reachable | meaning |
|---|---|---|
| 0 | true | the target price can be reached at no cost |
| 0 | false | there is no liquidity at all in that range |

Without that distinction Keel's output is ambiguous on precisely the most dangerous
assets. `maxReachablePrice` completes it by stating the upper bound on price
movement through the book, so a consumer can check for themselves that every
`targetPrice` above that value really is `reachable: false`.

**The rejected alternative:** sending `cost: null` for the unreachable case.
Rejected because it discards information. On the delta 10 rung of the historical
example, the cost of 2210.4400000 is still meaningful: it is the cost of exhausting
every ask. What is lost is not the cost, it is the reaching of the target.

`maxReachablePrice` is null in two different situations: there is no ask at all, or
all the liquidity is in an AMM. A constant product curve has no upper price bound,
so there is no maximum to report. The two are deliberately not distinguished by
value, because `priceSource` already distinguishes them.

### 2.4 `spreadPct` and the `SPREAD_EXTREME` flag

`spreadPct = (best_ask - best_bid) / midPrice`, reported as a number rather than
only as a triggered status.

**A difference from the methodology, needs Al's approval.**
The pre-development memo, section 1.2, writes the `SpreadExtremePct`
default as 0.20, a fraction. The API contract uses a percent scale:
`spreadExtremePct: '20.0'`, and `spreadPct: '196.0777141'` for a spread of 196
percent.

The reason is internal consistency. Every existing field in this API whose name ends
in `Pct` is on a percent scale: `holderTop1Pct: '11.4200000'`, `tradesExcludedPct:
'2.1000000'`, `manipulationRatioLowPct: '1.0'`. One fractional field among percent
fields is a trap somebody will certainly walk into.

The consequence is that the internal variable name and the API value are on
different scales, and the conversion has to happen in one obvious place in the API
layer. If Al prefers fractions, then every other `Pct` field has to change too, not
only this one.

`spreadPct` is null when either side of the book is empty or when `priceSource` is
not `book`. Spread is undefined without two sides of a book.

### 2.5 `oracleResistance`

The methodology writes it as `MC(critical) + genuine volume in the oracle window`.
It is expressed here as an object with five required fields: `criticalDelta`,
`manipulationCost`, `reachable`, `genuineVolume`, `windowSeconds`, plus a `ratio`
that may be null.

**The rejected alternative:** a single scalar quotient. Rejected because a ratio
hides two states that have to be visible. First, a `genuineVolume` of zero makes the
ratio undefined, and an asset with no trading at all inside the oracle window is an
important finding, not missing data. Second, a ratio computed from a
`manipulationCost` whose `reachable` is false is a meaningless number. In object
form both states are readable and `ratio` is simply set to null.

`windowSeconds` is repeated inside the object even though it is also at
`/methodology`, so that an asset response can be read and archived without calling
another endpoint.

`criticalDelta` defaults to 0.5 and is always equal to one of the `delta` values in
`manipulationCost`.

### 2.6 `dataSource` accepts `trades-implied`

Used when the orderbook state at the requested ledger is unavailable and the price
and liquidity were reconstructed from trades that actually executed.

This value applies to `AssetRisk` and to `HistoryResponse` alike, through one shared
`DataSource` schema. They are unified because it is the historical path that most
often lacks a snapshot, and that is exactly the path the Blend case study uses.

A trade proves the liquidity that was used, not the liquidity that was available.
Depth from `trades-implied` is a lower bound and must carry a warning. The frontend
must not display it as equivalent to a `horizon` result.

The `assetBrokenBook` example uses this value, because the USTRY/USDC book at ledger
61340263 really was derived from on-chain operations rather than from an orderbook
snapshot. So this new value has one real example, not merely an enum entry.

### 2.7 `/methodology` gains two thresholds

`spreadExtremePct: '20.0'` and `oracleWindowSeconds: 300`.

`thresholds` remains `additionalProperties: true`. Consumers are required to read by
key name rather than by position, so adding the next threshold breaks nobody.

`oracleWindowSeconds` is Keel's assumption, not a reading from any oracle. Every
oracle has its own window. The value is reported so that a consumer can substitute
the window their oracle actually uses.

---

## 3. The `assetBrokenBook` example

Added as `components.examples.AssetBrokenBook`, wired to
`GET /asset/{assetId}/depth` under the key `bukuRusak`.

This is the third state the frontend has to distinguish, alongside a healthy asset
and an asset with no price. USTRY/USDC moments before ledger 61340263 held exactly
one ask at 106.7372828 and exactly one bid at 1.0570000. The midpoint is 53.8971414
for an asset worth about 1.06. A spread of 196 percent. HTTP 200, not an error, and
not a normal condition.

What the display has to do, already written into the example's `description`:

1. Do not show `midPrice` as a price without a marker.
2. Damp down the 2/5/10 percent depth ladder. All three are derived from a
   `midPrice` that no longer means anything, and they are reported only because the
   SOW promised them.
3. Promote the manipulation rungs at delta 10 and 100 along with
   `maxReachablePrice`.
4. Distinguish `cost: "0"` with `reachable: false` from `cost: "0"` with
   `reachable: true`.

**This example is incomplete and that is deliberate.** See section 4.

---

## 4. The numbers deliberately left blank

The pre-development memo, section 3, requires the golden fixture table
to be filled in by hand before a single line of implementation is written, and it
states the reason: a table filled in after the code exists merely confirms whatever
that code did.

The same reason applies to the API examples. Deriving `depth`, `cost`, `reachable`,
and `maxReachablePrice` here would be handing over the answers to the worksheet, and
that safeguard on the methodology would be gone.

What is filled in, because it is already written in the methodology document:

| Field | Value | Origin |
|---|---|---|
| `midPrice` | `53.8971414` | section 1.2 |
| `spreadPct` | `196.0777141` | (106.7372828 - 1.057) / 53.8971414 x 100, the 196 percent figure is named in section 2 |
| `targetPrice` for the whole ladder | 80.8457121, 107.7942828, 592.8685554, 5443.6112814 | `midPrice x (1 + delta)`, the formula and one worked example are given in section 3 |
| `MC(delta=1)` cost and reachable | `130.0627093`, `true` | the example already worked through in section 3 |
| `flags` | `[SPREAD_EXTREME]` | certain to trigger at a spread of 196 percent |
| `band` | `HIGH` | the consequence of SPREAD_EXTREME per section 1.2 |

Awaiting session 1, marked `TODO-FIXTURE` or `reachable: null`: all of `depth`,
`cost` at delta 0.5, 10, and 100, `reachable` on those three, `maxReachablePrice`,
the contents of `oracleResistance`, `maxSafeCollateral`, and the holder metrics.

The `flags` and `band` in that example are a lower bound. Other flags will most
likely also fire once the fixture is filled in, and the band may rise to CRITICAL.

The `TODO-FIXTURE` marker violates the `Decimal` schema pattern, and
`reachable: null` violates the boolean type. That is deliberate: an OpenAPI
validator will reject the file until those markers are replaced, so the contract
cannot be frozen by accident.

---

## 5. What is not changing, and why

| Not changed | Reason |
|---|---|
| `AssetSummary` does not gain `spreadPct` | Not requested in section 2. The list page already receives `SPREAD_EXTREME` through `flags`, which is enough to mark the row. See the open question in section 6 |
| `HistoryPoint.manipulationCost50Pct` stays a single rung | A four rung time series inflates the response payload with no concrete request from the dashboard |
| The depth ladder stays 2/5/10 percent | Promised in the SOW. Methodology section 1.4 already states this ladder is not an oracle safety metric, and that is now written into the API description |
| `Band` remains the worst triggered flag, not a weighting | Out of scope for this change |

---

## 6. Open questions for the frontend builder

**How an answer is recorded.** Each question below carries an `Answered:` line. An
answer is only complete when that line names the date and what changed, even when
the answer is "no change needed". An answer that leaves no trace is
indistinguishable from a question that was never asked, and
`scripts/audit-verification.sh` checks these lines mechanically rather than trusting
anyone's memory.

1. Does the list page need `spreadPct` on `AssetSummary`, or is the
   `SPREAD_EXTREME` flag enough to mark the row?
   **Answered:** 24 November 2026, by Al: the flag is enough. `AssetSummary` does not gain
   `spreadPct`, and the contract does not change.
2. `criticalDelta` is pinned to one value for every asset. Does the dashboard need
   to choose its own critical delta through a query parameter?
   **Answered:** 24 November 2026, by Al: no. There is no query parameter for
   `criticalDelta`, and the contract does not change. The frontend reads the value from the
   response. Note, kept as written and OBSOLETE: "this question is now entangled with the
   open methodology question in section 8: the value itself is disputed, not only whether
   it is selectable". The methodology question was closed on 25 August 2026, when
   `criticalDelta` was settled at 0.5 (section 8.6, "Settled 25 August 2026"), so the value
   is no longer disputed.
3. There is no example response with `oracleResistance.ratio` below 1, which is the
   most dangerous state, because no sample asset has both non-zero genuine volume
   inside a 900 second window and a low manipulation cost. Do we need a purpose
   built synthetic example to design that display, or do we wait for real data?
   **Answered:** 24 November 2026, by Al: no example in the contract, which keeps section 4's
   refusal to invent numbers. The display is designed from a local fixture in
   `keel-frontend` that is marked SYNTHETIC in its file name and in its content. Corrected
   the same day: this question said "300 second window" and the contract has used 900 since
   1.4.5.
4. What kind of distinguishing display does `dataSource: trades-implied` need? Its
   depth is a lower bound, not a measurement.
   **Answered:** 24 November 2026, by Al: already handled in the frontend, and the contract
   does not change. `dataSource` and `warnings` carry what a consumer needs. Whether the
   badge reads clearly on screen is checked by Al in the frontend.
5. `asset-list-mixed.json` holds three rows and all three are
   `bandConfidence: full`. The `partial` case is real on that endpoint. Do you want
   a dedicated list example with a partial row, or is the detail example enough to
   design from?
   **Answered:** 24 November 2026, by Al: yes, a list example with a partial row. Contract
   1.10.1 adds a fourth row to `AssetListMixed`, taken field by field from
   `AssetBrokenBook`. Example only: no schema and no generated type moved.

---

## 7. Freeze conditions

- [x] The golden fixture table in section 3 is filled in by hand and saved as
      `testdata/fixtures/ustry_pre_exploit.md` with a reason for every number.
      Done, and independently recomputed in 60 digit decimal arithmetic.
- [x] Every `TODO-FIXTURE` marker and `reachable: null` in `AssetBrokenBook` is
      replaced with fixture numbers, and `flags` and `band` are completed. Done.
- [x] The scale of `spreadPct` is agreed: PERCENT, matching every other field
      whose name ends in `Pct`. Recorded in `docs/methodology/README.md` section 2.
- [ ] The questions in section 6 are answered by the frontend builder. **This is
      the only remaining condition, and it is not something this repository can
      close on its own.**

Each of these is checked mechanically by `scripts/audit-verification.sh`, in the
section headed "DEC-003 freeze conditions". The checklist above is a summary of
those checks and not a substitute for them: a tick typed by hand is a claim, and a
passing check is evidence.

`MethodologyVersion` in the implementation is already `1.0.2-draft`, and every
example response now says the same. Before this pass the contract advertised
methodology 1.0.1 in most examples and 1.0.2-draft in one, while the code produced
1.0.2-draft, so it claimed a version nothing produced.

---

## 8. What v1.2.0 changed, 20 August 2026

Everything in this section closes a finding from the repository audit.

### 8.1 Three fields the code had and the contract did not

`costToMaxReachablePrice`, `unevaluatedFlags`, and `bandConfidence` are now in
`AssetRisk`, all three required, and present in all five example responses.
Findings P1-8 through P1-12.

`bandConfidence` also goes on `AssetSummary`, which section 5 of this document had
previously decided against for `spreadPct`. The reasoning differs: the list page is
where a band is read fastest and with the least context, and
`09-flags-and-bands.md` section 2 states the dashboard is *required* to display
confidence. A row reading `LOW` with no confidence marker is the exact display the
methodology forbids. `spreadPct` stays off the summary, because the
`SPREAD_EXTREME` flag already marks that row.

`costToMaxReachablePrice` carries one note the fixture forced: because the sum runs
over asks strictly below the maximum, a book whose only ask *is* the maximum yields
zero by construction, for any asset. A zero there is a statement about the shape of
the book, not a discovery about the asset. That is now written into the field
description so nobody reads the USTRY zero as unique to USTRY.

### 8.2 `oracleResistance` resolved in favor of the contract

`internal/domain/types.go` held it as a single `*decimal.Decimal` while this
document defined an object. The code now carries a `domain.OracleResistance`
struct matching the contract. Findings P1-6 and P1-7.

The contract won because it had the written reasoning and the scalar did not, and
that reasoning is still right: a ratio hides a `genuineVolume` of zero, which is a
finding rather than missing data, and it hides a `reachable: false`, which makes any
ratio meaningless.

### 8.3 Corrections to the examples

- `documentUrl` pointed at `github.com/ciganytry/keel` and at
  `docs/methodology/00-overview.md`. The org is `Keel-Official/keel-backend` and
  that file does not exist, so the link in the `/methodology` response was broken
  twice over. Findings P1-28 and P1-29.
- `assetBrokenBook.ledgerClosedAt` read `2026-02-21T23:39:00Z`. Ledger 61340263
  closed at `2026-02-22T00:10:21Z`, pinned from two directions: the golden fixture
  uses that time, and ledger 61340272 closed at 00:11:16, nine ledgers later.
  Findings P1-30 and P1-31.
- Two synthetic issuer addresses were **not valid Stellar addresses**. Both were 60
  characters instead of 56 and contained 0, 1, 8, and 9, which are not in the
  base32 alphabet, so they violated the `G[A-Z2-7]{55}` pattern this same file
  declares on `assetId`. A frontend copying one into a test would have built a path
  the API's own pattern rejects. They are replaced with addresses generated as
  proper StrKey ed25519 public keys, version byte 48 and a valid CRC16-XModem
  checksum, derived deterministically from a label so they are reproducible and
  belong to no real account.
- The methodology version in the examples was 1.0.1 in most places and 1.0.2-draft
  in one, while the implementation produces 1.0.2-draft. The contract advertised a
  version nothing produced. All examples now read 1.0.2-draft.

### 8.4 Findings from validating the file with a real tool

`npx @redocly/cli lint` had never been run against this contract. It reported five
errors and four warnings, none of them structural. Fixed:

- **`security` was absent entirely.** Keel has no authentication by design, but
  omitting the field says nothing; a client generator cannot tell "no auth" apart
  from "forgotten". The root now declares `security: []`, which is the explicit
  form.
- **`license` had a name and no identifier.** Now `identifier: MIT`.
- **`429` was declared on 2 of 5 endpoints**, although NFR-5 applies a limit of 60
  requests per minute per IP globally. A frontend polling `/health` would have met
  an undocumented 429, and `/asset/{assetId}/history` is the heaviest endpoint of
  the five. All five now declare it.

The one remaining warning is that the server URLs point at `example.com` and
`localhost`. That is accurate: there is no production host yet.

### 8.5 Generated mocks, and why they are generated

`docs/api/mocks/` now holds every example response as standalone JSON, plus a
README for the frontend. They are produced by `make api-mocks` and their freshness
is provable with `make api-mocks-check`.

Hand copied mocks were rejected as an option. A hand copy is a second home for the
same data, and every second home in this repository has drifted: section 5 of the
PRD still carries flag definitions this methodology superseded, and
`keel-bootstrap.sh` still carries a `CLAUDE.md` from before the repository was in
English. A generator plus a drift check is the only version that stays true.

### 8.6 The one methodology question still open, and it is Al's

`criticalDelta` has two values in this repository and they disagree.

| Source | Value |
|---|---|
| This contract, and every example | 0.5 |
| `08-collateral.md`, section 9 of the pre-split core file: `P_critical = 2 x P0` | 1.0 |
| `DefaultParams()` in `internal/conformance` | 1.0 |

It is not cosmetic. On the golden fixture, delta 0.5 gives `Cost 0` with
`Reachable true`, and delta 1 gives `Cost 130.06` with `Reachable false`. Since
`C_max` takes `MC(P_critical) x m` as one of its two terms, the choice changes
`C_max` itself.

**The argument for 0.5**, which is also what the contract already says: at delta 1
on this fixture the target is unreachable, so `MC` there is not a cost-to-reach at
all and using it as a term in `C_max` multiplies a meaningless number. At delta 0.5
the target is reachable at zero cost, `C_max` comes out zero, and zero is the
correct conservative answer for an asset in that state.

**Why this is not settled here.** Changing it means changing
`08-collateral.md` and raising `MethodologyVersion`. The
methodology is the paid deliverable and `internal/domain/compute.go` is the red
zone, so the value is Al's to set, not Claude's. The contract is deliberately left at 0.5 and
the disagreement is recorded rather than papered over.

Until it is settled, `docs/api/mocks/README.md` tells the frontend to read
`criticalDelta` from the response and hardcode neither value.

#### Settled 25 August 2026: 0.5, and the contract does not move

Everything above this line is left as written, because it records a disagreement that
was real when it was written. What follows is what happened to it.

Al confirmed 0.5 on 25 August, and no contract change follows, because 0.5 is what
this contract and every example already carried. The disagreement had in fact ended on
23 August: methodology 1.0.3 moved `08-collateral.md` and `DefaultParams()` to 0.5 and
said so in the document, so two of the three rows in the table above were already out
of date when they were read again. The table describes 21 August.

**The argument reproduced above does not survive, though the conclusion does.** It
says that at delta 1 the manipulation term multiplies a meaningless number. The
`Reachable` guard prevents that by construction: when the target is unreachable the
term is not evaluated at all, and `C_max` falls back to the liquidation limit with a
warning. So the cost of delta 1 is a constraint that goes missing, not a wrong number.
`08-collateral.md` was corrected on 25 August and `internal/domain/types.go`, which
carried the same claim word for word, was corrected with it.

**What this does NOT do to the freeze.** Condition 4 in section 7 is unchanged and
still open: it needs the frontend builder to answer section 6, and it never depended
on this question. The line above about `docs/api/mocks/README.md` is superseded; that
file now tells the frontend the value is settled at 0.5 and still says to read it from
the response, because a caller-configurable parameter is reported for a reason.

---

## 9. What v1.3.0 changed, 23 August 2026

Methodology 1.0.3 changed what is computed, so the contract had to follow. One
minor version, one pass, mocks regenerated.

### 9.1 Additive, so nothing breaks

| Added | Why |
|---|---|
| `poolSpotPrice`, `priceDivergencePct` | the `P0` rule now compares two sources; a consumer needs both numbers, not only the one that won |
| `PRICE_SOURCE_CONFLICT` in the flag enum | the disagreement is reported rather than hidden |
| `maxSafeCollateralLiquidation`, `maxSafeCollateralManipulation` | methodology section 9 requires both terms, not only their minimum. Finding P1-15 |
| `offers-implied` in the data source enum | handoff item 5b. An offer proves POSTED liquidity, a trade proves only CONSUMED liquidity |
| `oracleResistance.totalAttackCost` | the 1.0.3 sum, kept alongside the ratio because they answer different questions |
| `priceDivergencePct` in `/methodology` thresholds | every threshold is readable from the API |

### 9.2 One breaking change, and why it is not kept as an alias

`manipulationCost` is renamed to `manipulationCostCombined`, and
`manipulationCostOrderbookOnly` is added beside it.

A deprecated alias was considered and rejected. This repository's recurring defect
is two homes for one thing, and an alias is exactly that: two names for one field,
one of which is a lie about what it contains once the split exists. The API is not
implemented yet and the only consumer is reading mocks, so the rename costs one
message today and nothing later.

**That message is now part of freeze condition 4.** Whoever is told the five
questions in section 6 has to be told this rename in the same message, because a
frontend built against the mocks before 23 August has the old field name in it.

### 9.3 Section 8.2 reversed, then reversed back

Section 8.2 resolved `oracleResistance` in favour of the contract's object form
over the code's scalar. Methodology 1.0.3 reintroduced the scalar, which reversed
that decision without recording it, and the audit check that should have caught it
matched the exact whitespace of the old struct and went quietly green.

The object is restored, and the 1.0.3 sum lives inside it as `totalAttackCost`, so
both quantities survive and the contract does not move. The full reasoning is
handoff item 13. The short version is that a ratio has two undefined states, a
`genuineVolume` of zero and an unreachable target, and a scalar has nowhere to put
either one.

---

## 10. What v1.4.0 changed, 26 August 2026

One additive query parameter on `GET /asset/{assetId}/history`, and it exists to
repair a defect rather than to add a feature. Mocks regenerated, and their content
did not move, because the change is to the parameter list and not to any example.

### 10.1 The defect

A result is keyed by `(asset_id, ledger_seq, methodology_version, data_source)`.
The history read constrained the asset and the methodology version and ranged over
the ledger, and left `data_source` unconstrained. One ledger could therefore return
up to four rows.

The handler downsamples by keeping the last row in each time bucket. Of the four
source values, `trades-implied` sorts last alphabetically, and the query ordered by
`data_source ASC`. So for any ledger holding both a live `horizon` reading and a
`trades-implied` reconstruction, the series charted the reconstruction.

That is not a cosmetic mix. `trades-implied` is rebuilt from trades that executed,
so it proves only liquidity that was CONSUMED and is a **lower bound**, while
`horizon` is a direct reading. The endpoint was presenting the weakest number in
the range as though it were the same kind of number as the strongest. The response
even carried `dataSource` read off the last row, so the label moved with the data
instead of describing the series.

This is the same posted-against-executed distinction that
`docs/methodology/06-oracle-resilience.md` section 2 builds its argument on, and
`internal/store/CLAUDE.md` rule 4 already said the two "are not interchangeable".
Both were correct; the query did not implement them.

### 10.2 The change

| Added | Why |
|---|---|
| `source` query parameter, enum of the four data sources, default `horizon` | one series is one source. The default is the only value of the four that is a direct live reading |
| A value outside the enum is `400 INVALID_RANGE` | "no data" and "no such source" are different answers, and returning an empty series for a misspelled source hides the typo |

`dataSource` in the response body already existed and is unchanged in shape. It now
reports the source that was **asked for**, which is the source of every row,
instead of whichever row happened to sort last.

### 10.3 Why not "return every source and let the client split them"

Considered and rejected. It moves the same decision to every consumer and makes the
default behavior the wrong one, since a client that does not know to split gets the
old bug back. The dashboard would have to learn the confidence ordering of the four
values to draw one line, and that ordering is methodology, not presentation.

The narrower alternative, requiring `source` with no default, was also rejected: it
is the most internally consistent option and it breaks every existing caller of an
endpoint whose contract is already in a frontend's hands.

### 10.4 What this does not close

`internal/store/MetricsHistory` still has no way to ask for several sources at
once, deliberately. If a cross-validation view ever needs to compare two sources on
one chart, that is a new endpoint or a new parameter that names a comparison, not a
relaxation of this filter.

---

## 11. What v1.5.0 changed, 5 September 2026

Four additive fields on `AssetRisk` and one new schema, carrying Al's Q7 resolution into
the contract. DEC-015 records the decision; this section records what it did to this
document's subject.

### 11.1 The freeze was checked BEFORE the file was touched

Section 7 of this document is the gate, and the answer is that **the contract is not
frozen**: conditions 1, 2 and 3 are met, condition 4 needs the frontend builder. This pass
breaks none of them and closes none of them.

| Condition | Before | After | Why unaffected |
|---|---|---|---|
| 1. golden fixture filled in by hand | MET | MET | not touched |
| 2. no `TODO-FIXTURE`, no `reachable: null` | MET | MET | no example changed at all |
| 3. `spreadPct` scale agreed as percent | MET | MET | not touched |
| 4. section 6 answered by the frontend builder | OPEN | OPEN | this change neither depends on it nor advances it |

The contract has already moved twice with condition 4 open, at 1.3.0 and at 1.4.0, so this
is the established route and not a new one. Condition 4 is the only condition that can
close the freeze, and it is the one condition this repository cannot close on its own.

### 11.2 The change

| Added | Why |
|---|---|
| `primaryQuote` | the quote every headline figure is denominated in. Redundant with `quote` while the candidate set has one primary, and sent anyway so widening the set later does not silently change what a stored row meant |
| `pairsEvaluated`, and the `PairSummary` schema | quote, band and confidence per evaluated pair. It exists so the cheapest-path finding survives the PRD section 12 scope cut, since `?quote=` is priority C and goes first |
| `bandDrivenBy` | the quote of the pair that set `band`, which is the highest tier triggered on ANY evaluated pair |
| `xlmUsdcRate` | the rate an XLM-quoted pair was converted at before being judged against USDC thresholds, so a reader can redo the conversion |

Minor, not patch: the schema gains members. Not breaking: nothing renamed, no enum gained
a member, no example moved, and `docs/api/mocks/` is byte-identical after regeneration.

### 11.3 All four are OPTIONAL, and section 8.1 is the contrast

Section 8.1 added three fields and made all three required. The difference is that the
server already produced those three. **Nothing produces these four.**
`internal/domain.AssetRisk` declares them in the same commit and `compute.go` may not
populate them until the expected values exist in the golden fixture, which is DEC-008's
ordering rule.

A required field the server does not send is a contract that lies, and this repository has
already paid for that once: DEC-014 section 5 records the `/methodology` example
advertising a version the server did not return, with the generated mock serving it.

**No example carries the new fields either.** `primaryQuote` could be filled honestly,
because USDC is a constant of the decision rather than a computed number, and it is left
out anyway: a mock showing a field no response carries is the same failure from the other
side. `pairsEvaluated` and `xlmUsdcRate` cannot be filled without inventing a band and a
rate, which is what section 4 of this document already refused in its own words.

### 11.4 This adds an item to freeze condition 4, and it is not "four fields were added"

Section 9.2 established that the `manipulationCostCombined` rename travels in the same
message as the five questions in section 6. This joins that message, and the thing to say
is a behaviour, not a field list:

> **An asset's band may now be set by a pair other than the one whose depth is shown
> beside it.** `depth`, `manipulationCost*` and `maxSafeCollateral` are always the primary
> pair's figures. `band` is the worst across every evaluated pair. When the two come from
> different pairs, `bandDrivenBy` names the pair that set the band and `warnings` carries
> `SECONDARY_PAIR_WORSE`. A row that renders band and depth as one reading is wrong in
> that case and must mark it.

This is the same class of damage as the `cost`/`reachable` pairing in section 1 of this
document, and it deserves the same treatment for the same reason: **nothing fails.** The
number still renders. Only its meaning is wrong, and a changelog does not catch that.

### 11.5 What this does not do

It does not touch `AssetSummary`. Section 5 declined `spreadPct` there and section 8.1
admitted `bandConfidence` on a narrower argument, that the list row is where a band is read
with the least context. `bandDrivenBy` has a claim on that argument and it is deferred
rather than settled: it is a sixth question for the frontend builder, not a decision to
take on their behalf.

It does not move `methodologyVersion` in any example. The methodology set moved to
`1.1.0-draft` on the same day and `internal/domain.MethodologyVersion` deliberately did
not, so the examples follow the code constant exactly as section 5 of DEC-014 requires.
DEC-015 section 4 carries the reasoning and hands the divergence to Al.

---

## 12. What v1.10.0 changed, 24 November 2026

**Al, 2026-11-24.** Recorded from the owner's acceptance of six contract choices, made in
discussion on 24 November 2026 after reading the draft in `docs/api/keel-openapi.yaml`.
Claude drafted the contract and this section; the choices are Al's. Nothing above is edited.
This section adds one endpoint and no existing path, field or enum moves.

### 12.1 What was added

`GET /exposures`, `operationId` `getExposures`, with the schemas `ExposureResponse`,
`ExposureRow` (a `oneOf` of three variants), `ExposurePool`, `ExposureCaveat` and four enums,
and the example `ExposureMixed` that generates `docs/api/mocks/exposures-mixed.json`. It is
a minor bump and not a patch, because the contract gains a capability, on the reasoning of
sections 8.1 and 11. The decisions it carries out are DEC-025 (sections 3.1 and 3.2),
DEC-027 and DEC-028, whose section 4 sent the field shape here.

### 12.2 The six choices

1. **The path is `/exposures`.** Not `/blend/exposures`: the rule compares a Blend reserve
   with an asset Keel measures, and the asset is the row.
2. **The row order is `asset.code`, then `asset.issuer`, then, within a row, `poolAddress`,
   ascending in byte order.** DEC-028 section 5 item 2 left the key to the contract. The
   order is part of the contract so that two responses to the same inputs are identical
   (`CLAUDE.md`, rule 2; NFR-9).
3. **The three caveats of `12` section 6 are an array of `{code, text}`.** No record named a
   field. A code lets a consumer branch, and the text is what must be shown beside the
   headline (DEC-025 D6). `LIQUIDATION_TERM_ONLY` is present exactly when
   `manipulationState` is `UNREACHABLE`. `manipulationState` (`REACHABLE`, `UNREACHABLE`,
   `FREE_TO_MOVE`) carries the "can be moved for free" display of `12` section 4, which names
   a display and no field.
4. **`LedgerSeq` on a row with no Keel reading is `poolLedgerSeqMax`.** DEC-028 point 4
   requires `LedgerSeq` on every row and no record says which ledger it is when there is no
   Keel reading. On a `MONITORED` row it equals `keelLedgerSeq`. The alternative of omitting
   it on the two other statuses was rejected because point 4 makes it required.
5. **`EXCEEDS (C_max = 0)` is the verdict `EXCEEDS` with the required boolean
   `capacityIsZero` true, not a sixth verdict value.** DEC-025 section 6 left this to the
   contract. The verdict enum stays at five values (DEC-025 section 3.1), a consumer that
   reads only the verdict still reads `EXCEEDS`, and the "(C_max = 0)" display is one branch
   on one field. The rejected alternative is a sixth value `EXCEEDS_CAPACITY_ZERO`, which
   would have made a filter on `EXCEEDS` miss the most severe case.
6. **The examples carry `methodologyVersion` `1.3.0-draft`.** Section 5 of DEC-014 says the
   examples follow the code constant, and the constant (`internal/domain.MethodologyVersion`)
   is `1.0.8-draft`. This is a deliberate departure: no handler exists, the data the
   endpoint serves is defined by `12`, and `12` is `1.3.0-draft`. When a handler is written
   it stamps the constant, and the examples must then read what it returns. If the constant
   has not moved by then, they move back to its value and this item is reversed by a dated
   entry here, not edited.

### 12.3 What it encodes, so a reader does not have to infer it

- The asset row is discriminated by `coverage` and each variant is closed with
  `unevaluatedProperties: false`. A `NOT_MONITORED` row that carries a verdict, and a
  `MONITORED` row without one, are not valid. This is the property DEC-028 section 2 asks
  for.
- `exposureUsdc` is required and nullable on every row. Null is never 0 (DEC-027 D3).
- Each pool row carries its own `poolLedgerSeq`. The asset row carries
  `poolLedgerSeqMin` and `poolLedgerSeqMax`, and `ledgerGap` is the largest
  `| poolLedgerSeq - keelLedgerSeq |` over the pools (DEC-025 section 3.2, item 1).
- `ratioA`, `ratioLiq` and `ratioMan` are decimal strings, 6 places, rounded up from the
  exact quotient, and the response says so in `ratioDisplay` (DEC-025 section 3.2).

### 12.4 What this does not do

**It does not write a handler.** None is written until the expected values of the exposure
comparison are verified by Al and moved to `testdata/fixtures/`, which is the ordering rule
of DEC-008. Every example is synthetic, taken from the unverified draft in
`testdata/fixtures-draft/`, and none is an on chain reading.

**It does not change the freeze conditions of section 7.** Condition 4, the questions to the
frontend builder, is still the one condition this repository cannot close, and the new
endpoint adds no new condition to the checklist.

### 12.5 This adds an item to what the frontend builder must be told

In the same message as the questions of section 6. It is a behaviour and not a field list:

> **A `NOT_MONITORED` or `QUOTE_ASSET` row is a status, not an error, not an empty state and
> not a zero.** It carries a supplied amount and no verdict. A consumer that filters or
> counts by verdict sees `MONITORED` rows only. `ratioLiq` and `ratioMan` are not on the
> scale of `ratioA` and must not share an axis with it. No ratio and no verdict may be
> derived from another field: the verdict is final and `ratioA` is a display.

This is the same class of damage as sections 1 and 11.4: nothing fails and the number still
renders. Only its meaning is wrong.

## 13. What v1.11.0 changed, 28 November 2026

**Al, 2026-11-28.** Recorded from the owner's acceptance in discussion on 28 November 2026
(option A of three). Claude drafted the change and this section; the choice is Al's. Nothing
above is edited.

### 13.1 What was added

The schema `ExposureCaveatNotShown` (`code`, `reason`, `text`, each required) and the
required field `caveatsNotShown` on `ExposureRowMonitored`. It carries the reason a caveat is
absent where DEC-025 section 3.4 item 2 removes it: `LIQUIDATION_TERM_ONLY` is not shown when
`maxSafeCollateral` is null, with reason `NO_CAPACITY_FIGURE`. The list is empty on every
other `MONITORED` row. The example `ExposureMixed` gains the field on its six `MONITORED`
rows: one entry on the `UNKNOWN` row, an empty list on the other five.

A minor bump and not a patch, because a schema gains a member. Not breaking: nothing renamed,
no existing enum gained a member, and no existing example value moved. The two new enums
(`code`, `reason`) are new, each with one member.

### 13.2 Why this shape

The owner decided on 28 November 2026 that the reason for the removal is recorded in a DEC
and carried in the response (DEC-025 section 3.4 item 2 left the field to this record).
`{code, reason, text}` follows the `{code, text}` of `caveats` (section 12.2 item 3), so a
consumer branches on `reason` and displays `text` the way it already does for `caveats`. The
scope is the one removal that record makes, not every caveat that does not apply on every
row: a `REACHABLE` row lists nothing, because `LIQUIDATION_TERM_ONLY` never applied to it.

Rejected:
- **A value `NO_CAPACITY` in `ExposureManipulationState` in place of null.** It carries no
  text to show, and an existing enum gaining a member is the mark of a breaking change that
  section 11.2 uses.
- **A free-text `caveatNote`.** A consumer cannot branch on it.

### 13.3 What follows

- `docs/api/mocks/` must be regenerated with `make api-mocks`; `make api-mocks-check` fails
  until it is.
- The frontend's generated types must be regenerated from the contract in `keel-frontend`.
- No handler is written; section 12.4 still applies, and the ordering rule with it.

## 14. What v1.12.0 changed, 28 November 2026

**Al, 2026-11-28.** Recorded from the owner's choice in discussion on 28 November 2026 (the first
of three options). Claude drafted the change and this section; the choice is Al's. Nothing above is
edited.

### 14.1 The problem it answers

Section 12 gave every asset row an `asset` (`code`, `type`, `issuer`), and DEC-028 point 4 says
every reserve of every pool appears. Keel stores a Blend reserve as the **contract address** the
pool names it by (`blend_reserve_readings.asset`). A classic asset's address is derived from its
code and issuer, so Keel can go from a monitored asset to its address. It cannot go the other
way for an asset it does not monitor: the address says nothing about code or issuer, and a token
that is not a classic asset (the census shows tokens such as `xSolvBTC`) has no issuer to find.
The only identity the census file holds for them is a ticker, which `CLAUDE.md` forbids matching
on. A row that must carry a code and an issuer would have had them guessed.

### 14.2 What changed

- Every asset row gains a required `contractAddress` (`^C[A-Z2-7]{55}$`), the key the pool uses.
- `asset` leaves `ExposureRowCommon`. It stays required and non-null on `MONITORED` and
  `QUOTE_ASSET` rows, where Keel knows the asset. On `NOT_MONITORED` rows it is required and
  **null**.
- The sort order of section 12 (`asset.code`, then `asset.issuer`) cannot place a row with no
  asset, so rows that have an `asset` sort that way first and rows whose `asset` is null follow,
  sorted by `contractAddress`. The example puts the `QUOTE_ASSET` row ahead of the unmonitored ones
  for that reason.
- The example `ExposureMixed` gains `contractAddress` on its nine rows and `asset: null` on its
  two `NOT_MONITORED` rows. The `QUOTE_ASSET` row carries the real USDC reserve address from the
  4 November census; every other address is synthetic.

### 14.3 Why a minor, and why that is the owner's call

Section 11.2 treats a breaking change as one that renames a field, gains an enum member, or moves
an existing value. A required field turning null on one variant is arguably that. It is recorded
as a **minor** because `/exposures` has never been served: no handler exists, no consumer reads
it, and the frontend has no file that mentions exposure. If the owner reads section 11.2 more
strictly, the bump class changes and this section is corrected by a dated entry, not edited.

### 14.4 Rejected

- **Resolve the issuer at ingestion** (call `name()` on each Stellar Asset Contract and store the
  result, migration 0013). It serves classic assets only: a token that is not a classic asset
  still has no issuer, so the contract would have had to change anyway, and the ingestion change
  is extra work for a smaller part of the problem.
- **A static map from address to `CODE:ISSUER` in `configs/`.** Data kept by hand, and an issuer
  entered wrongly is a row that looks complete.
- **A `symbol` field.** The census holds a ticker and the store does not. A ticker is not an
  identity, and adding a field no record can fill is the shape of a contract that promises more
  than the data holds. It can be added later, as its own minor, when the ingestion stores it.

### 14.5 What follows

- `docs/api/mocks/` is regenerated; `make api-mocks-check` passes.
- The frontend's generated types are regenerated in `keel-frontend`. A consumer that draws a
  `NOT_MONITORED` row must show `contractAddress` and must not treat a null `asset` as an error.
  This adds to the message of section 12.5 and is part of freeze condition 4.
- The handler may now be written (section 12.4's condition is met: the fixture was verified under
  DEC-029). It builds the `NOT_MONITORED` row from the contract address alone.

## 15. What v1.12.1 changed, 29 November 2026

**Al, 2026-11-29.** Chosen by the owner in discussion on 29 November 2026. Claude drafted the
change and this section. Nothing above is edited.

**A REVERSAL, stated as one.** On 24 November 2026 Al accepted `1.3.0-draft` as the
`methodologyVersion` in the `/exposures` examples, and the contract comment of 1.10.0 records
it. That value is reversed here: the ten `methodologyVersion` values in `ExposureMixed` move to
`1.0.8-draft`.

**Why.** DEC-014 section 10 keeps two clocks. The document version, `1.3.0-draft`, is read by
the files in `docs/methodology/`. Every API output carries the engine version,
`domain.MethodologyVersion`, which is `1.0.8-draft`, and the section 10 table names "the
examples in `docs/api/keel-openapi.yaml`" among the things that follow the engine clock. The
`/exposures` handler sends `1.0.8-draft`
(`docs/evidences/2026-11-29-blend-exposure-first-run/raw/exposures.json`), and every other
example in the contract already carried it. The `/exposures` examples were the only ones that
named the document clock, so a consumer reading the example would have expected a value the
engine never sends.

**Why a patch.** Example values only. No schema, field, enum or generated type moves, and a
response that validated against 1.12.0 still validates. `docs/api/mocks/` is regenerated and
`make api-mocks-check` passes.

**Rejected.** Raising the engine version to `1.3.0-draft` so that the examples become true.
DEC-014 section 10 moves the engine clock only when the behaviour of the code that computes a
stored row changes. `/exposures` computes at request time and stores nothing, and raising the
constant would drop every stored row out of the API until it was recomputed, which is the
Road A cost section 10 measured and declined.

**What follows.** The copy of the contract in `keel-frontend` (`public/evidence/`, pull request
#15) is at 1.12.0 and is refreshed with the next change there. No generated type moves, so the
dashboard is unaffected.

## 16. What v1.13.0 changed, 30 November 2026

**Status: ACCEPTED by Al, 30 November 2026**, with the field name as proposed. Claude drafted
the change and this section the same day at the owner's request to "start item 4" (the depth
beside exposure), and held it uncommitted as a proposal until Al accepted it, because every
contract change since section 12 is the owner's choice. Nothing above is edited.

### 16.1 The problem it answers

SOW 2 Deliverable 1 asks for "a dashboard view that places each reserve's exposure next to
Keel's depth and maximum safe collateral figures for the same asset". The `MONITORED` row of
1.12.1 carries `C_max` and both of its terms but no depth, so the dashboard in keel-frontend
pull request #15 shows exposure beside `C_max` only. DEC-025 section 3.3 left this open in
so many words: "whether `D_sell` exists on its own for such a row is a contract matter this
record does not decide".

### 16.2 The change

`ExposureRowMonitored` gains the required, nullable member `sellDepthAtLiquidationDelta`,
which is `D_sell(δ_liquidation)`. It is not a new figure. It is the depth inside the
liquidation term (`08-collateral.md`: `D_sell(δ_liquidation) × h`) and the denominator of
`R_liq` (DEC-025 section 3.2, item C9), already read by `domain.ApplyStoredCapacity` from the
stored metric that supplies `maxSafeCollateral`, so it sits at `keelLedgerSeq` by
construction. It is null when that reading holds no depth at the liquidation delta, which is
also when `ratioLiq` has no denominator. `ExposureMixed` gains the member on its six
`MONITORED` rows; each value is the row's own liquidation term divided by `h` (0.5), and each
agrees with the row's `ratioLiq`.

A minor bump, because a schema gains a member. Not breaking: nothing is renamed, no enum gains
a member, and no existing example value moves.

### 16.3 Why this depth and not another

The question for the owner is which of Keel's depth figures is "Keel's depth" beside an
exposure. This proposal picks the only one `12` already uses, so that no definition is made
here (DEC-026 section 2.3 forbids that outside an accepted DEC).

Rejected:
- **`depth5PctBuySide`, the headline of `/assets`.** It is the other side of the book and
  another delta, and it enters neither term of `C_max`. Placing it beside a `C_max` built from
  `D_sell(0.10)` would show two depths a reader cannot connect.
- **Joining `/assets` in the frontend instead of changing the contract.** It needs no bump,
  but the two requests can land on either side of a scan, and then one table row shows a
  depth and a `C_max` from different ledgers with nothing on the row to say so.
- **The whole depth ladder (`depth[]`).** Three deltas and two sides is the asset view's job
  (`/asset/{assetId}/depth`), and only one entry of it is in the comparison.

### 16.4 What this does not do

- It does not touch `12`. Section 8 of `12` lists what the output "must be able to show" and
  does not list `D_sell`; adding it there is a methodology edit and is the owner's.
- It adds no threshold and no ratio, and changes no verdict.

### 16.5 What follows

- `docs/api/mocks/` is regenerated with `make api-mocks` (done with the draft, so that
  `TestExposureRowsCarryExactlyTheMembersOfTheContractExample` can see the member).
- keel-frontend regenerates its types and adds the column to pull request #15.
- The status line of this section records the owner's acceptance, and the change is
  committed with it.

## 17. What v1.14.0 proposes, 2 December 2026

**Status: ACCEPTED by Al, 2 December 2026**, with all four points of section 17.3 as
proposed (section 17.6). Claude drafted the change and this section the same day at the
owner's request to draft the `/history` contract for SOW 2 Deliverable 2, and it stood as a
proposal until Al accepted it, because every contract change since section 12 is the owner's
choice. Nothing above is edited.

### 17.1 The problem it answers

SOW 2 Deliverable 2: "Extend GET /asset/{assetId}/history and the asset detail view with
dated markers for when an asset entered and left a collapsed state", with the "contract
change released under DEC-003 with regenerated mocks and frontend types". DEC-030 defines the
event and its section 5 lists what the contract must carry: each event's entry bracket, its
exit bracket or `ongoing`, `openAtStart`, and the gap of its point 6.

### 17.2 The change

`HistoryResponse` gains two required members.

- **`collapseEvents`**, an array of `CollapseEvent`, empty and never null when there are
  none. Each event carries `openAtStart`, `ongoing`, an `entry` and an `exit` (null when
  ongoing), each a `CollapseMarker` of two readings (`afterLedgerSeq` and `atLedgerSeq`, each
  with its close time), the reading at which the exit qualified, `longestGapSeconds` and
  `longGap`. Every field transcribes `13-collapse-timeline.md`; none defines anything.
- **`collapseRule`**: `N`, `T` and `G` as integers, and the path of the defining file.

`HistoryUstry` gains both members. A new example, `HistoryCollapseTimeline`, carries series A
of the unverified fixture draft, and `make api-mocks` writes it to
`docs/api/mocks/history-collapse-timeline.json`.

A minor, because a schema gains members. Not breaking: nothing is renamed, no enum gains a
member and no existing value moves.

**Not served yet.** The handler sends neither member until the marker code exists, and the
code waits for both fixtures to be verified and moved (DEC-030 section 5). So from the commit
of this change until that code lands, the served `/history` lacks two members the contract
calls required. That is stated rather than hidden: the alternative, holding the contract
back until the code exists, leaves the frontend no types to build the timeline against, and
SOW 2 puts that timeline in Week 3.

### 17.3 The four points for the owner

1. **Which span of an event is tested against the window. [OWNER TO CHOOSE; chosen
   2 December 2026, section 17.6]** DEC-030
   section 4 item 4 says the events "overlapping the window" are returned and does not say
   which span. The draft uses the **possible extent**: from `entry.afterLedgerSeq` (or
   `entry.atLedgerSeq` under `openAtStart`) to `exit.atLedgerSeq` (or the end of the series
   when ongoing), because the collapse may have been under way anywhere in that range, and
   `11-limitations.md` principle 1 picks the reading that hides nothing. The alternatives are
   the span inside the event (`entry.atLedgerSeq` to `exit.atLedgerSeq`, DEC-030 section 4
   item 3), which drops an event whose entry bracket alone overlaps the window, and entry to
   the qualifying reading, which reaches past the point where the collapse is known to have
   ended. This is also item 5 of the fixture draft's verifier list. If Al reads it as a
   methodology choice rather than a contract detail, it belongs in an amendment to DEC-030
   first.
2. **The gap as seconds and as a flag.** DEC-030 section 5 leaves "seconds, a flag over G,
   or both" to the contract. The draft sends both: `longestGapSeconds` so a reader sees how
   long, and `longGap` so no consumer re-derives `G` and drifts from it when `G` changes.
   `longestGapSeconds` is null when only one reading lies inside an event, because there is
   no interval, and `longGap` is then false.
3. **`exitQualifiedLedgerSeq`.** Not in DEC-030 section 5's list. It is the reading at which
   the exit condition was first met, which is when the Deliverable 3 feed announces the exit
   (`13` section 9), so carrying it lets a reader match a feed item to a timeline event. The
   alternative is to leave it to the feed alone. Kept, because otherwise the timeline cannot
   say when Keel knew.
4. **`collapseRule` on every response.** Not in DEC-030 section 5's list either. It sends
   the three chosen constants beside the events, as `ratioDisplay` sends the rounding beside
   the ratios of `/exposures`. The alternative is to leave them to `/methodology`. Kept,
   because a reader who sees a five reading exit should not have to look elsewhere to learn
   why.

### 17.4 What this does not do

- It changes no definition in `13` and no point of DEC-030.
- It does not touch `HistoryPoint`. A reading's band is already there; an event is a
  property of the series, not of a point.
- It does not decide the engine version. If events are computed at request time and nothing
  is stored, `methodologyVersion` stays `1.0.8-draft` (DEC-030 section 5).

### 17.5 What follows

- On acceptance: the status line of this section records it, and the change merges.
- keel-frontend regenerates its types from 1.14.0. The handoff for the timeline view is
  DEC-030 section 5, "For the frontend".
- The marker code and its conformance test, after both fixtures are verified and moved.
- The handler then reads the whole series for the events, not only the window, which is a
  second read per windowed request.

### 17.6 The owner's answers, 2 December 2026

Al, in discussion on 2 December 2026: "Poin 1 pakai saranmu, poin 2-4 accept".

| Point | Decision |
|---|---|
| 1 | An event is returned when its **possible extent** overlaps the request: from `entry.afterLedgerSeq` (or `entry.atLedgerSeq` under `openAtStart`) to `exit.atLedgerSeq` (or the end of the series when ongoing). Rejected: the span inside the event, and entry to the qualifying reading. Taken as a contract detail, so DEC-030 is not amended |
| 2 | The gap is sent as both `longestGapSeconds` and `longGap` |
| 3 | `exitQualifiedLedgerSeq` and its close time are kept |
| 4 | `collapseRule` is sent on every response |

The contract's version note and the two descriptions that said PROPOSED now say accepted. No
schema, field or example value moved, so the mocks do not change.

### 17.7 The end of the series, 3 December 2026

Added on 3 December 2026. Section 17.6 is kept as written.

Point 1 of section 17.6 ends an ongoing event's extent at "the end of the series", and did not
say whether that is the series' last stored reading or no end at all. The drafting of the
designed collapse fixture found the gap (`testdata/fixtures-draft/collapse-timeline-draft.md`,
"Rules exercised"), and Claude recommended the last reading.

**Al, in discussion on 3 December 2026, taking that recommendation: "tulis dong dan
representasikan saya".**

| Point | Decision |
|---|---|
| 1, clarified | The end of the series is its **last stored reading**. An ongoing event's possible extent runs from `entry.afterLedgerSeq` (or `entry.atLedgerSeq` under `openAtStart`) to the last reading of its series, and a window that lies wholly after that reading does not return it. Rejected: an extent with no end, open to the present |

**Why.** It gives an ongoing event one end, the same one `13` section 7 uses for the span inside
it ("to the last reading of the series if ongoing"). An open extent would return an event of a
series that has stopped, such as one ended by a methodology version boundary (`13` section 8),
in every later window, and would claim a collapse over a stretch that holds no reading, which
DEC-030 point 6 refuses: a gap is evidence of nothing.

**The cost, stated.** On a live series, a window short enough to hold no reading at all does
not return a collapse still under way. Such a window returns no history point either, so the
events and the points of one response agree.

**What it changes.** No schema, field or example value, so the mocks do not change. This
section was written without reading `docs/api/keel-openapi.yaml`; if a description there says
"the end of the series", it is aligned with this section in the next contract change.

**Aligned the same day, 3 December 2026.** One description said it: `CollapseEvent` in the
contract read "or the end of the series when `ongoing`". Version 1.14.0 had not merged, so it
was aligned inside 1.14.0 rather than in a later change, and it now names the last stored
reading. No version bump: the text describes the rule this section records, and no schema,
field or example value moved.

## 18. What v1.15.0 proposes, 3 December 2026

**Status: ACCEPTED by Al, 3 December 2026** ("accept 1.15.0"), with all six points of section
18.3 as proposed. Claude drafted the change and this section the same day, after Al took every
recommendation of the Deliverable 3 decision sheet and accepted DEC-031, and it stood as a
proposal until Al accepted it, because every contract change since section 12 is the owner's
choice. Nothing above is edited.

### 18.1 The problem it answers

SOW 2 Deliverable 3: "Publish band transitions per asset through channels that need no
registration: an RSS/Atom feed and a Server-Sent Events stream, both served from the existing
read-only API." DEC-031 defines the event; `docs/funding/sow-2-d3-week3-01-distribution-decision-sheet.md`
sections C, D and F, as answered, set the shape and the limits.

### 18.2 The change

- **`GET /feed.atom`**, Atom 1.0, the newest 200 entries or 7 days, whichever is fewer.
- **`GET /stream`**, Server-Sent Events: `id:`, `event:` and one JSON `data:` line per event, a
  heartbeat comment every 30 seconds, resume by `Last-Event-ID`, at most 5 open streams per IP
  and 500 in total, past which 429 `RATE_LIMITED`.
- Both filter by `?asset=` and `?kind=` (new parameters `SignalAsset` and `SignalKind`).
- New schemas: **`SignalEvent`**, **`SignalKind`** (`transition`, `collapse_entry`,
  `collapse_exit`) and **`SignalReading`**. A new tag, `signals`.
- A new example, **`SignalTransition`**, from two real readings of the local store (USTRY, 29
  November 2026, metrics ids 2271 and 2279), with an illustrative `emittedAt`. `make api-mocks`
  writes it to `docs/api/mocks/signal-transition.json`.

A minor, because paths and schemas are added; nothing existing is renamed or moved, and no enum
gains a member. **Not served yet**: no handler exists, and the collapse kinds wait for the
DEC-030 marker code (decision sheet section E).

### 18.3 The points for the owner

1. **The event `id`.** `tag:api.keels.app,2026:{assetId}/{dataSource}/{methodologyVersion}/{later.ledgerSeq}/{kind}`.
   It is built from the series key, the ledger and the kind, so it is the same in every response
   and after a restart or a database restore, and a feed reader never sees one event twice.
   Rejected: the metrics row id, which a restore renumbers.
2. **The Atom entry's content is the JSON event.** `<content type="application/json">` holds the
   `SignalEvent` exactly as the stream sends it, without `emittedAt`, and `<title>` carries a
   human line ("USTRY LOW to CRITICAL"). RFC 4287 allows a media type as the content type. A
   generic feed reader shows the title and the raw JSON; a program reads the same object from
   both channels. Rejected: an XHTML summary, which is a second rendering that can drift from the
   JSON.
3. **A collapse event's bracket.** On `collapse_entry` and `collapse_exit`, `earlier` and `later`
   are the marker's `after` and `at` readings, the bracket `/history` sends (DEC-030 section 4
   item 5). The exit is emitted when it qualifies, which is later; the qualifying reading is in
   `collapseEvent`. So the 900 second target of DEC-031 point 4 is stated for transitions only,
   which is what the SOW's success target names. **If Al wants a delivery bound on collapse exits
   too, it is measured from the qualifying reading, and that needs a sentence in DEC-031.**
4. **`updated`** on an entry is the later reading's `computedAt`, and the feed's `updated` is the
   newest entry's.
5. **A `Last-Event-ID` outside the window** resumes from the start of the window rather than
   failing, so a client away for longer than the window loses what fell out of it, and nothing
   else.
6. **Two lint warnings, expected.** Redocly reports `SignalEvent` and `SignalTransition` as never
   used, because Atom and Server-Sent Events bodies are text that OpenAPI cannot type. The
   media types name them in `x-keel-event` and `x-keel-event-example`, which the linter does not
   count. The contract stays valid.

### 18.4 What this does not do

- No rate limit for the other paths. The contract's `RateLimited` response already states 60 a
  minute; nginx `limit_req` (decision sheet F1) is prepared in `scripts/deploy/` and applied by Al.
- No change to `HistoryResponse`. The collapse kinds reuse `CollapseEvent` as `/history` sends it.
- The engine version stays `1.0.8-draft`: events are computed at request time from stored rows.

### 18.5 What follows

- On acceptance: this section's status line records it, and the handlers follow, `transition`
  first.

### 18.6 Accepted, 3 December 2026

Al accepted 1.15.0 with the six points of section 18.3 as written. Point 3 stands as proposed:
the 900 second target of DEC-031 point 4 is stated for transitions, and no delivery bound is set
on collapse exits, so DEC-031 is not amended. The contract's version note and the two path
descriptions now say accepted. No schema, field or example value moved, so the mocks do not
change.
- keel-mcp's `get_band_transitions` returns the feed's events as JSON, unchanged.

## 19. What v1.15.1 proposes, 3 December 2026

**Status:** PROPOSED by Claude on 3 December 2026, ACCEPTED by Al the same day (section 19.1).

**What changed.** Text only, in three places of `docs/api/keel-openapi.yaml`: the version note,
and the descriptions of the examples `HistoryCollapseTimeline` and `SignalTransition`. Both
descriptions named `testdata/fixtures-draft/` paths that no longer hold their files, because Al
verified both collapse fixtures by hand on 3 December 2026 and moved them into
`testdata/fixtures/` (pull request #12), and the first still called its source unverified.

**Why now.** `/history` sends `collapseEvents` and `collapseRule` from this change on. The
marker code is `domain.CollapseEvents`; `internal/conformance` checks it against the tables of
both fixtures, read from the files at test time, and `internal/api` checks that `/history`
returns the four events of `HistoryCollapseTimeline` for its points, member for member. So the
note "NOT SERVED YET" under 1.14.0 stopped being true. It is a dated record and keeps its words;
the version note of 1.15.1 says what changed instead.

**Why a patch.** The reasoning of section 15: no schema, field, enum or generated type moves, no
example value moves, and a response that validated against 1.15.0 still validates.
`docs/api/mocks/` does not change.

**Rejected.** Editing the 1.14.0 note in place. It would read as though the handler existed when
1.14.0 was accepted, which is the kind of quiet rewrite this record keeps out.

### 19.1 Accepted, 3 December 2026

Al accepted 1.15.1 as written. The contract's version note now says accepted. No schema, field
or example value moved, so the mocks do not change.

## 20. What v1.16.0 proposes, 3 December 2026

**Status:** PROPOSED by Claude on 3 December 2026, after Al agreed to the change in discussion
the same day ("setuju"), and ACCEPTED by Al the same day (section 20.1).

**What changed.** In `docs/api/keel-openapi.yaml`: `INTERNAL` joins the enum of `Error.code`,
with a description saying it is always HTTP 500; a new response `InternalError` (500) with the
body the server sends; and `'500': InternalError` on the seven paths that read the store:
`/health`, `/assets`, `/exposures`, `/feed.atom`, `/stream`, `/asset/{assetId}/depth` and
`/asset/{assetId}/history`. `/methodology` reads nothing and gets none.

**Why.** The server has answered every storage failure with `INTERNAL` since the handlers were
written (`fail` in `internal/api/api.go`, and the two `apiError`s in `assetid.go` and
`signals.go`). The enum never held it and the contract declared no 500, so a client that
validates responses against this file rejected exactly the response that tells it the failure
is Keel's. The Week 4 regression tests found it (`internal/api/errors_test.go`), which read the
enum from this file; they allowed `INTERNAL` on a 500 only, as a named exception, until this
change, and now hold the code and the status to each other both ways.

**Why a minor.** An enum value is added. A response that validated against 1.15.1 still
validates, but a client that switches exhaustively on `code` has one more case to handle, which
is how 1.3.0 added `PRICE_SOURCE_CONFLICT` and `offers-implied` to their enums (section 9). `docs/api/mocks/` does not change: the
generator writes the success examples, and no success example moved.

**Rejected.** Sending an existing code on a 500. None means "Keel failed": `HISTORICAL_UNAVAILABLE`
is the nearest and says the historical path is down, which a client would read as "use the live
path", wrong for a store that is unreachable for both. Borrowing a code, as the ambiguous quote and the
pair with no result yet do (handoff item 18, `internal/api/CLAUDE.md`), hides a server failure as a statement about the request.

**For keel-mcp.** Its `KeelErrorCode` is generated from this file, so `npm run sync:contract`
there picks `INTERNAL` up; until then it reports a 500 as `UNEXPECTED_RESPONSE`, which is
honest and less specific.

### 20.1 Accepted, 3 December 2026

Al accepted 1.16.0 as written ("accept 1.16.0"). The contract's version note now says accepted.
`INTERNAL` is in the enum, `InternalError` is declared on the seven paths, and
`internal/api/errors_test.go` holds the code and HTTP 500 to each other with no exception left.
No success example moved, so `docs/api/mocks/` does not change. keel-mcp picks the code up at
its next `npm run sync:contract`.

**Correction, 3 December 2026, after acceptance.** The paragraph "For keel-mcp" above is wrong in
its second half. keel-mcp's `toApiError` passes the code of any Keel error body through as it is,
so it already reported a 500 as `INTERNAL`, never as `UNEXPECTED_RESPONSE`; the contract change
corrects its generated type, not its behaviour. Found while syncing keel-mcp to 1.16.0. The
paragraph keeps its words because it is accepted text, and this note says what holds instead.
