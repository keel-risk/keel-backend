## Intervals inside each event (longestGap)

Inside an event runs from the entry `atLedger` to the exit `atLedger`, or to the series' last
reading when ongoing (`13` §7). Intervals are minutes between consecutive readings in that span;
the entry bracket (entry `afterLedger` to entry `atLedger`) lies outside. Al's steps, except E1.

| Event | Span inside | Intervals (min) | Largest | Seconds | Over 60 min? | Outside the event, and not counted |
|---|---|---|---:|---:|---|---|
| E1 (Claude's example) | A1 to A5 | 15, 15, 15, 15 | 15 | 900 | no | |
| E2 | A10 to A14 | A10→A11 105, A11→A12 15, A12→A13 15, A13→A14 90 | 105 | 6300 | yes | A9→A10 (entry bracket) |
| E3 | A19 to A20 | A19→A20 105 | 105 | 6300 | yes | A18→A19 |
| E4 | A25 to A27 (ongoing) | A25→A26 15, A26→A27 15 | 15 | 900 | no | A24→A25 |
| E5 | B1 to B3 | B1→B2 15, B2→B3 15 | 15 | 900 | no | |
| E6 | B8 to B9 | B8→B9 20 | 20 | 1200 | no | B9→B10 60, after the exit `atLedger` |
| E7 | B13 to B14 | B13→B14 30 | 30 | 1800 | no | B12→B13 |
| E8 | C3 to C4 | C3→C4 15 | 15 | 900 | no | C2→C3 75 (entry bracket) |
| E9 | C9 to C9 (ongoing) | none: one reading inside | | null | no (`longGap` false, DEC-003 17.3 point 2) | C8→C9 30 (entry bracket) |

Ledger check by Al: 15 minutes is 180 ledgers (B2 − B1 = 108100 − 107920), 20 minutes is 240
(B9 − B8), 30 is 360 (B14 − B13), 75 is 900 (C3 − C2).

## Window steps

An event is returned when its extent overlaps the window: extent start < window end and extent
end > window start. Al's reasoning:

- **W1 (108400 to 108580):** E8's extent (108040 to 109120) covers the whole window. E5 ends at
  108280, before the window starts; E6 starts at 109000, after it ends. Series B and C run at
  the same time here, but only an event of series C spans the window.
- **W2 (100900 to 101260):** falls between E1 (ends 100720) and E2 (starts 101440), which in
  series A is A5 to A9. E1's extent ends at its exit `atLedger` A5 and E2's starts at its entry
  `afterLedger` A9.
- **W3 (107500 to 107620):** lies wholly inside E4's extent (107200 to 107740), the ongoing end
  of series A. E5 starts at 107920.
- **W4 (107800 to 107860):** falls between the end of series A (107740) and the start of series
  B (107920). E4 ends before it starts, and E5 and E8 (108040) start after it ends.

## Series D (second asset), computed by Al without an example, 3 December 2026

The input of series D was written into the draft before its expected values. Al computed E10
from the input table and the four rules alone; Claude then wrote the expected values from the
rule. Compared: 9 fields, 0 differences. Al's stated assumption: D1 to D12 are one whole series.

| Reading | Ledger | Time | Gap | Band | Event | Run | Count | Span |
|---|---:|---|---:|---|---|---|---:|---:|
| D1 | 100000 | 00:00 | | LOW | none | | | |
| D2 | 100180 | 00:15 | 15 | CRITICAL | opened (E10) | empty | 0 | |
| D3 | 100360 | 00:30 | 15 | MEDIUM | open | D3 | 1 | 0 |
| D4 | 100540 | 00:45 | 15 | HIGH | open | D3, D4 | 2 | 15 |
| D5 | 100720 | 01:00 | 15 | LOW | open | D3 to D5 | 3 | 30 |
| D6 | 100900 | 01:15 | 15 | CRITICAL | open | empty | 0 | |
| D7 | 101080 | 01:30 | 15 | MEDIUM | open | D7 | 1 | 0 |
| D8 | 101260 | 01:45 | 15 | MEDIUM | open | D7, D8 | 2 | 15 |
| D9 | 101440 | 02:00 | 15 | HIGH | open | D7 to D9 | 3 | 30 |
| D10 | 101620 | 02:15 | 15 | MEDIUM | open | D7 to D10 | 4 | 45 |
| D11 | 101800 | 02:30 | 15 | LOW | **closed** | D7 to D11 | 5 | 60 |
| D12 | 101980 | 02:45 | 15 | LOW | (E10 closed) | | | |

| | E10 |
|---|---|
| openAtStart | false |
| Entry after / at | D1 100000 / D2 100180 |
| Exit after / at | D6 100900 / D7 101080 |
| ongoing | false |
| Qualifies at | D11 101800 |
| longestGap | 900 s: inside D2 to D7, intervals D2→D3, D3→D4, D4→D5, D5→D6, D6→D7, each 15 min (180 ledgers); D1→D2 is the entry bracket, outside |
| longGap | false |

With series D, the three rules that only E1 exercised (a non-CRITICAL band inside an event does
not close it, a collapsed reading resets the run, MEDIUM is clean) are each exercised once in a
case Al computed without an example.