# Fixture: the collapse timeline, designed series

**Status:** **Verified by hand by Al on 3 December 2026** (DEC-026 section 2.2; Al chose this
over DEC-029 on 3 December 2026). Every row of "Expected events" and "Expected windows" was
recomputed from the input tables and the rules quoted below: 103 fields, **0 differences**.
E2 to E9 and W1 to W4 were traced by Al; E1 was worked jointly with Claude as the teaching
example. The record is `collapse-timeline-hand-verification.md`. Marker code may be written
only once this file **and** the USTRY series (`collapse-timeline-ustry-draft.md`) are both in
`testdata/fixtures/` (DEC-030 section 5, "before both exist", and the ordering rule in
`CLAUDE.md`). Moving this file alone is not enough. The status line of the draft, verbatim: "DRAFT, UNVERIFIED. Not a fixture and
never read by code (P2-29)."
**Series D, verified by hand by Al on 3 December 2026, without an example.** Added after the
verification above, at Al's instruction, because three rules were exercised only in E1, which
Claude worked as the example. The input was written first; Al computed E10 from it alone, and
Claude then wrote the expected values from the rule. Compared: 9 fields, **0 differences**.
Al stated one assumption, that D1 to D12 are one whole series; that is this file's input.
**MethodologyVersion:** 1.4.0-draft (`docs/methodology/13-collapse-timeline.md`)
**Source:** SYNTHETIC. Every reading below is invented to exercise one rule. None is an
on-chain reading. The ledgers are not real ledgers: they are `100000 + 12 × minutes` from
00:00, so 15 minutes is always 180 ledgers, which keeps them checkable by hand.
**Written by:** Claude, under DEC-026, on 2 December 2026, from DEC-030 as accepted and settled
on 2 December 2026 (its section 4.1) and from `13` as drafted the same day.
**Amended:** 3 December 2026, by Claude at Al's instruction. Added series C, events E8 and E9,
the windows, and the contract rules of DEC-003 section 17 as accepted on 2 December 2026. The
verifier list now records what is settled and where. Window W4 added the same day, after
DEC-003 section 17.7. **Series A and B, and events E1 to E7, are unchanged**, so the example
`HistoryCollapseTimeline` built from series A (DEC-003 17.2) does not move.
**Size:** three series of the first asset, 53 readings, and series D of a second asset (12 readings, added 3 December 2026), where DEC-030 point 10 estimated one series of about 15.
DEC-030 section 1.1 records why.
**The second fixture of DEC-030 point 10**, the real USTRY readings of 29 November to
1 December 2026, is a separate file: `collapse-timeline-ustry-draft.md`, drafted by Claude on
3 December 2026 from the local store and not yet verified.

**What this file is.** Three series of one synthetic asset, written so that every rule of `13`,
and the window and gap rules of DEC-003 section 17, are exercised at least once, with the
events and windows a function must return and every step that leads to them. The expected
values are the ones a function must meet. They are never adjusted to match code. What is not
exercised is listed under "Rules exercised".

---

## Rules applied, quoted from `13` and DEC-003 section 17

```
series        one asset, one data_source, one methodology_version,
              ordered by ledger; events never cross series            13 §1
collapsed(r)  ⇔  r.band == CRITICAL                                   13 §2
N = 4,  T = 1 hour,  G = 1 hour                                       13 §3

entry   the first collapsed reading not already inside an event       13 §4
run     the clean readings after the last collapsed reading;
        it restarts at r(i) when  time(r(i)) − time(r(i−1)) > G
        and both are clean                                            13 §5.2
exit    at the first reading where  count(run) ≥ N
        AND  time(that reading) − time(run's first reading) ≥ T       13 §5.3
        a collapsed reading before that ends the run                  13 §5.4

entry marker   afterLedger = last reading before it,
               atLedger    = the first collapsed reading              13 §6
exit marker    afterLedger = last collapsed reading of the event,
               atLedger    = first reading of the run that closed it  13 §6
inside         from the entry's atLedger to the exit's atLedger,
               or to the last reading of the series if ongoing        13 §7
longestGap     the largest interval between consecutive readings
               inside; longGap = longestGap > G                       13 §7
openAtStart    first collapsed reading is the series' first reading:
               no entry afterLedger                                   13 §8
ongoing        not closed by the series' last reading: no exit        13 §8

longestGap     null when one reading lies inside; longGap then false   DEC-003 17.3 point 2
extent         from the entry's afterLedger (its atLedger under
               openAtStart) to the exit's atLedger (the series'
               last reading if ongoing)                                DEC-003 17.6 point 1, 17.7
window         returns every event whose extent overlaps it            DEC-003 17.6 point 1
```

"Qualifies at" below is the reading at which the exit condition is first met. It is the
moment the Deliverable 3 feed announces the exit (`13` section 9), and `/history` carries it
as `exitQualifiedLedgerSeq` (DEC-003 17.6 point 3).

---

## Input

One asset. Times are ledger close times, UTC, on a synthetic day. Interval is minutes since the
previous reading of the same series.

### Series A: `data_source = horizon`, `methodology_version = vA`

| Reading | Ledger | Time | Band | Interval |
|---|---:|---|---|---:|
| A1 | 100000 | 00:00 | CRITICAL | |
| A2 | 100180 | 00:15 | CRITICAL | 15 |
| A3 | 100360 | 00:30 | HIGH | 15 |
| A4 | 100540 | 00:45 | CRITICAL | 15 |
| A5 | 100720 | 01:00 | LOW | 15 |
| A6 | 100900 | 01:15 | LOW | 15 |
| A7 | 101080 | 01:30 | MEDIUM | 15 |
| A8 | 101260 | 01:45 | LOW | 15 |
| A9 | 101440 | 02:00 | LOW | 15 |
| A10 | 101620 | 02:15 | CRITICAL | 15 |
| A11 | 102880 | 04:00 | CRITICAL | 105 |
| A12 | 103060 | 04:15 | LOW | 15 |
| A13 | 103240 | 04:30 | LOW | 15 |
| A14 | 104320 | 06:00 | LOW | 90 |
| A15 | 104500 | 06:15 | LOW | 15 |
| A16 | 104680 | 06:30 | LOW | 15 |
| A17 | 104860 | 06:45 | LOW | 15 |
| A18 | 105040 | 07:00 | LOW | 15 |
| A19 | 105220 | 07:15 | CRITICAL | 15 |
| A20 | 106480 | 09:00 | LOW | 105 |
| A21 | 106660 | 09:15 | LOW | 15 |
| A22 | 106840 | 09:30 | LOW | 15 |
| A23 | 107020 | 09:45 | LOW | 15 |
| A24 | 107200 | 10:00 | LOW | 15 |
| A25 | 107380 | 10:15 | CRITICAL | 15 |
| A26 | 107560 | 10:30 | LOW | 15 |
| A27 | 107740 | 10:45 | LOW | 15 |

### Series B: `data_source = horizon`, `methodology_version = vB`

Same asset, same data source, the next methodology version. It starts after series A ends.

| Reading | Ledger | Time | Band | Interval |
|---|---:|---|---|---:|
| B1 | 107920 | 11:00 | CRITICAL | |
| B2 | 108100 | 11:15 | CRITICAL | 15 |
| B3 | 108280 | 11:30 | LOW | 15 |
| B4 | 108460 | 11:45 | LOW | 15 |
| B5 | 108640 | 12:00 | LOW | 15 |
| B6 | 108820 | 12:15 | LOW | 15 |
| B7 | 109000 | 12:30 | LOW | 15 |
| B8 | 109180 | 12:45 | CRITICAL | 15 |
| B9 | 109420 | 13:05 | LOW | 20 |
| B10 | 110140 | 14:05 | LOW | 60 |
| B11 | 110320 | 14:20 | LOW | 15 |
| B12 | 110500 | 14:35 | LOW | 15 |
| B13 | 110680 | 14:50 | CRITICAL | 15 |
| B14 | 111040 | 15:20 | LOW | 30 |
| B15 | 111400 | 15:50 | LOW | 30 |
| B16 | 111760 | 16:20 | LOW | 30 |
| B17 | 112120 | 16:50 | LOW | 30 |

### Series C: `data_source = offers-implied`, `methodology_version = vB`

Same asset, the same methodology version as series B, a second data source (`01-data-sources.md`
section 1.4). Its readings fall between series B's in time, on ledgers of their own, so the two
series overlap. Interval is still minutes since the previous reading of series C.

| Reading | Ledger | Time | Band | Interval |
|---|---:|---|---|---:|
| C1 | 107800 | 10:50 | LOW | |
| C2 | 108040 | 11:10 | LOW | 20 |
| C3 | 108940 | 12:25 | CRITICAL | 75 |
| C4 | 109120 | 12:40 | LOW | 15 |
| C5 | 109300 | 12:55 | LOW | 15 |
| C6 | 109480 | 13:10 | LOW | 15 |
| C7 | 109660 | 13:25 | LOW | 15 |
| C8 | 109840 | 13:40 | LOW | 15 |
| C9 | 110200 | 14:10 | CRITICAL | 30 |

### Series D: a second synthetic asset, `data_source = horizon`, `methodology_version = vB`

A different asset, so series D shares no series key with A, B or C, and no window below is
tested against it. Added on 3 December 2026 to exercise, in a case Al computes without an
example, the three rules that only E1 exercised: a non-CRITICAL band inside an event does not
close it, a collapsed reading resets the run, and MEDIUM is clean. Ledgers follow the same
synthetic rule, `100000 + 12 × minutes`. Two assets read at the same ledger is ordinary.

| Reading | Ledger | Time | Band | Interval |
|---|---:|---|---|---:|
| D1 | 100000 | 00:00 | LOW | |
| D2 | 100180 | 00:15 | CRITICAL | 15 |
| D3 | 100360 | 00:30 | MEDIUM | 15 |
| D4 | 100540 | 00:45 | HIGH | 15 |
| D5 | 100720 | 01:00 | LOW | 15 |
| D6 | 100900 | 01:15 | CRITICAL | 15 |
| D7 | 101080 | 01:30 | MEDIUM | 15 |
| D8 | 101260 | 01:45 | MEDIUM | 15 |
| D9 | 101440 | 02:00 | HIGH | 15 |
| D10 | 101620 | 02:15 | MEDIUM | 15 |
| D11 | 101800 | 02:30 | LOW | 15 |
| D12 | 101980 | 02:45 | LOW | 15 |

Its expected event is E10 below. Al computed it from this table before the expected values
were written.

---

## Expected events

| Event | Series | openAtStart | Entry after | Entry at | Exit after | Exit at | ongoing | Qualifies at | longestGap (s) | longGap |
|---|---|---|---|---|---|---|---|---|---:|---|
| E1 | A | true | absent | A1 100000 00:00 | A4 100540 00:45 | A5 100720 01:00 | false | A9 02:00 | 900 | false |
| E2 | A | false | A9 101440 02:00 | A10 101620 02:15 | A11 102880 04:00 | A14 104320 06:00 | false | A18 07:00 | 6300 | true |
| E3 | A | false | A18 105040 07:00 | A19 105220 07:15 | A19 105220 07:15 | A20 106480 09:00 | false | A24 10:00 | 6300 | true |
| E4 | A | false | A24 107200 10:00 | A25 107380 10:15 | absent | absent | true | absent | 900 | false |
| E5 | B | true | absent | B1 107920 11:00 | B2 108100 11:15 | B3 108280 11:30 | false | B7 12:30 | 900 | false |
| E6 | B | false | B7 109000 12:30 | B8 109180 12:45 | B8 109180 12:45 | B9 109420 13:05 | false | B12 14:35 | 1200 | false |
| E7 | B | false | B12 110500 14:35 | B13 110680 14:50 | B13 110680 14:50 | B14 111040 15:20 | false | B17 16:50 | 1800 | false |
| E8 | C | false | C2 108040 11:10 | C3 108940 12:25 | C3 108940 12:25 | C4 109120 12:40 | false | C8 13:40 | 900 | false |
| E9 | C | false | C8 109840 13:40 | C9 110200 14:10 | absent | absent | true | absent | null | false |
| E10 | D | false | D1 100000 00:00 | D2 100180 00:15 | D6 100900 01:15 | D7 101080 01:30 | false | D11 02:30 | 900 | false |

Nine events: four in series A, three in series B, two in series C. No other reading opens an
event.

Series D, of the second asset, holds one event, E10. D12 opens nothing.

---

## Worked steps

### E1: open at the start, a band change inside, a reset, and T binding

- **A1** is CRITICAL and is the first reading of series A. E1 opens, `openAtStart: true`, no
  entry `afterLedger`, entry `atLedger` A1 (`13` §4, §8).
- **A2** CRITICAL: inside E1, nothing changes.
- **A3** HIGH: clean, so a run starts, `{A3}`, count 1. The band left CRITICAL, but one reading
  does not close an event; the feed publishes it as a plain transition (`13` §5, last paragraph).
- **A4** CRITICAL: the run ends before reaching N. E1 continues (`13` §5.4).
- **A5** LOW: a new run `{A5}`, count 1, span 0.
- **A6** LOW: count 2, span 01:15 − 01:00 = 15 min.
- **A7** MEDIUM: clean (only CRITICAL is collapsed, `13` §2). Count 3, span 30 min.
- **A8** LOW: count 4, span 45 min. N is met, T is not (45 < 60). E1 stays open.
- **A9** LOW: count 5, span 60 min. 60 ≥ 60 and 5 ≥ 4. **E1 closes; it qualifies at A9.**
- Exit marker: `afterLedger` = the last collapsed reading, A4; `atLedger` = the first reading of
  the closing run, A5.
- Inside E1 = A1 to A5. Intervals A1→A2, A2→A3, A3→A4, A4→A5 are 15 min each. longestGap
  900 s, not over G.

**What this case catches.** A3 to A4 shows a CRITICAL reading resets the count. A8 shows four
clean readings at a 15 minute cadence span only 45 minutes, so T, measured across the clean
readings (DEC-030 4.1 item 1), needs a fifth.

### E2: a long gap inside an event, and a run that restarts after a gap

- **A10** CRITICAL, E1 is closed: E2 opens. Entry `afterLedger` A9, `atLedger` A10.
- **A11** CRITICAL, 105 minutes after A10. A gap inside an event is noted, not an exit (`13` §7).
- **A12** LOW: run `{A12}`, count 1. **A13** LOW: count 2, span 15 min.
- **A14** LOW, 90 minutes after A13. 90 > 60 = G and both are clean, so **the run restarts**:
  `{A14}`, count 1 (`13` §5.2). Without the restart, A14 would already be the third reading of a
  run spanning 105 min.
- **A15** count 2, span 15. **A16** count 3, span 30. **A17** count 4, span 45: T not met.
- **A18** count 5, span 06:00 to 07:00 = 60 min. **E2 closes; it qualifies at A18.**
- Exit marker: `afterLedger` = A11, the last collapsed reading. `atLedger` = A14, the first reading
  of the run that closed it, **not A12**. A12 and A13 lie inside the bracket because the gap after
  them left the state unknown (`13` §6, last paragraph).
- Inside E2 = A10 to A14. Intervals: A10→A11 105 min, A11→A12 15, A12→A13 15, A13→A14 90.
  longestGap = 105 min = **6300 s**, over G: **true**.

### E3: a gap before the first clean reading does not count towards T

- **A19** CRITICAL: E3 opens. Entry `afterLedger` A18, `atLedger` A19.
- **A20** LOW, 105 minutes after A19. The run starts here, `{A20}`. The restart rule of `13` §5.2
  applies between two clean readings, and A19 is not clean, so there is nothing to restart.
- **A21** count 2, **A22** count 3, **A23** count 4, span 09:00 to 09:45 = 45 min. T is not met.
- **A24** count 5, span 60 min. **E3 closes; it qualifies at A24.**
- Exit marker: `afterLedger` A19, `atLedger` A20. Both markers of E3 have A19 as their collapsed
  reading, because E3 holds only one collapsed reading.
- Inside E3 = A19 to A20: one interval, 105 min. longestGap **6300 s**, over G: **true**.

**What this case catches.** This is the rule DEC-030 4.1 item 1 chose. Under option b, which
measured T from the last collapsed reading, A23 would have closed E3: 07:15 to 09:45 is
150 minutes and the count is 4. Under the rule taken it closes at A24. A function that closes E3
at A23 has implemented the rejected option. Its brackets are the same under both options, so
only the qualifying reading shows the difference (verifier item 2).

### E4: ongoing at the end of a series

- **A25** CRITICAL: E4 opens. Entry `afterLedger` A24, `atLedger` A25.
- **A26** LOW count 1, **A27** LOW count 2. A27 is the last reading of series A.
- E4 is not closed: `ongoing: true`, no exit marker, no qualifying reading (`13` §8).
- Inside E4 = A25 to A27, the last reading of the series. Intervals 15, 15. longestGap 900 s.

**What this case catches.** Series B is the next methodology version. E4 does not continue into
it and is not closed by B's clean readings, because an event never crosses a methodology version
(`13` §1, §8).

### E5: a methodology boundary starts a new series

- **B1** CRITICAL and the first reading of series B. **E5 opens with `openAtStart: true`**. It is
  a new event, not E4 resumed: E4 stays ongoing in series A.
- **B2** CRITICAL. **B3** to **B7** LOW, every 15 min: count 5 at B7, span 11:30 to 12:30 = 60
  min. **E5 closes; it qualifies at B7.**
- Exit marker: `afterLedger` B2, `atLedger` B3. Inside B1 to B3: 15, 15. longestGap 900 s.

### E6: a gap of exactly G does not restart the run

- **B8** CRITICAL: E6 opens. Entry `afterLedger` B7, `atLedger` B8.
- **B9** LOW: run `{B9}`, count 1.
- **B10** LOW, 60 minutes after B9. 60 is not greater than 60, so **no restart** (`13` §3: longer
  than G). Count 2, span 60 min. T is met, N is not (2 < 4).
- **B11** count 3, span 75. **B12** count 4, span 13:05 to 14:35 = 90 min. **E6 closes; it
  qualifies at B12.**
- Exit marker: `afterLedger` B8, `atLedger` B9. Inside E6 = B8 to B9: one interval, 20 min.
  longestGap **1200 s**, not over G.

**What this case catches.** The boundary of G. A function using `≥ G` restarts the run at B10,
so the run holds only B10, B11 and B12 when B13 arrives, B13 ends it, and the event continues.
Series B then holds two events, not three: E5, and one event from B8 that closes at B17 with
exit `afterLedger` B13 and `atLedger` B14. This case also shows that the 60 minute interval
B9→B10 lies after the exit's `atLedger`, so it is outside the event and is not E6's longestGap
(`13` §7).

### E7: N binding when the cadence is slow

- **B13** CRITICAL: E7 opens. Entry `afterLedger` B12, `atLedger` B13.
- **B14** LOW count 1. **B15** count 2. **B16** count 3, span 15:20 to 16:20 = 60 min: T is met,
  N is not.
- **B17** count 4, span 90 min. **E7 closes; it qualifies at B17.**
- Exit marker: `afterLedger` B13, `atLedger` B14. Inside B13 to B14: 30 min. longestGap 1800 s.

**What this case catches.** With readings 30 minutes apart, T is reached on the third clean
reading and N decides. Together with E1, both halves of the AND in `13` §5.3 bind once. E7 also
closes on the last reading of its series, so a function that does not test the exit condition
on a series' last reading reports it as ongoing.

### E8: an entry bracket longer than G lies outside the event

- **C1** LOW and **C2** LOW, the first two readings of series C. No event, so E8 below is not
  `openAtStart`.
- **C3** CRITICAL, 75 minutes after C2. E8 opens. Entry `afterLedger` C2, `atLedger` C3. The
  entry bracket is 75 minutes wide, over G.
- **C4** LOW: run `{C4}`, count 1. **C5** count 2, span 15. **C6** count 3, span 30. **C7**
  count 4, span 45: N is met, T is not.
- **C8** count 5, span 12:40 to 13:40 = 60 min. **E8 closes; it qualifies at C8.**
- Exit marker: `afterLedger` C3, `atLedger` C4.
- Inside E8 = C3 to C4: one interval, 15 min. longestGap **900 s**, not over G. The 75 minute
  interval C2→C3 is the entry bracket, which is outside the event (`13` §7).

**What this case catches.** In every event of series A and B the entry bracket is 15 minutes,
so a function that measures the event from the entry's `afterLedger` passes them all. Here it
reports 4500 s and `longGap: true`. Under option b E8 would qualify at C7 (12:25 to 13:25 is
60 minutes and the count is 4), with the same brackets.

### E9: an event that opens on the last reading of a series

- **C9** CRITICAL, 30 minutes after C8, and the last reading of series C. E8 closed at C8, so
  E9 opens. Entry `afterLedger` C8, `atLedger` C9.
- No reading follows: `ongoing: true`, no exit marker, no qualifying reading (`13` §8).
- Inside E9 = C9 to the last reading of the series, which is C9 itself. One reading, no
  interval: `longestGapSeconds` is **null** and `longGap` is **false** (DEC-003 17.3 point 2).

**What this case catches.** The null of the contract, which no other event reaches, and an
event whose entry is the series' last reading. A function that starts the event at the entry's
`afterLedger` reports 1800 s here.

### E10: three clean bands inside an event, a reset, and MEDIUM counted

- **D1** LOW, the first reading of series D. No event.
- **D2** CRITICAL: E10 opens, not `openAtStart`. Entry `afterLedger` D1, `atLedger` D2.
- **D3** MEDIUM, **D4** HIGH, **D5** LOW: all clean (`13` §2). Run `{D3, D4, D5}`, count 3,
  span 30. The band has left CRITICAL for three readings and E10 is still open (`13` §5).
- **D6** CRITICAL: the run ends at count 3 (`13` §5.4). E10 continues.
- **D7** MEDIUM run `{D7}` count 1, **D8** MEDIUM count 2 span 15, **D9** HIGH count 3 span 30,
  **D10** MEDIUM count 4 span 45: N is met, T is not.
- **D11** LOW count 5, span 01:30 to 02:30 = 60 min. **E10 closes; it qualifies at D11.**
- Exit marker: `afterLedger` D6, `atLedger` D7.
- Inside E10 = D2 to D7: five intervals of 15 min. longestGap 900 s, not over G. D1→D2 is the
  entry bracket, outside.
- **D12** LOW, after the close: nothing opens.

**What this case catches.** Each wrong reading of the three rules gives a different result
here. A function that closes an event when the band leaves CRITICAL closes E10 at D3. One that
does not reset the run at D6 counts D3, D4, D5, D7 and closes at D7 (span 00:30 to 01:30 = 60,
count 4). One that treats MEDIUM as collapsed never reaches count 4 after D10 and reports E10
as ongoing; one that treats HIGH as collapsed does the same after D9. Al computed this case
without an example (header).

### Series C as a whole: the key of a series is both fields

Series C shares series B's methodology version and overlaps it in time. Only its data source
differs. So:

- A function that keys a series on the asset and `methodology_version` only merges B and C.
  The merged readings hold two events where this file expects five (E5 to E9). The first of them is not `openAtStart`, because C1 (10:50) precedes B1 (11:00), and it
  closes at B10 with exit `afterLedger` B8 and `atLedger` C5.
- A function that sorts all readings by ledger and starts a new series whenever the key changes
  between consecutive readings, instead of grouping by the key, cuts B and C into many short
  series, and nearly every event it finds is both `openAtStart` and `ongoing`.

Series A and B, which follow each other in time, cannot tell these functions from a correct
one. Series C can.

---

## Expected windows

A window returns every event whose extent overlaps it (DEC-003 17.6 point 1). The extent runs
from the entry's `afterLedger`, or its `atLedger` under `openAtStart`, to the exit's
`atLedger`, or to the last reading of its series when the event is ongoing (DEC-003 17.7).

### Extent of every event

| Event | From | To |
|---|---|---|
| E1 | A1 100000 (`openAtStart`, so the entry's `atLedger`) | A5 100720 |
| E2 | A9 101440 | A14 104320 |
| E3 | A18 105040 | A20 106480 |
| E4 | A24 107200 | A27 107740, the last reading of series A (ongoing) |
| E5 | B1 107920 (`openAtStart`) | B3 108280 |
| E6 | B7 109000 | B9 109420 |
| E7 | B12 110500 | B14 111040 |
| E8 | C2 108040 | C4 109120 |
| E9 | C8 109840 | C9 110200, the last reading of series C (ongoing) |

### Windows

The windows are tested against all three series. If `/history` serves one series per request,
the conformance test sends each window for each series, and the union is the list below. No
window bound equals the edge of any extent, so the result does not depend on whether the bounds
are inclusive, which is the contract's to say.

| Window | From | To | Events returned |
|---|---|---|---|
| W1 | 108400 11:40 | 108580 11:55 | E8 |
| W2 | 100900 01:15 | 101260 01:45 | none |
| W3 | 107500 10:25 | 107620 10:35 | E4 |
| W4 | 107800 10:50 | 107860 10:55 | none |

- **W1** lies inside E8's entry bracket (C2 108040 to C3 108940) and holds no reading of
  series C. E8's extent overlaps it. E5 ends at 108280 and E6 starts at 109000, so neither
  does. **What it catches:** the rejected span "inside the event" (entry `atLedger` to exit
  `atLedger`, 108940 to 109120) misses it and returns nothing.
- **W2** lies between E1's exit `atLedger` (A5 100720) and its qualifying reading (A9 101440),
  and ends before E2's extent starts at 101440. It returns no event, although E1 had not yet
  qualified as closed at those readings. **What it catches:** the rejected span "entry to the
  qualifying reading" returns E1. This is the consequence of DEC-003 17.6 point 1, shown on
  purpose: the extent ends where the collapse is known to have ended, not where Keel came to
  know it.
- **W3** lies inside E4's extent, after its entry `atLedger` A25 (107380). E5, the next event
  of the asset in time, starts at B1 107920. **What it catches:** a function that gives an
  `openAtStart` event an extent reaching back to the start of history returns E5 as well, and
  a function that ends an ongoing event's extent at its entry `atLedger` misses E4.
- **W4** lies after A27 (107740), the last reading of series A, and before B1 (107920). The
  only reading in it is C1, a clean reading of series C. E4 is ongoing, but its extent ends at
  A27 (DEC-003 17.7), so it is not returned; E5 starts at 107920 and E8 at 108040. **What it
  catches:** an extent left open to the present returns E4 here, and in every later window,
  although series A has had no reading since 10:45.

---

## Rules exercised, and where

| Rule | Where |
|---|---|
| Entry on one collapsed reading | every event; E3, E4, E6, E7, E8 and E9 hold a single collapsed reading |
| A non-CRITICAL band inside an event does not close it | E1 (A3 HIGH), E10 (D3 to D5) |
| A collapsed reading resets the run | E1 (A4), E10 (D6) |
| T measured across the clean readings only | E1, E3, E5, E8 (option b differs only in the qualifying reading, verifier item 2) |
| N binding when T is already met | E6 (B10, B11), E7 (B16) |
| The exit condition is tested on a series' last reading | E7 (B17) |
| A gap over G inside a run restarts it | E2 (A14) |
| A gap of exactly G does not | E6 (B10) |
| A gap before the first clean reading is no part of T | E3 |
| A long gap inside an event is noted, not an exit | E2 (A10→A11), E3 |
| Exit bracket spans pre-gap clean readings | E2 (A12, A13) |
| The exit bracket lies inside the event | E3 (6300 s from A19→A20) |
| The entry bracket lies outside the event | E8 (C2→C3, 75 min, not counted) |
| One reading inside: `longestGapSeconds` null, `longGap` false | E9 |
| `openAtStart` | E1, E5 |
| `ongoing` | E4, E9 |
| A methodology boundary ends a series | E4 and E5 |
| A data source boundary ends a series | B and C, under one methodology version |
| A series is keyed on asset, data source and methodology version together | C interleaved with B |
| MEDIUM is clean | E1 (A7), E10 (D3, D7, D8, D10) |
| A window returns events by their possible extent, entry bracket included | W1 |
| The extent ends at the exit's `atLedger`, not at the qualifying reading | W2 |
| An `openAtStart` extent starts at the entry's `atLedger`; an ongoing one runs past it | W3 |
| An ongoing extent ends at its series' last reading | W4 |

**Not exercised here.**

- `bandConfidence`: `13` §2 reads only the band.
- A window bound equal to the edge of an extent. Whether the bounds are inclusive is the
  contract's to say, and a case can be added once it does.

---

## For the verifier

1. **Recompute every row of "Expected events" and "Expected windows"** from the input tables
   and the rules above, without reading the worked steps first.
2. **The conformance test must compare the qualifying reading.** An implementation of option b
   of DEC-030 4.1 item 1, which Al rejected, gives the same brackets, flags and gaps as this file.
   It differs only in the qualifying reading: E1 at A8, E3 at A23, E5 at B6, E8 at C7. (E2 is left
   out because option b does not say how it meets a restarted run.) A test that compares brackets
   alone passes it. `/history` carries `exitQualifiedLedgerSeq` (DEC-003 17.6 point 3), so the
   test can compare it, and must.

**Settled, with where each is settled.** These were open questions in the first draft of this
file. None is open now, and none is to be reopened from a number.

- **The exit bracket counts towards longestGap; the entry bracket does not.** Inside an event
  runs from the entry's `atLedger` to the exit's `atLedger` (`13` §7, DEC-030 4.3). Al confirmed on
  3 December 2026 that the asymmetry is intended (DEC-030 section 4.7). E3's 6300 s comes from its
  exit bracket alone, and E8's 75 minute entry bracket is not counted.
- **E2's exit `atLedger` is A14, not A12.** The exit bracket ends at the first reading of the run
  that closed the event, and the clean readings before a restart lie inside it (DEC-030 4.1,
  closing paragraph).
- **G is "longer than", strictly** (`13` §3 and §5.2, DEC-030 4.1 item 2). E6 depends on it. **T
  and N are "at least"** (DEC-030 point 4, 4.1). E1, E2, E3, E5 and E8 qualify exactly at T.
- **A window returns events by their possible extent** (DEC-003 17.6 point 1), and an ongoing
  event's extent ends at its series' last reading (DEC-003 17.7). W1 to W4 depend on it.
- **`/history` carries the qualifying reading** (DEC-003 17.6 point 3), and **`longestGapSeconds`
  is null when one reading lies inside an event** (DEC-003 17.3 point 2). E9 depends on the
  second.
