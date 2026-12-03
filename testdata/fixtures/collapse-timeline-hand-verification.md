# Hand verification: collapse timeline fixture

**For:** `collapse-timeline-draft.md` (MethodologyVersion 1.4.0-draft, `13-collapse-timeline.md`).
**Verified by:** Al, by hand, 3 December 2026, under DEC-026 section 2.2 (Al chose this over
DEC-029 on 3 December 2026).
**Method:** every event traced reading by reading from the input tables of the draft and the
rules quoted in its "Rules applied" block, without reading the draft's worked steps or expected
tables first. Claude asked one question at a time and pointed to the rule where an answer was
wrong; it did not supply the answers, **except E1**, which Claude worked as the teaching example
after Al's first attempt (see "E1" below).
**Written by:** Claude, transcribing Al's answers from the session of 3 December 2026, at Al's
request. Tracking tables are Al's, translated from Indonesian (DEC-005).

---

## Result of the comparison

Al's results were compared with the draft's "Expected events" (9 events, 9 fields each),
"Extent of every event" (9 extents) and "Windows" (4 windows): **103 fields, 0 differences.**

## Events

| Event | openAtStart | Entry after / at | Exit after / at | ongoing | Qualifies at | longestGap (s) | longGap |
|---|---|---|---|---|---|---:|---|
| E1 | true | absent / A1 100000 | A4 100540 / A5 100720 | false | A9 | 900 | false |
| E2 | false | A9 101440 / A10 101620 | A11 102880 / A14 104320 | false | A18 | 6300 | true |
| E3 | false | A18 105040 / A19 105220 | A19 105220 / A20 106480 | false | A24 | 6300 | true |
| E4 | false | A24 107200 / A25 107380 | absent / absent | true | absent | 900 | false |
| E5 | true | absent / B1 107920 | B2 108100 / B3 108280 | false | B7 | 900 | false |
| E6 | false | B7 109000 / B8 109180 | B8 109180 / B9 109420 | false | B12 | 1200 | false |
| E7 | false | B12 110500 / B13 110680 | B13 110680 / B14 111040 | false | B17 | 1800 | false |
| E8 | false | C2 108040 / C3 108940 | C3 108940 / C4 109120 | false | C8 | 900 | false |
| E9 | false | C8 109840 / C9 110200 | absent / absent | true | absent | null | false |

## Tracking tables

Run = the clean (non-CRITICAL) readings since the last CRITICAL reading. Count and span are
the run's size and the minutes from its first reading. An event closes at the first reading
with count ≥ 4 and span ≥ 60. A run restarts when two consecutive clean readings are more than
60 minutes apart.

### E1 (worked by Claude as the example)

Al's first attempt put CRITICAL readings into the run and treated MEDIUM as a reset. Both were
corrected from `13` §2 and §5, and Claude then wrote this table.

| Reading | Time | Band | Event | Run | Count | Span |
|---|---|---|---|---|---:|---:|
| A1 | 00:00 | CRITICAL | opened, openAtStart | empty | 0 | |
| A2 | 00:15 | CRITICAL | open | empty | 0 | |
| A3 | 00:30 | HIGH | open | A3 | 1 | 0 |
| A4 | 00:45 | CRITICAL | open | empty (reset) | 0 | |
| A5 | 01:00 | LOW | open | A5 | 1 | 0 |
| A6 | 01:15 | LOW | open | A5, A6 | 2 | 15 |
| A7 | 01:30 | MEDIUM | open | A5 to A7 | 3 | 30 |
| A8 | 01:45 | LOW | open | A5 to A8 | 4 | 45 |
| A9 | 02:00 | LOW | **closed** | A5 to A9 | 5 | 60 |

### E2

Al's first pass did not restart the run at A14; corrected from `13` §5.2 and redone by Al.

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| A10 | 02:15 | 15 | CRITICAL | opened | empty | 0 | |
| A11 | 04:00 | 105 | CRITICAL | open | empty | 0 | |
| A12 | 04:15 | 15 | LOW | open | A12 | 1 | 0 |
| A13 | 04:30 | 15 | LOW | open | A12, A13 | 2 | 15 |
| A14 | 06:00 | 90 | LOW | open | A14 (restart: two clean readings, 90 > 60) | 1 | 0 |
| A15 | 06:15 | 15 | LOW | open | A14, A15 | 2 | 15 |
| A16 | 06:30 | 15 | LOW | open | A14 to A16 | 3 | 30 |
| A17 | 06:45 | 15 | LOW | open | A14 to A17 | 4 | 45 |
| A18 | 07:00 | 15 | LOW | **closed** | A14 to A18 | 5 | 60 |

### E3

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| A19 | 07:15 | 15 | CRITICAL | opened | empty | 0 | |
| A20 | 09:00 | 105 | LOW | open | A20 (no restart: A19 is not clean) | 1 | 0 |
| A21 | 09:15 | 15 | LOW | open | A20, A21 | 2 | 15 |
| A22 | 09:30 | 15 | LOW | open | A20 to A22 | 3 | 30 |
| A23 | 09:45 | 15 | LOW | open | A20 to A23 | 4 | 45 |
| A24 | 10:00 | 15 | LOW | **closed** | A20 to A24 | 5 | 60 |

### E4

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| A25 | 10:15 | 15 | CRITICAL | opened | empty | 0 | |
| A26 | 10:30 | 15 | LOW | open | A26 | 1 | 0 |
| A27 | 10:45 | 15 | LOW | open, series A ends: **ongoing** | A26, A27 | 2 | 15 |

### E5 (series B, a new methodology version)

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| B1 | 11:00 | | CRITICAL | opened, openAtStart | empty | 0 | |
| B2 | 11:15 | 15 | CRITICAL | open | empty | 0 | |
| B3 | 11:30 | 15 | LOW | open | B3 | 1 | 0 |
| B4 | 11:45 | 15 | LOW | open | B3, B4 | 2 | 15 |
| B5 | 12:00 | 15 | LOW | open | B3 to B5 | 3 | 30 |
| B6 | 12:15 | 15 | LOW | open | B3 to B6 | 4 | 45 |
| B7 | 12:30 | 15 | LOW | **closed** | B3 to B7 | 5 | 60 |

### E6

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| B8 | 12:45 | 15 | CRITICAL | opened | empty | 0 | |
| B9 | 13:05 | 20 | LOW | open | B9 | 1 | 0 |
| B10 | 14:05 | 60 | LOW | open | B9, B10 (no restart: 60 is not > 60) | 2 | 60 |
| B11 | 14:20 | 15 | LOW | open | B9 to B11 | 3 | 75 |
| B12 | 14:35 | 15 | LOW | **closed** | B9 to B12 | 4 | 90 |

### E7

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| B13 | 14:50 | 15 | CRITICAL | opened | empty | 0 | |
| B14 | 15:20 | 30 | LOW | open | B14 | 1 | 0 |
| B15 | 15:50 | 30 | LOW | open | B14, B15 | 2 | 30 |
| B16 | 16:20 | 30 | LOW | open | B14 to B16 | 3 | 60 |
| B17 | 16:50 | 30 | LOW | **closed** on the series' last reading | B14 to B17 | 4 | 90 |

### E8 (series C, a second data source)

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| C1 | 10:50 | | LOW | none | | | |
| C2 | 11:10 | 20 | LOW | none | | | |
| C3 | 12:25 | 75 | CRITICAL | opened (the 75 min C2→C3 is the entry bracket, outside the event) | empty | 0 | |
| C4 | 12:40 | 15 | LOW | open | C4 | 1 | 0 |
| C5 | 12:55 | 15 | LOW | open | C4, C5 | 2 | 15 |
| C6 | 13:10 | 15 | LOW | open | C4 to C6 | 3 | 30 |
| C7 | 13:25 | 15 | LOW | open | C4 to C7 | 4 | 45 |
| C8 | 13:40 | 15 | LOW | **closed** | C4 to C8 | 5 | 60 |

### E9

| Reading | Time | Gap | Band | Event | Run | Count | Span |
|---|---|---:|---|---|---|---:|---:|
| C9 | 14:10 | 30 | CRITICAL | opened, series C ends: **ongoing**; one reading inside, longestGap null | empty | 0 | |

## Extents and windows

| Event | From | To |
|---|---:|---:|
| E1 | 100000 (openAtStart: entry atLedger) | 100720 |
| E2 | 101440 | 104320 |
| E3 | 105040 | 106480 |
| E4 | 107200 | 107740 (ongoing: A27) |
| E5 | 107920 (openAtStart) | 108280 |
| E6 | 109000 | 109420 |
| E7 | 110500 | 111040 |
| E8 | 108040 | 109120 |
| E9 | 109840 | 110200 (ongoing: C9) |

| Window | From | To | Events returned |
|---|---:|---:|---|
| W1 | 108400 | 108580 | E8 |
| W2 | 100900 | 101260 | none |
| W3 | 107500 | 107620 | E4 |
| W4 | 107800 | 107860 | none |

## Not covered by this verification

- The narrative "Series C as a whole" (what a wrongly keyed function would return). It states
  no expected value of the fixture.
- Verifier item 2 is an instruction for the conformance test, not a value: the test must compare
  `exitQualifiedLedgerSeq`, because option b of DEC-030 4.1 item 1 yields the same brackets.
