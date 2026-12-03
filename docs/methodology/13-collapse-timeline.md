# Keel: The Collapse Timeline

**Methodology version:** 1.5.0-draft
**Status:** RATIFIED by Al, 3 December 2026, at `1.5.0-draft` (DEC-014 section 10.2). Transcribes DEC-030 (ACCEPTED,
2026-12-02), including its section 4 as settled in section 4.1, and since 3 December 2026, in
section 11, DEC-031 (ACCEPTED, 2026-12-03), cited as "DEC-031 point n" and "DEC-031 4.n". Written by Claude under
DEC-026 section 2.3. A sentence that states a rule cites the point of DEC-030 that states it,
as "DEC-030 point n" for section 1 and "DEC-030 4.n" for the items of section 4. Two other
kinds of source are cited by name where they appear: a methodology file (`09`, `11`) and the
contract (DEC-003, `docs/api/keel-openapi.yaml`). A sentence that only explains cites nothing.

There is no `[OWNER TO CHOOSE]` in this file. DEC-030 leaves two things to other records,
and section 9 names them.

Keel's history is a series of readings, each with a band (`09-flags-and-bands.md`). A reader
looking at that series wants to know when an asset's market could not carry a trade, for how
long, and how sure Keel is of those dates. This file defines the one event that answers that,
a **collapse**, and how its start and end are dated. It is the definition Deliverable 2 of
SOW 2 asks for before its markers are built.

It changes no flag, no threshold and no band (DEC-030, header). It introduces three constants,
`N`, `T` and `G`, all chosen and not calibrated.

---

## 1. The series

A **series** is the stored readings of one asset under one `data_source` and one
`methodology_version`, ordered by ledger. Events are computed per series, and an event never
crosses a data source or a methodology version (DEC-030 point 1).

So a band that changes because the methodology changed is never read as a market event, and an
`offers-implied` reconstruction is never joined to direct `horizon` readings.

## 2. A collapsed reading

```
collapsed(reading)  ⇔  reading.band == CRITICAL
```

Nothing else is read (DEC-030 point 2). A band is `CRITICAL` exactly when a CRITICAL tier flag
is triggered (`09` section 5), and a triggered flag is a fact whatever else on that reading is
unevaluated, so a reading with `bandConfidence = partial` needs no separate rule (DEC-030
point 2).

A reading that is not collapsed is called **clean** below. Clean means only "not CRITICAL"; a
clean reading may be `HIGH`.

## 3. Constants

| Name | Value | Meaning | Source |
|---|---|---|---|
| `N` | 4 | clean readings needed, at least, to close an event | DEC-030 point 4 |
| `T` | 1 hour | time the clean readings must span, at least, to close an event | DEC-030 point 4 and 4.1 item 1 |
| `G` | 1 hour | an interval between consecutive readings longer than this is a **long gap** | DEC-030 point 6 |

All three are chosen, not calibrated (DEC-030 points 4 and 6). Times are ledger close times
(`ledger_closed_at`), never the time a reading was stored.

## 4. Entry

An event opens at the first collapsed reading of a series that is not already inside an event
(DEC-030 point 3). One collapsed reading is enough.

**Why one reading.** `11-limitations.md` principle 1: in every ambiguous case the reading with
the higher risk is chosen. A timeline exists to show the warning before an attack, and a rule
that waits for a second reading hides the shortest warnings.

## 5. Exit

An event closes only on evidence of clean readings (DEC-030 point 4, settled by 4.1):

1. After the last collapsed reading, the clean readings form a **run**.
2. If the interval between two consecutive clean readings is longer than `G`, the run restarts:
   the later reading becomes the first reading of a new run (DEC-030 4.1 item 2).
3. The event closes at the first reading at which the current run holds **at least `N`
   readings** and **at least `T`** lies between the run's first reading and that reading
   (DEC-030 4.1).
4. A collapsed reading before that ends the run. The event continues and the count starts
   again at the next clean reading (DEC-030 point 4).

`T` is measured across the clean readings only. The time between the last collapsed reading
and the first clean one does not count towards it (DEC-030 4.1 item 1), because that interval
holds no reading and proves nothing about the state inside it.

**What this costs, stated.** At the median cadence of 15 minutes, four clean readings span
45 minutes, so a typical exit needs five clean readings (DEC-030 4.1 item 1). A collapse
therefore reads somewhat longer than the market it describes. That is the conservative
direction (`11` principle 1).

**Band changes that do not end an event.** A reading that leaves `CRITICAL` without closing the
event, for example `CRITICAL` to `HIGH` and back, does not affect the event (DEC-030 4.6).

## 6. Markers are brackets

A reading proves the state only at its own ledger. So every marker carries two readings, not
one date (DEC-030 point 5):

| Marker | `afterLedger` | `atLedger` |
|---|---|---|
| Entry | the last reading before the event, which is clean | the first collapsed reading |
| Exit | the last collapsed reading of the event | the first reading of the run that closed it (section 5) |

Each ledger is given with its close time. The collapse began somewhere after `afterLedger` and
by `atLedger`, and the width of that interval is how precisely Keel knows the date.

**When the closing run restarted after a long gap**, the exit bracket still reaches back to the
last collapsed reading. The clean readings before the gap lie inside the bracket, because the
gap left the state after them unknown (DEC-030 4.1).

Under `openAtStart` an entry has no `afterLedger`, and under `ongoing` there is no exit marker
(section 8).

## 7. Gaps inside an event

A long gap inside an event is noted and never treated as an exit (DEC-030 point 6). An exit
needs evidence of clean readings, and a gap is evidence of nothing.

**Inside an event** spans from the entry's `atLedger` to the exit's `atLedger`, or to the last
reading of the series if the event is ongoing (DEC-030 4.3). The entry bracket is outside it,
because that interval is already shown by the bracket. Under section 5 the clean readings and
any gap before a restarted run lie inside the event, so such a gap is recorded here.

Each event carries the longest interval between consecutive readings inside it, and whether
that interval is longer than `G` (DEC-030 point 6). Whether the contract carries the seconds,
the flag or both is settled with the contract change, not here (DEC-030 section 5). The
contract carries both, `longestGapSeconds` and `longGap` (DEC-003 section 17.6 point 2).

## 8. The ends of a series

The ends of a series are marked, never dated (DEC-030 point 7):

- **Open at the start.** When an event's first collapsed reading is the first reading of the
  series, the event carries `openAtStart: true` and its entry has no `afterLedger`. The first
  stored reading is where Keel's history starts, not where the collapse started.
- **Ongoing.** When an event is not closed by the last reading of the series, it carries
  `ongoing: true` and no exit marker.
- **A methodology version boundary** ends a series in the same way (DEC-030 points 1 and 7).
  An event still open at the last reading under one version is `ongoing` in that series, and
  the series under the next version starts afresh.

## 9. Where events are computed, and what they are used for

- **On stored readings, never on downsampled buckets** (DEC-030 point 8). `/history` buckets
  points by `resolution` when a window is asked for, and a one-reading event would disappear
  inside an hourly bucket.
- **Over the whole series, not over the window** (DEC-030 4.4). When `/history` is asked for a
  window, events are computed over the whole stored series and the events that overlap the
  window are returned. Computing them inside the window would mark an event that began before
  it as `openAtStart`, which section 8 exists to prevent.
- **The Deliverable 3 feed announces the same events** (DEC-030 point 9). It publishes the entry
  of an event at the reading that opens it and the exit only when the exit qualifies under
  section 5, so an exit is announced at least `T` after the first reading of the closing run.
  Both announcements carry the brackets of section 6, so the feed and the timeline give the
  same dates (DEC-030 4.5). Other band changes, including those of DEC-030 4.6, are published
  as plain transitions. **So is every band change into or out of `CRITICAL`:** every
  transition is published and none is suppressed (DEC-031 point 3, section 11.2), so the
  reading that opens an event is announced twice, as a transition and as a collapse entry, and
  a consumer that wants only collapses narrows the feed by kind.

**Left to other records.** The shape of the `/history` response is a contract change under
DEC-003 (DEC-030 section 5). The feed's format, cadence and asset list are not decided by
DEC-030 (its section 6 item 4).

## 10. What this does not establish

- That a collapse caused or preceded any loss. An event says the book could not carry a trade
  at the stated readings, nothing more.
- The precise time an event began or ended. The bracket is the claim; a single date inside it
  is not.
- Whether a one-reading event is a market event or an artifact of one scan pass. DEC-030
  section 3 records the case against entering on one reading, and section 6 item 2 leaves the
  29 November 2026 USTRY reading undiagnosed. Such an event is published, by design.
- Anything about readings Keel did not take. A series with long gaps has events whose brackets
  are wide, and the width is shown, not narrowed.

## 11. Band transitions and their delivery

Added on 3 December 2026 under DEC-031. The feed and the stream of SOW 2 Deliverable 3 publish
what this section defines, beside the collapse events of sections 4 to 8 (DEC-030 point 9).

### 11.1 What a transition is

```
transition(r_prev, r)  ⇔  r_prev and r are consecutive readings of one series
                          AND r_prev.band ≠ r.band
```

The series is section 1's: one asset, one `data_source`, one `methodology_version`, ordered by
ledger (DEC-031 point 1). A transition never pairs readings of two series, so a methodology
version boundary is never a transition. It is dated by the pair, `r_prev` and `r`, each with its
ledger and close time: a bracket, as in section 6, because the change happened somewhere between
the two readings (DEC-031 point 1).

**Only `horizon` series are published** (DEC-031 point 2). Reconstructions are history, not
news.

### 11.2 What is published

Every transition, and every collapse entry and exit of sections 4 and 5 (DEC-031 point 3).
None is suppressed as noise: a transition that reverses on the next reading is still two
transitions. A consumer narrows them by asset and by kind; the publisher does not choose for
the consumer which warnings matter (`11-limitations.md` principle 1).

A collapse entry is announced at the reading that opens the event, and an exit at the reading at
which it qualifies (section 9). A reading that leaves `CRITICAL` without closing an event is
published as a plain transition and does not end the event (DEC-030 4.6).

### 11.3 The delivery clock

```
delivery(transition) = emittedAt − r.ledgerClosedAt   ≤ 900 seconds
```

`r` is the later reading of the transition, and `emittedAt` is the moment the API first emits it
(DEC-031 point 4 and 4.1). The clock starts at the ledger close, not at the moment the reading was
stored, so a scanner that reads a book and stores it late shows as a late delivery rather than
disappearing from the measure. It does not start at the change in the market, which no reading
can date (DEC-031 section 3).

**"Every transition observed during the sprint"** is every transition whose `r` closed between
2026-11-21T00:00:00Z and 2026-12-18T23:59:59Z. Those before the stream went live are delivered by
replay from recorded history, and the evidence states for each one whether it was delivered live
or replayed (DEC-031 4.3).

**What the API adds, and what it cannot.** The API reads the store and never writes it, so it
cannot record when it published; `emittedAt` exists in the stream event and in a client's log of
it, and nowhere else (DEC-031 4.1). It polls the store at a fixed interval, which bounds what it
adds after `computedAt` (DEC-031 4.2).

### 11.4 What this does not establish

- How fresh the newest reading is at any moment. That is NFR-1, a property of the scan cadence,
  and a separate question (DEC-031 section 6 item 3).
- That a transition is a market event. A change on one reading may reverse on the next; it is
  published as observed.

## Version history

| Version | Change |
|---|---|
| 1.4.0-draft | Written, 2 December 2026, as the transcription of DEC-030 under DEC-026. New definition: the collapse event, its entry and exit rules, its bracketed markers, its gaps and its marked ends. **The set moved to 1.4.0-draft together** under DEC-014 section 10 (section 10.3). The engine version stays `1.0.8-draft`: no code computes events yet |
| 1.5.0-draft | Section 11 added, 3 December 2026, as the transcription of DEC-031 under DEC-026. New definition: the band transition, what is published, and the delivery clock of SOW 2 Deliverable 3. **The set moved to 1.5.0-draft together** under DEC-014 section 10 (section 10.4). The engine version stays `1.0.8-draft`: no code computes transitions yet. **Aligned before ratification, 3 December 2026:** section 9 now says that a band change into or out of `CRITICAL` is also published as a transition, as section 11.2 and DEC-031 point 3 already said, and section 7 names the members the contract chose (DEC-003 section 17.6 point 2). Both sentences transcribe accepted records and change no definition, so the version does not move (DEC-014 section 10) |
