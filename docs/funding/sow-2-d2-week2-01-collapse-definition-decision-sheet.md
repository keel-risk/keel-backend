# SOW 2, Deliverable 2, Part 1: decision sheet for the collapse event definition

**Status:** ANSWERED by Al, 1 December 2026: every recommendation taken (section G). The record
is `docs/decisions/DEC-030-collapse-event-definition.md`, PROPOSED until Al accepts it. Claude wrote
this sheet; every choice in it is Al's.
**Date:** 1 December 2026
**Deadline in the SOW:** "The definition of a collapse event is a methodology decision documented in
docs/methodology before Week 2 starts (OPEN)." The SOW's own drafting note marks it "Al, RED".
**Purpose:** put every choice the definition needs in one place, with what each changes, so that
the answer can become a DEC and a methodology file. Answer by number; "take the recommendation" is a
valid answer for any item.
**What Claude does after the answers:** drafts the DEC as a record for Al to accept (DEC-026: Claude
never creates the decision), drafts `docs/methodology/13-collapse-timeline.md` citing it, and drafts
the contract change under DEC-003. **No marker code is written until Al's hand-computed fixture is in
`testdata/fixtures/`** (the ordering rule in `CLAUDE.md`).

## 0. What the SOW asks, and what the definition has to make possible

From `Docs/Keel SOW 2 Instawards Statement of Work.docx`, Deliverable 2:

- extend `GET /asset/{assetId}/history` and the asset detail view with **dated markers for when an
  asset entered and left a collapsed state**, using Keel's recorded history;
- markers computed **for every monitored asset over its full recorded history**;
- a **conformance test with hand-calculated expected markers on at least one fixture series**;
- the contract change released under DEC-003, with regenerated mocks and frontend types.

Deliverable 3 publishes "band transitions per asset" as a feed. Whatever D2 calls a collapse, a reader
will compare it with what the D3 feed announced, which is why item C2 below exists.

## 1. What the stored history looks like (measured, not assumed)

Read from the LOCAL store on 1 December 2026, `data_source = horizon`, methodology `1.0.8-draft`.
**Production holds more** (85 monitored assets, and the February reconstructions under
`offers-implied`); these numbers are the local store's only and are given to show the shape, not the
totals.

| Fact | Value |
|---|---|
| Assets with history | 8 (AQUA, ARST, AUDD, BRL, EURC, PYUSD, USTRY, XLM) |
| Span | 13 November to 1 December 2026, 2,824 rows, one methodology version |
| Cadence | median 15 minutes between readings of one asset |
| Gaps | 124 gaps over 2 hours, the longest 98.4 hours; one of about 6 hours on the night of 30 November for every asset |
| Band changes | 16 in total |
| Of those, blips that reversed on the very next reading | **7 blips, 14 of the 16 changes** (EURC 5, XLM 1, USTRY 1). The other 2 are one way: PYUSD LOW to MEDIUM, and USTRY to CRITICAL on 1 December |
| Assets CRITICAL on every stored reading | 3: ARST, AUDD, BRL, 353 of 353 readings each |
| `bandConfidence` | `partial` on every row |

Two real series matter most:

- **USTRY, 29 November:** LOW, then CRITICAL at ledger 65739398 (20:11 UTC), LOW again 15 minutes
  later. One reading. **EURC blipped LOW to MEDIUM at the same ledger**, and again together at
  22:11, so this blip may be an artifact of one scan pass rather than of the USTRY market. That has
  not been checked, and it matters for B1.
- **USTRY, 1 December:** LOW until ledger 65757011 (30 November 20:39 UTC), then nothing stored for
  about six and a half hours because the laptop running the local store was asleep, then CRITICAL at 65761657 (03:06 UTC) with `C_max` 20 USDC against
  about 64,000 before. Still CRITICAL at the time of writing
  (`docs/evidences/2026-12-01-blend-exposure-sprint-start/`).

Those two series are the definition's hardest cases: a one-reading blip on the asset of the February
incident, and an entry whose time is unknown because the scanner was not running.

## A. What state is "collapsed"

**A1. The condition, evaluated on one reading.**

| | A (Claude recommends) | B | C |
|---|---|---|---|
| Collapsed when | `band == CRITICAL` | a CRITICAL depth flag is triggered: `ZERO_DEPTH_2PCT` or `MANIPULATION_CHEAP` (not `NO_EXECUTABLE_PRICE`) | `C_max` falls below a share of its own trailing level, for example below 10% of its median over the previous 7 days |
| New threshold | none | none | two (the share, the window), chosen not calibrated |
| Catches 1 December USTRY | yes | yes (`MANIPULATION_CHEAP`, to be confirmed on the row) | yes |
| ARST, AUDD, BRL | collapsed for their whole history | depends on which flag fires on them | never, because their level never moved |
| Same events as the D3 feed | yes, when C2 is also A | no | no |

Why A: every CRITICAL-tier flag in `09-flags-and-bands.md` section 4 is a depth or price condition
that is evaluated from a snapshot alone, so CRITICAL already means "the book cannot carry a trade"
and needs no new number. C measures change rather than state, which is closer to the word "collapse",
but it adds two thresholds that are chosen and not calibrated (`09` section 6 already carries ten), and
it never marks an asset that has always been thin. B sits in between and drops `NO_EXECUTABLE_PRICE`,
which is the most extreme collapse there is.

**A2. `bandConfidence` partial.** Under A or B this needs no rule: CRITICAL can only come from a
triggered flag, and a triggered flag is a fact whatever else is unevaluated. Under C it does: say
whether a `partial` reading may open or close an event.

## B. Persistence, gaps and the ends of the series

**B1. How many readings make an entry or an exit.** 14 of the 16 stored band changes are blips that
reversed on the next reading.

| | A: every reading counts | B (Claude recommends): enter at once, leave slowly | C: symmetric debounce |
|---|---|---|---|
| Entry | the first collapsed reading | the first collapsed reading | N consecutive collapsed readings |
| Exit | the first non-collapsed reading | N consecutive non-collapsed readings, and at least T of time between the first and the last | N consecutive non-collapsed readings |
| USTRY 29 November blip | an event of 15 minutes | an event that ends once N clean readings follow; it is still shown | not an event |
| EURC flicker (MEDIUM, not CRITICAL) | not affected under A1 = A | not affected | not affected |
| Suggested N, T | | N = 4, T = 1 hour (four readings at the median cadence) | N = 2 |

Why B: `11-limitations.md` principle 1 says that in every ambiguous case the reading with the higher
risk is chosen. Entering on one reading never hides a warning, which is the whole point of the
timeline ("the warning that exists before an attack"), and leaving slowly stops one clean reading in
the middle of a collapse from splitting it into two events. C would delete the 29 November USTRY
reading, which is exactly the kind of early signal D2 exists to show. N and T are chosen, not
calibrated, and would be stated as such. **The case against B:** if the 29 November USTRY blip is a
scan artifact (section 1), B publishes it as a collapse and C does not. Claude recommends B anyway,
because an artifact is a scanner defect to fix where it happens, not something the definition
should absorb, and because a definition tuned to hide false alarms also hides short true ones.

**B2. Entry and exit times when readings are apart.** A reading only proves the state at its own
ledger. The collapse began somewhere after the last clean reading.

| | A (Claude recommends): a bracket | B: the first collapsed reading |
|---|---|---|
| Marker carries | `afterLedger` (last reading in the old state) and `atLedger` (first reading in the new state), each with its close time | `atLedger` only |
| 1 December USTRY | entered after 65757011, by 65761657: a window of about 6.5 hours | entered at 65761657 |

Why A: B states a time the store does not know. With the bracket, a reader sees how precise each date
is, and the 6.5 hour window is visible instead of hidden.

**B3. A long gap inside an event.** Should a gap over some length G end an event, or only be noted?

| | A (Claude recommends): note it | B: break the event |
|---|---|---|
| Rule | the event continues; the marker carries `longestGapSeconds` (or a boolean over G) | a gap over G closes the event as "unknown" and a new one opens after it |
| Suggested G | 1 hour (four times the median cadence) | 1 hour |

Why A: under B1 = B an exit needs evidence of clean readings, and a gap is not evidence of anything.
Breaking the event would invent an exit.

**B4. An event already open when the history starts (ARST, AUDD, BRL), or still open at the last
reading.**

| | A (Claude recommends) | B |
|---|---|---|
| Open at the start | `openAtStart: true`, no `afterLedger`, `atLedger` = the first stored reading | start the event at the first stored reading with no mark |
| Still open | `ongoing: true`, no exit fields | no exit, no mark |

Why A: the first reading is where Keel's history starts, not where the collapse started, and a marker
must not pretend otherwise. Never invent a date.

## C. Scope

**C1. Series boundaries.** A history response is one data source (the contract already says so).

| | A (Claude recommends) | B |
|---|---|---|
| Rule | markers are computed per (asset, data source, methodology version); an event never crosses a source or a methodology version, and a version boundary closes the series like an end of history (B4) | events may cross a methodology version |

Why A: a band that changes because the methodology changed is not a collapse of the market. This also
keeps `offers-implied` reconstructions (February) apart from direct readings.

**C2. The D3 feed.** Should the band-transition feed of Deliverable 3 announce the same events, under
the same B1 rule, or every raw band change?

| | A (Claude recommends) | B |
|---|---|---|
| Feed | entries and exits of CRITICAL under the same rule as the markers, plus other band changes as plain transitions | every raw band change |

Why A: a feed and a timeline that disagree about the same asset on the same day is the first thing a
reviewer will find. This can also be left to the D3 decision; if so, say "C2: later".

**C3. Markers on downsampled requests.** `/history` buckets points by `resolution` when a window is
asked for. Markers must be computed on the stored readings, never on the buckets, or a one-reading
event disappears inside an hourly bucket. Claude reads this as a consequence of B1, not a choice;
confirm or say otherwise.

## D. The fixture and the record

**D1. Which series Al computes by hand** (`testdata/fixtures/`, RED). The SOW asks for "at least one".

| | A (Claude recommends): designed plus real | B: real only |
|---|---|---|
| Series | one designed series of about 15 readings that exercises every rule above (a blip, an exit that is not yet N readings long, a long gap inside an event, an event open at the start, one still open at the end, a methodology boundary), plus the real USTRY series 29 November to 1 December from `raw/ustry-metrics-last-24h.txt` and the store | the real USTRY series only |

Why A: the real series exercises the blip and the gap but not the boundaries, and a conformance test
that misses a rule passes code that gets the rule wrong. The designed series can be drafted in
`testdata/fixtures-draft/` (YELLOW, DEC-026) with every step shown, for Al to verify or have verified
under DEC-029 and move.

**D2. The record.** The definition is a methodology decision, so it needs a DEC. Claude drafts it as
DEC-030 once these answers exist, and `13-collapse-timeline.md` cites it. Under DEC-014 section 10,
does adding `13` move the document set to `1.4.0-draft`, as `12` moved it to `1.3.0-draft`?

## E. What only Al can do, not choices

| # | What | Why it is Al's |
|---|---|---|
| E1 | Answer A to D | the definition is RED in the SOW |
| E2 | Accept the DEC draft | DEC-026 |
| E3 | Compute the fixture by hand, or verify it under DEC-029, and move it to `testdata/fixtures/` | RED |
| E4 | Provide the production history (a database dump or read access) so markers can be shown over "every monitored asset over its full recorded history"; the local store holds 8 assets since 13 November | the host and its credentials are Al's (`scripts/deploy/`) |
| E5 | Diagnose the `degraded` health in production. The LOCAL gap of 30 November to 1 December is explained: the laptop that runs the local store went to idle sleep at 03:44 WIB (`docs/evidences/2026-12-01-blend-exposure-sprint-start/`, last section) | the box is Al's; Claude can read logs if given them |

## F. Answer in this form

```
A1: A | B | C
A2: (only if A1 = C) partial may open: yes/no, partial may close: yes/no
B1: A | B | C, and N = , T =
B2: A | B
B3: A | B, and G =
B4: A | B
C1: A | B
C2: A | B | later
C3: confirm | other
D1: A | B
D2: 1.4.0-draft: yes/no
```

## G. The answers, 1 December 2026

Al answered "all recommendations" in discussion on 1 December 2026, after a confirming question
that set out what that includes (C2 = A, which brings the D3 feed under the same rule). Written out:

```
A1: A
A2: not needed (A1 = A)
B1: B, and N = 4, T = 1 hour
B2: A
B3: A, and G = 1 hour
B4: A
C1: A
C2: A
C3: confirm
D1: A
D2: 1.4.0-draft: yes
```

**D2 had no recommendation in section D**, so its answer is not a choice taken from the sheet. It
is the rule of DEC-014 section 10, which moves the document version when a definition in any
methodology file is written, as it moved to `1.3.0-draft` when `12` was written (section 10.1).
Writing `13` is such a definition. Al confirms or reverses this when accepting DEC-030.

N, T and G are chosen, not calibrated.
