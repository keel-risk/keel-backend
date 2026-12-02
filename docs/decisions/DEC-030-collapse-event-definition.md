# DEC-030: A collapse event is a run of CRITICAL readings, entered at once and left slowly

**Status:** **ACCEPTED** by Al, 2026-12-02, with the two items of section 4 that were left
open decided the same day (section 4.1). Drafted by Claude; the decision is Al's.
**Date drafted:** 2026-12-01
**Date accepted:** 2026-12-02
**Kind:** Methodology definition, recorded. It defines what Keel calls a collapse event, how
its start and end are dated, and the scope over which it is computed. It changes no flag, no
threshold and no band.
**Drafted by:** Claude
**Decided by:** Al, 2026-12-01, in discussion: "all recommendations" of
`docs/funding/sow-2-d2-week2-01-collapse-definition-decision-sheet.md`, written out in its
section G.
**Zone:** `docs/decisions/` (YELLOW). Claude drafts and amends a record here and must not create
or reverse a decision. The definition will live in `docs/methodology/13-collapse-timeline.md`
(YELLOW under DEC-026), which Claude may draft only once this record is ACCEPTED (DEC-026
section 2.3), and which Al ratifies by commit.
**Number:** DEC-030, the next number after DEC-029, checked free in the working tree on
2026-12-01.
**Relates to:** SOW 2 Deliverable 2 ("the definition of a collapse event is a methodology
decision documented in docs/methodology before Week 2 starts"), SOW 2 Deliverable 3 (the band
transition feed), `09-flags-and-bands.md` sections 4 and 5, `11-limitations.md` principle 1,
DEC-003 (contract changes), DEC-014 section 10 (the document version), DEC-026 and DEC-029
(drafted fixtures).
**Supersedes / reverses:** nothing.

---

## 1. The decision

**Al, 2026-12-01. The points below are taken.** The letter after each point is the sheet item
it answers.

1. **A series** is the stored readings of one asset under one `data_source` and one
   `methodology_version`, ordered by ledger. Markers are computed per series. An event never
   crosses a data source or a methodology version. (C1)
2. **A reading is collapsed when its band is `CRITICAL`.** Nothing else is read. (A1) Because a
   band is CRITICAL only when a CRITICAL-tier flag is triggered (`09` section 5), and a triggered
   flag is a fact whatever else is unevaluated, a reading with `bandConfidence = partial` needs no
   separate rule. (A2, not needed)
3. **Entry is immediate.** The first collapsed reading of a series that is not already in an
   event opens one. (B1)
4. **Exit is slow.** An event closes only after **N = 4** consecutive non-collapsed readings,
   with at least **T = 1 hour** between the first and the last of them. A collapsed reading before
   that resets the count and the event continues. N and T are chosen, not calibrated. (B1)
5. **Every marker is a bracket.** An entry carries `afterLedger`, the last reading before it in
   the old state, and `atLedger`, the first reading in the new state, each with its ledger close
   time. An exit carries the same pair: the last collapsed reading and the first reading of the
   run that closed the event. (B2)
6. **A gap inside an event is noted, never treated as an exit.** The event records its longest
   interval between consecutive readings and flags one over **G = 1 hour**. G is chosen, not
   calibrated. (B3)
7. **The ends of a series are marked, never dated.** An event whose first collapsed reading is
   the first reading of the series carries `openAtStart: true` and no `afterLedger`. An event not
   closed by the last reading of the series carries `ongoing: true` and no exit fields; a
   methodology version boundary ends a series in the same way. (B4, C1)
8. **Markers are computed on the stored readings, never on downsampled buckets.** (C3)
9. **The Deliverable 3 feed announces the same events.** It publishes entries into and exits from
   a collapse under points 2 to 4, and other band changes as plain transitions. (C2)
10. **The conformance fixtures are two series:** one designed series of about 15 readings that
    exercises every rule above, and the real USTRY series of 29 November to 1 December 2026.
    (D1)
11. **Writing `13-collapse-timeline.md` moves the document version to `1.4.0-draft`.** This is
    not a separate choice: it is the rule of DEC-014 section 10, applied as section 10.1 applied
    it to `12`. (D2)

### 1.1 The size of the designed fixture, 3 December 2026

Added on 2026-12-03 at Al's instruction. Point 10 above is kept as written.

The designed fixture, `testdata/fixtures-draft/collapse-timeline-draft.md`, holds three series
and 53 readings, where point 10 says one designed series of about 15. Under point 1 a change of
methodology version or of data source starts a new series, so a fixture that exercises those two
boundaries needs more than one series by definition. Series A and B are one asset under two
methodology versions; series C is the same asset under a second data source, its readings
interleaved in time with B's under B's methodology version, so that only a series keyed on both
fields keeps them apart. The other readings give each rule of points 2 to 7, as settled in
section 4.1, and the window and gap rules of DEC-003 section 17, a case of its own. "About 15"
was an estimate. No rule changes.

## 2. Why

The reasons are the sheet's, and are summarised here so that this record stands alone.

- **CRITICAL rather than a new condition (A1).** Every CRITICAL-tier flag in `09` section 4 is a
  depth or price condition evaluated from one snapshot, so CRITICAL already means the book cannot
  carry a trade. A relative condition such as "C_max below a share of its trailing median" is
  closer to the word collapse but adds two thresholds that are chosen and not calibrated, and it
  never marks an asset that was always thin.
- **Enter at once, leave slowly (B1).** `11` principle 1: in every ambiguous case the reading
  with the higher risk is chosen. One collapsed reading is never hidden, which is the point of a
  timeline that shows the warning before an attack, and one clean reading in the middle of a
  collapse does not split it into two events. 14 of the 16 band changes in the local store on
  1 December 2026 were blips that reversed on the next reading (sheet section 1).
- **A bracket (B2).** A reading proves the state only at its own ledger. A single date would state
  a time the store does not know; the 1 December USTRY entry is known only to within about 6.5
  hours.
- **A gap is not an exit (B3).** Under point 4 an exit needs evidence of clean readings, and a gap
  is evidence of nothing.
- **Marked ends (B4).** The first stored reading is where Keel's history starts, not where a
  collapse started.
- **Per series (C1).** A band that changes because the methodology changed is not a collapse of
  the market, and reconstructions must not merge with direct readings.
- **One rule for timeline and feed (C2).** A feed and a timeline that disagree about one asset on
  one day is the first thing a reviewer finds.

## 3. Alternatives rejected

| Item | Rejected | Why |
|---|---|---|
| A1 | B: a CRITICAL depth flag other than `NO_EXECUTABLE_PRICE` | drops the most extreme collapse there is |
| A1 | C: `C_max` below a share of its trailing level | two new uncalibrated thresholds; blind to assets that were always thin |
| B1 | A: every reading counts both ways | one clean reading splits a collapse in two |
| B1 | C: symmetric debounce, N = 2 | deletes the 29 November USTRY reading, the kind of early signal D2 exists to show |
| B2 | the first collapsed reading only | states a time the store does not know |
| B3 | a gap over G breaks the event | invents an exit |
| B4 | start at the first stored reading with no mark | presents the start of history as the start of a collapse |
| C1 | events may cross a methodology version | a methodology change would read as a market event |
| C2 | the feed publishes every raw band change | feed and timeline would disagree |
| D1 | the real USTRY series only | it exercises neither boundary rule, so a conformance test would pass code that gets them wrong |

**The case against point 4, kept on the record.** If the 29 November USTRY blip is an artifact of
one scan pass (EURC blipped at the same ledger; not checked), point 4 publishes it as a collapse
and symmetric debounce would not. It was taken anyway: an artifact is a scanner defect to fix
where it happens, and a definition tuned to hide false alarms also hides short true ones.

## 4. What the drafting had to fill in, for Al to check

The answers did not settle the items below. Each is stated as the drafting reads it, so that
accepting this record accepts them too, or Al marks them otherwise. Items 1 and 2 are left open
because the sheet contradicts itself or says nothing.

1. **[OWNER TO CHOOSE] Where T is measured from.** Point 4 says "between the first and the last"
   of the N clean readings, which is the sheet's wording. The sheet also says N = 4 and T = 1 hour
   are "four readings at the median cadence". Those do not agree: four readings 15 minutes apart
   span 45 minutes, so under the literal rule a typical exit needs five clean readings, not four.
   - Option a, the literal rule: T from the first clean reading to the last.
   - Option b: T from the last collapsed reading (the exit's `afterLedger`) to the last clean
     reading. Four readings at a 15 minute cadence then span exactly 1 hour.
   - Recommendation: **b**, because it matches the stated intent and the bracket of point 5
     already starts at that reading. The fixture cannot be computed until this is chosen.
2. **[OWNER TO CHOOSE] Whether the gap rule applies to an exit run.** Point 6 says a gap does not
   end an event. It does not say whether a gap over G inside the N clean readings still lets them
   close it. Recommendation: it does not; the run restarts after the gap, for the reason in point
   6 (a gap is evidence of nothing, so it cannot be part of the evidence for an exit).
3. **What "inside an event" spans for point 6.** From the entry's `atLedger` to the exit's
   `atLedger`, or to the last reading of the series if the event is ongoing. The entry's own
   bracket is outside it, because that interval is already shown by the bracket.
4. **A window does not cut a series.** When `/history` is asked for a window, markers are still
   computed over the whole stored series and the events overlapping the window are returned.
   Computing them inside the window would mark an event that began before the window as
   `openAtStart`, which point 7 exists to prevent.
5. **Feed timing.** Under point 9 the feed announces an entry at the reading that opens it and an
   exit only when the exit qualifies, so an exit announcement comes at least T after the first
   clean reading. Both announcements carry the bracket of point 5, so the dates in the feed and in
   the timeline are the same.
6. **Band changes during an event that do not end it.** A reading that leaves CRITICAL without
   closing the event, for example CRITICAL to HIGH and back, is reported by the feed as a plain
   transition and does not affect the event. Only point 4 ends it.

### 4.1 Items 1 and 2, decided by Al on 2026-12-02

Added on 2026-12-02. The text of items 1 and 2 above is kept as drafted, including the
recommendation of **b** for item 1, which Al did not take.

1. **Item 1: option a.** T is measured from the first clean reading of the run to the last.
   The time between the last collapsed reading and the first clean one does not count towards
   T. Under option b, a gap with no readings after the last collapsed reading would satisfy T on
   its own: a collapsed reading at 20:00, six hours with no readings, then four clean readings
   between 02:00 and 02:45 would close the event on 45 minutes of clean evidence. That
   contradicts point 6 (a gap is evidence of nothing) and `11` principle 1. The cost is stated:
   at the median cadence of 15 minutes a typical exit needs five clean readings, not four. N and
   T are unchanged.
2. **Item 2: the run restarts.** When the interval between two consecutive clean readings is
   greater than G, the clean run restarts at the later of the two, which becomes the first
   reading of a new run.

Read together with point 4, for the fixture: the event closes at the first reading at which
the current clean run holds at least N = 4 readings and at least T = 1 hour lies between the
run's first reading and that reading. The exit bracket of point 5 is then the last collapsed
reading (`afterLedger`) and the first reading of that run (`atLedger`). When the run was
restarted after a gap, the clean readings before the gap and the gap itself lie inside the
event under item 3, so the gap is recorded by point 6.

### 4.7 Item 3, confirmed by Al on 2026-12-03

Added on 2026-12-03. Item 3 above is kept as written. Numbered 4.7, not 4.2, because `13` cites
the six items of this section as 4.1 to 4.6, so 4.2 would read as item 2.

Under item 3 the span inside an event runs from the entry's `atLedger` to the exit's
`atLedger`. The entry bracket is outside it and the exit bracket is inside it, so the exit
bracket's interval counts towards the longest interval of point 6 and the entry bracket's does
not. Item 3 leaves the entry bracket out because the bracket already shows that interval, and
that reason holds for the exit bracket too, so the drafting of the designed fixture asked
whether the asymmetry is intended. The question named what it costs: an event with one
collapsed reading and a wide exit bracket, such as E3 of the designed fixture, carries a long
gap from its exit bracket alone, while the entry bracket of the 1 December USTRY series, about
six and a half hours wide, does not set that flag through its own interval.

**Al, in discussion on 3 December 2026, answering that question: "iyaa".** The asymmetry is
intended. No rule changes.

## 5. Consequences

**For `docs/methodology/`:** a new `13-collapse-timeline.md`, drafted by Claude once this record
is ACCEPTED, citing it, with the items of section 4 as Al settles them. The document version
moves to `1.4.0-draft` across every file, with a version history row each and a DEC-014 section
10.3. Al ratifies `13` by commit.

**For the fixtures (RED):** the two series of point 10. The designed series is drafted in
`testdata/fixtures-draft/` with every step shown, under DEC-026 section 2.2, and verified by Al
or under DEC-029 before Al moves it to `testdata/fixtures/`. The USTRY series is the stored rows
from 29 November to 1 December 2026; which ledgers it starts and ends at is fixed when it is
drafted. **No marker code is written before both exist in `testdata/fixtures/`.**

**For the contract, under DEC-003:** `GET /asset/{assetId}/history` gains a list of events, each
with its entry bracket, its exit bracket or `ongoing`, `openAtStart`, and the gap of point 6.
Whether the gap is carried as seconds, as a flag over G, or as both is a contract detail, settled
with the contract change and not here. The version bumps as a minor change, and the mocks are
regenerated.

**For the frontend:** an event is drawn as a span between brackets, never as a point. A bracket
wider than G is shown as uncertain, not narrowed. `openAtStart` and `ongoing` are shown as open
ends, not as dates. The dashboard is a teammate's; this list is what the handoff names.

**For the engine version:** not decided here. If markers are computed at request time from stored
rows and nothing is stored, the code that computes a stored row has not changed and
`internal/domain.MethodologyVersion` stays `1.0.8-draft`, as DEC-014 section 10.2 found for
`/exposures`.

## 6. Not decided by this record

1. The two items marked [OWNER TO CHOOSE] in section 4. **Decided 2026-12-02, section 4.1.**
2. Whether the 29 November USTRY blip is a scan artifact. It is a question about the scanner, and
   the answer changes no rule here.
3. The production history the markers will be computed over (sheet item E4), and the `degraded`
   health of production (E5).
4. Everything else about the Deliverable 3 feed: its format, its cadence, and which assets it
   covers.

## 7. Evidence this record relies on

- `docs/funding/sow-2-d2-week2-01-collapse-definition-decision-sheet.md` section 1, measured on
  the local store on 1 December 2026.
- `docs/evidences/2026-12-01-blend-exposure-sprint-start/`, for the 1 December USTRY series and
  the six and a half hour gap before it.

## 8. Amendment history

This record is append-only from its first commit. An amendment adds a row here and text below the
section it concerns, and no earlier sentence is edited or deleted.

| Date | Amendment |
| --- | --- |
| 2026-12-01 | Drafted, PROPOSED |
| 2026-12-02 | Accepted by Al |
| 2026-12-02 | Section 4 items 1 and 2 decided by Al: item 1 option a, item 2 the run restarts. Section 4.1 added |
| 2026-12-03 | Section 1.1 added at Al's instruction: the designed fixture of point 10 holds three series and 53 readings |
| 2026-12-03 | Section 4.7 added: Al confirmed that item 3's asymmetry between the entry and exit brackets is intended |
