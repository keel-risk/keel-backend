# Hand verification: collapse timeline fixture, the USTRY series

**For:** `collapse-timeline-ustry.md` (MethodologyVersion 1.4.0-draft, `13-collapse-timeline.md`;
the collapse rules are unchanged in 1.5.0-draft, which adds only section 11).
**Verified by:** Al, by hand, 3 December 2026, under DEC-026 section 2.2.
**Method:** both events, both extents and both windows traced from the "The readings" table
and the rules quoted in the "Rules applied" block of `collapse-timeline.md`, without reading
the draft's "Intervals longer than G", "Expected events", "Worked steps" or "Expected windows"
first. Claude asked four questions, one at a time, and checked each answer against the expected
tables. **Al answered every step himself; no answer was supplied as an example.**
**Written by:** Claude, transcribing Al's answers from the session of 3 December 2026, at Al's
request. Al's answers are translated from Indonesian (DEC-005).

---

## Result of the comparison

Al's results were compared with the draft's "Expected events" (2 events, 9 fields each),
"Extent of every event" (2 extents, 2 ends each) and "Expected windows" (2 windows):
**24 fields, 0 differences.**

The Interval column was recomputed from the Time column for U90 to U123 (item 1 of the
draft's "For the verifier"): **no difference.**

Item 2 of "For the verifier", the SHA-256 of the extract against the local store: **not
checked.** The input rows are taken as recorded by the draft; this verification covers the
computation from them, not the extract itself.

## Events

| Event | openAtStart | Entry after / at | Exit after / at | ongoing | Qualifies at | longestGap (s) | longGap |
|---|---|---|---|---|---|---:|---|
| E1 | false | U24 65739220 / U25 65739398 | U25 65739398 / U26 65739578 | false | U30 65740298 | 900 | false |
| E2 | false | U91 65757011 / U92 65761657 | absent / absent | true | absent | 4570 | true |

## Step 1: the collapsed readings and the entries

- CRITICAL readings: **U25, and U92 to U123**; every other reading is LOW.
- **Two events.** U92 opens a new event rather than belonging to E1, because E1 has closed by
  then (step 2) and U31 to U91 are all LOW, so no event is open over them (`13` §4). U93 to
  U123 open nothing: they are CRITICAL and inside E2, with no clean reading after U92.
- **No `openAtStart`.** The first reading of the series, U1, is LOW, so neither event's first
  collapsed reading is the series' first reading (`13` §8), and both have an entry
  `afterLedger`.

## Step 2: E1

| Reading | Time (UTC) | Band | Event | Run | Count | Span (s) |
|---|---|---|---|---|---:|---:|
| U24 | 19:56:36 | LOW | none | | | |
| U25 | 20:11:26 | CRITICAL | opened | empty | 0 | |
| U26 | 20:26:26 | LOW | open | U26 | 1 | 0 |
| U27 | 20:41:27 | LOW | open | U26, U27 | 2 | 901 |
| U28 | 20:56:27 | LOW | open | U26 to U28 | 3 | 1801 |
| U29 | 21:11:27 | LOW | open | U26 to U29 | 4 | 2701 |
| U30 | 21:26:27 | LOW | **closed** | U26 to U30 | 5 | 3601 |

Al stated the rows U25, U29 and U30 in the session; the rows U26 to U28 were filled in by
Claude from the times when this record was written and are not part of the comparison above.

- **Why not U29.** Count is 4 there, but the span is 21:11:27 − 20:26:26 = **2701 s**, short of
  T = 3600 s. The exit needs both conditions at once (`13` §5.3). At U30 the span is
  21:26:27 − 20:26:26 = **3601 s**, one second past T. No interval between U26 and U30 exceeds
  G, so the run does not restart (`13` §5.2).
- **Exit marker.** The last collapsed reading is U25, so it is the exit `afterLedger`; the first
  reading of the run that closes the event is U26, so it is the exit `atLedger`. With one
  CRITICAL reading, U25 is both the entry `atLedger` and the exit `afterLedger`. The marker is
  where the state changed, not where the event qualified (`13` §6, DEC-030 4.5).
- **Qualifies at** U30, ledger 65740298, 21:26:27: the reading at which the exit is announced,
  recorded as `exitQualifiedLedgerSeq` on `/history`.
- **longestGap.** Inside E1 is U25 to U26, one interval, 20:11:26 to 20:26:26 = **900 s**;
  not over G, so `longGap` is false. U24 → U25 (890 s) is the entry bracket and lies outside.

## Step 3: E2

- **Never closed.** Every reading after U92 is CRITICAL, so no run starts: `ongoing` true, and
  the exit `afterLedger`, the exit `atLedger` and the qualifying reading are absent.
- **Inside E2** runs from the entry `atLedger`, U92 (65761657), to the series' last reading,
  U123 (65769386), because there is no exit (`13` §7).
- **Intervals over G inside E2,** recomputed from the times:

| Between | From | To | Duration | Seconds |
|---|---|---|---|---:|
| U96 → U97 | 04:13:12 | 05:17:52 | 1 h 4 min 40 s | 3880 |
| U98 → U99 | 05:32:57 | 06:49:07 | 1 h 16 min 10 s | 4570 |
| U121 → U122 | 12:30:09 | 13:35:39 | 1 h 5 min 30 s | 3930 |

  The other intervals inside E2 lie between 735 s and 1470 s.
- **longestGap 4570 s** (U98 → U99), over G, so `longGap` is **true**. The three long gaps are
  noted and do not close the event: an exit happens only through a run of clean readings.
- **U91 → U92 is not counted.** 20:39:20 on 30 November to 03:06:32 on 1 December is
  6 h 27 min 12 s = 23232 s, the widest interval in the series. It is the entry bracket: U91
  is the entry `afterLedger` and lies outside the event, which begins at U92. It belongs to
  E2's extent and so decides which windows return E2, but not to its longestGap.

## Step 4: extents and windows

An extent runs from the entry `afterLedger` to the exit `atLedger`, or to the series' last
reading when the event is ongoing (DEC-003 17.6 point 1, 17.7). An event is returned when
extent start < window end and extent end > window start.

| Event | Extent from | Extent to |
|---|---|---|
| E1 | U24 65739220 | U26 65739578 |
| E2 | U91 65757011 | U123 65769386 (ongoing: the series' last reading) |

| Window | From | To | Returned | Al's reasoning |
|---|---:|---:|---|---|
| WU1 | 65759000 | 65760000 | E2 | 65757011 < 65760000 and 65769386 > 65759000. E1 fails the second test: its extent ends at 65739578 |
| WU2 | 65770000 | 65771000 | none | E2 passes the first test (65757011 < 65771000) and fails the second: 65769386 is not greater than 65770000. The window starts after the series' last reading |

- **WU1 holds no reading at all.** It lies wholly between U91 (65757011) and U92 (65761657),
  the night the laptop slept. E2 is still returned because the collapse began at an unknown
  point after U91, which was LOW, and no later than U92, which was CRITICAL. The extent starts
  at the entry `afterLedger` so that the whole of that uncertainty is covered; an extent
  starting at U92 would miss WU1 although the collapse may already have been under way there.
- **WU2 holds no reading only in this fixture,** which is cut at U123; in the full store it holds
  later readings. E2 is not returned there because DEC-003 17.7 ends an ongoing event's extent
  at its series' last reading instead of leaving it open to the present.