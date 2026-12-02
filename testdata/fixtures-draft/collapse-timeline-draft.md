# Fixture draft: the collapse timeline, designed series

**Status:** **DRAFT, UNVERIFIED.** Not a fixture and never read by code (P2-29). Al verifies
every number, or has it verified under DEC-029, and moves the file to `testdata/fixtures/`
himself (DEC-026). Until then no marker code is written (DEC-030 section 5, and the ordering
rule in `CLAUDE.md`).
**MethodologyVersion:** 1.4.0-draft (`docs/methodology/13-collapse-timeline.md`)
**Source:** SYNTHETIC. Every reading below is invented to exercise one rule. None is an
on-chain reading. The ledgers are not real ledgers: they are `100000 + 12 × minutes` from
00:00, so 15 minutes is always 180 ledgers, which keeps them checkable by hand.
**Written by:** Claude, under DEC-026, on 2 December 2026, from DEC-030 as accepted and settled
on 2 December 2026 (its section 4.1) and from `13` as drafted the same day.
**The second series of DEC-030 point 10**, the real USTRY readings of 29 November to
1 December 2026, is a separate file. It needs the local store running and is not drafted yet.

**What this file is.** Two series of one synthetic asset, written so that every rule of `13`
is exercised at least once, with the events a function must return and every step that leads
to them. The expected values are the ones a function must meet. They are never adjusted to
match code.

---

## Rules applied, quoted from `13`

```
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
```

"Qualifies at" below is the reading at which the exit condition is first met. It is the
moment the Deliverable 3 feed announces the exit (`13` section 9). Whether `/history` carries
it is a contract question (verifier item 6).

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

Seven events: four in series A, three in series B. No other reading opens an event.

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
at A23 has implemented the rejected option.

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

**What this case catches.** The boundary of G (a function using `≥ G` would restart at B10 and
close at a later reading), and that the 60 minute interval B9→B10 lies after the exit's
`atLedger`, so it is outside the event and is not E6's longestGap (`13` §7).

### E7: N binding when the cadence is slow

- **B13** CRITICAL: E7 opens. Entry `afterLedger` B12, `atLedger` B13.
- **B14** LOW count 1. **B15** count 2. **B16** count 3, span 15:20 to 16:20 = 60 min: T is met,
  N is not.
- **B17** count 4, span 90 min. **E7 closes; it qualifies at B17.**
- Exit marker: `afterLedger` B13, `atLedger` B14. Inside B13 to B14: 30 min. longestGap 1800 s.

**What this case catches.** With readings 30 minutes apart, T is reached on the third clean
reading and N decides. Together with E1, both halves of the AND in `13` §5.3 bind once.

---

## Rules exercised, and where

| Rule | Where |
|---|---|
| Entry on one collapsed reading | every event; E3 and E6 hold a single collapsed reading |
| A non-CRITICAL band inside an event does not close it | E1 (A3 HIGH) |
| A collapsed reading resets the run | E1 (A4) |
| T measured across the clean readings only | E1, E3 (option b would differ at A23) |
| N binding when T is already met | E6 (B10, B11), E7 (B16) |
| A gap over G inside a run restarts it | E2 (A14) |
| A gap of exactly G does not | E6 (B10) |
| A gap before the first clean reading is no part of T | E3 |
| A long gap inside an event is noted, not an exit | E2 (A10→A11), E3 |
| Exit bracket spans pre-gap clean readings | E2 (A12, A13) |
| `openAtStart` | E1, E5 |
| `ongoing` | E4 |
| A methodology boundary ends a series | E4 and E5 |
| MEDIUM is clean | E1 (A7) |

**Not exercised here.** A data source boundary (it works as the methodology boundary does,
`13` §1), `bandConfidence` (`13` §2 reads only the band), and a `/history` window (verifier item
5).

---

## For the verifier

1. **Recompute every row of "Expected events"** from the input tables and the rules above,
   without reading the worked steps first.
2. **E3's longestGap.** Inside an event runs to the exit's `atLedger` (DEC-030 4.3), so the
   105 minute interval A19→A20 counts although it is also the exit bracket. That is the drafting's
   reading of 4.3, which excludes only the entry bracket. If you read 4.3 as excluding the exit
   bracket too, E3's longestGap has no interval at all, and that case needs a rule.
3. **E2's exit `atLedger` is A14, not A12.** This follows from DEC-030 point 5 ("the first reading
   of the run that closed the event") with the restart of 4.1 item 2. Confirm that is what you
   meant: the alternative is A12, the first clean reading after the last collapsed one.
4. **The boundary of G** is "longer than", strictly (`13` §3, from DEC-030 point 6 "over G"). E6
   depends on it. **The boundary of T** is "at least" (DEC-030 point 4). E1, E2, E3 and E5 depend
   on it.
5. **A window on `/history`** is not a case here, because DEC-030 4.4 says events "overlapping the
   window" are returned and does not say what span of an event is tested for overlap: entry
   `afterLedger` to exit `atLedger`, entry `atLedger` to exit `atLedger`, or to the qualifying
   reading. That is an open point for the contract change, and a case can be added once it is
   settled.
6. **"Qualifies at"** is stated for the feed (`13` §9). Whether `/history` carries it is a contract
   detail. If the contract does not carry it, the conformance test checks it only through the
   feed.
