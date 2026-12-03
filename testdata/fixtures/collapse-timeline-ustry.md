# Fixture: the collapse timeline, the real USTRY series

**Status:** **Verified by hand by Al on 3 December 2026** (DEC-026 section 2.2). Both events,
both extents and both windows were recomputed from the readings table and the rules of `13`,
without reading the worked steps first: 24 fields, **0 differences**. The record is
`collapse-timeline-ustry-hand-verification.md`. With `collapse-timeline.md`, this is the second
of the two series DEC-030 section 5 requires before marker code is written.
**MethodologyVersion:** 1.4.0-draft (`docs/methodology/13-collapse-timeline.md`)
**Source:** REAL. The stored readings of USTRY in the LOCAL store, read on 2 December 2026.
This is the second fixture of DEC-030 point 10; the designed series is
`testdata/fixtures/collapse-timeline.md`.
**Written by:** Claude, under DEC-026, on 3 December 2026 (Jakarta), from DEC-030 as accepted
and amended (sections 4.1 and 4.7), DEC-003 sections 17.6 and 17.7, and `13` as drafted.

---

## The input

### Where the rows come from

| Item | Value |
|---|---|
| Store | the local Postgres (`keel-postgres`), the store `docs/evidences/2026-12-01-blend-exposure-sprint-start/` read. Not production: production scans the same asset separately and its readings differ |
| Asset | USTRY, issuer `GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC`, local `asset_id` 8 |
| Series key | `data_source = horizon`, `methodology_version = 1.0.8-draft` (`13` section 1) |
| Range | `ledger_closed_at` from 2026-11-29T00:00:00Z inclusive to 2026-12-02T00:00:00Z exclusive, the three UTC days DEC-030 point 10 names |
| Rows | **123**: 90 LOW and 33 CRITICAL. No other band occurs. Ledgers strictly increasing, none repeated |
| Extract | SHA-256 `78d17650ceff06802cdf40a671f4552de4be64125fcdb6461cf72f42f75ae2d6` of the query output, one row per line in the form `id|ledger_seq|ledger_closed_at|band|band_confidence|flags|unevaluated_flags` |

The query, run with `docker exec keel-postgres psql -U keel -d keel -At -F '|'`:

```sql
SELECT id, ledger_seq,
       to_char(ledger_closed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
       band, band_confidence,
       array_to_string(flags, ';'), array_to_string(unevaluated_flags, ';')
  FROM metrics
 WHERE asset_id = 8 AND data_source = 'horizon' AND methodology_version = '1.0.8-draft'
   AND ledger_closed_at >= '2026-11-29T00:00:00Z' AND ledger_closed_at < '2026-12-02T00:00:00Z'
 ORDER BY ledger_seq;
```

**THE FIXTURE IS THESE 123 ROWS AND NOTHING ELSE.** The conformance test feeds exactly these
rows to the function as one complete series. The store holds USTRY readings before 29 November
and after 1 December, and the function would see them in production; here it does not. So "the
first reading of the series" below is U1 and "the last" is U123, by construction of the
fixture, not because the store has nothing beyond them.

**Every reading is `bandConfidence = partial`, and that changes nothing here.** The same six
flags are unevaluated on all 123 rows: `MANIPULATION_RATIO_LOW`, `NO_GENUINE_TRADE_30D`,
`HOLDER_CONCENTRATION_EXTREME`, `NO_GENUINE_TRADE_7D`, `HOLDER_CONCENTRATION_HIGH` and
`WASH_TRADE_SUSPECTED`. None of them is CRITICAL tier (`09-flags-and-bands.md` section 4), so no
clean reading here could have been CRITICAL had more been evaluated. Every CRITICAL reading
carries the triggered flags `MANIPULATION_CHEAP` and `THIN_DEPTH_5PCT`.

### The readings

`Interval` is seconds since the previous reading. `Id` is the `metrics.id` in the local store.

| Reading | Id | Ledger | Time (UTC) | Band | Interval (s) |
|---|---:|---:|---|---|---:|
| U1 | 2087 | 65734606 | 2026-11-29T13:32:02Z | LOW |  |
| U2 | 2095 | 65734784 | 2026-11-29T13:46:52Z | LOW | 890 |
| U3 | 2103 | 65734963 | 2026-11-29T14:01:47Z | LOW | 895 |
| U4 | 2111 | 65735143 | 2026-11-29T14:16:47Z | LOW | 900 |
| U5 | 2119 | 65735798 | 2026-11-29T15:11:23Z | LOW | 3276 |
| U6 | 2127 | 65735979 | 2026-11-29T15:26:28Z | LOW | 905 |
| U7 | 2135 | 65736159 | 2026-11-29T15:41:28Z | LOW | 900 |
| U8 | 2143 | 65736339 | 2026-11-29T15:56:28Z | LOW | 900 |
| U9 | 2151 | 65736519 | 2026-11-29T16:11:28Z | LOW | 900 |
| U10 | 2159 | 65736699 | 2026-11-29T16:26:28Z | LOW | 900 |
| U11 | 2167 | 65736879 | 2026-11-29T16:41:28Z | LOW | 900 |
| U12 | 2175 | 65737059 | 2026-11-29T16:56:28Z | LOW | 900 |
| U13 | 2183 | 65737239 | 2026-11-29T17:11:28Z | LOW | 900 |
| U14 | 2191 | 65737419 | 2026-11-29T17:26:28Z | LOW | 900 |
| U15 | 2199 | 65737599 | 2026-11-29T17:41:28Z | LOW | 900 |
| U16 | 2207 | 65737779 | 2026-11-29T17:56:28Z | LOW | 900 |
| U17 | 2215 | 65737959 | 2026-11-29T18:11:28Z | LOW | 900 |
| U18 | 2223 | 65738139 | 2026-11-29T18:26:28Z | LOW | 900 |
| U19 | 2231 | 65738318 | 2026-11-29T18:41:26Z | LOW | 898 |
| U20 | 2239 | 65738498 | 2026-11-29T18:56:26Z | LOW | 900 |
| U21 | 2247 | 65738678 | 2026-11-29T19:11:26Z | LOW | 900 |
| U22 | 2255 | 65738858 | 2026-11-29T19:26:26Z | LOW | 900 |
| U23 | 2263 | 65739038 | 2026-11-29T19:41:26Z | LOW | 900 |
| U24 | 2271 | 65739220 | 2026-11-29T19:56:36Z | LOW | 910 |
| U25 | 2279 | 65739398 | 2026-11-29T20:11:26Z | CRITICAL | 890 |
| U26 | 2287 | 65739578 | 2026-11-29T20:26:26Z | LOW | 900 |
| U27 | 2295 | 65739758 | 2026-11-29T20:41:27Z | LOW | 901 |
| U28 | 2303 | 65739938 | 2026-11-29T20:56:27Z | LOW | 900 |
| U29 | 2311 | 65740118 | 2026-11-29T21:11:27Z | LOW | 900 |
| U30 | 2319 | 65740298 | 2026-11-29T21:26:27Z | LOW | 900 |
| U31 | 2327 | 65740478 | 2026-11-29T21:41:27Z | LOW | 900 |
| U32 | 2335 | 65740658 | 2026-11-29T21:56:27Z | LOW | 900 |
| U33 | 2343 | 65740838 | 2026-11-29T22:11:28Z | LOW | 901 |
| U34 | 2351 | 65741018 | 2026-11-29T22:26:28Z | LOW | 900 |
| U35 | 2359 | 65743614 | 2026-11-30T02:02:50Z | LOW | 12982 |
| U36 | 2367 | 65743716 | 2026-11-30T02:11:20Z | LOW | 510 |
| U37 | 2375 | 65743896 | 2026-11-30T02:26:20Z | LOW | 900 |
| U38 | 2383 | 65744076 | 2026-11-30T02:41:20Z | LOW | 900 |
| U39 | 2391 | 65744257 | 2026-11-30T02:56:25Z | LOW | 905 |
| U40 | 2399 | 65744437 | 2026-11-30T03:11:25Z | LOW | 900 |
| U41 | 2407 | 65744630 | 2026-11-30T03:27:30Z | LOW | 965 |
| U42 | 2415 | 65744810 | 2026-11-30T03:42:30Z | LOW | 900 |
| U43 | 2423 | 65744990 | 2026-11-30T03:57:31Z | LOW | 901 |
| U44 | 2431 | 65745170 | 2026-11-30T04:12:31Z | LOW | 900 |
| U45 | 2439 | 65745607 | 2026-11-30T04:48:56Z | LOW | 2185 |
| U46 | 2447 | 65745998 | 2026-11-30T05:21:31Z | LOW | 1955 |
| U47 | 2455 | 65746505 | 2026-11-30T06:03:46Z | LOW | 2535 |
| U48 | 2463 | 65746685 | 2026-11-30T06:18:46Z | LOW | 900 |
| U49 | 2471 | 65746865 | 2026-11-30T06:33:46Z | LOW | 900 |
| U50 | 2479 | 65747045 | 2026-11-30T06:48:46Z | LOW | 900 |
| U51 | 2487 | 65747225 | 2026-11-30T07:03:46Z | LOW | 900 |
| U52 | 2495 | 65747405 | 2026-11-30T07:18:46Z | LOW | 900 |
| U53 | 2503 | 65747584 | 2026-11-30T07:33:41Z | LOW | 895 |
| U54 | 2511 | 65747765 | 2026-11-30T07:48:46Z | LOW | 905 |
| U55 | 2519 | 65747945 | 2026-11-30T08:03:46Z | LOW | 900 |
| U56 | 2527 | 65748125 | 2026-11-30T08:18:46Z | LOW | 900 |
| U57 | 2535 | 65748305 | 2026-11-30T08:33:46Z | LOW | 900 |
| U58 | 2543 | 65748485 | 2026-11-30T08:48:46Z | LOW | 900 |
| U59 | 2551 | 65748664 | 2026-11-30T09:03:42Z | LOW | 896 |
| U60 | 2559 | 65748845 | 2026-11-30T09:18:47Z | LOW | 905 |
| U61 | 2567 | 65749858 | 2026-11-30T10:43:12Z | LOW | 5065 |
| U62 | 2575 | 65750038 | 2026-11-30T10:58:12Z | LOW | 900 |
| U63 | 2583 | 65750217 | 2026-11-30T11:13:07Z | LOW | 895 |
| U64 | 2591 | 65750398 | 2026-11-30T11:28:12Z | LOW | 905 |
| U65 | 2599 | 65750577 | 2026-11-30T11:43:07Z | LOW | 895 |
| U66 | 2607 | 65750757 | 2026-11-30T11:58:07Z | LOW | 900 |
| U67 | 2615 | 65750937 | 2026-11-30T12:13:07Z | LOW | 900 |
| U68 | 2623 | 65751118 | 2026-11-30T12:28:12Z | LOW | 905 |
| U69 | 2631 | 65751301 | 2026-11-30T12:43:27Z | LOW | 915 |
| U70 | 2639 | 65751478 | 2026-11-30T12:58:13Z | LOW | 886 |
| U71 | 2647 | 65751657 | 2026-11-30T13:13:08Z | LOW | 895 |
| U72 | 2655 | 65751837 | 2026-11-30T13:28:08Z | LOW | 900 |
| U73 | 2663 | 65752027 | 2026-11-30T13:43:58Z | LOW | 950 |
| U74 | 2671 | 65752417 | 2026-11-30T14:16:28Z | LOW | 1950 |
| U75 | 2679 | 65753771 | 2026-11-30T16:09:19Z | LOW | 6771 |
| U76 | 2687 | 65754311 | 2026-11-30T16:54:19Z | LOW | 2700 |
| U77 | 2695 | 65754491 | 2026-11-30T17:09:19Z | LOW | 900 |
| U78 | 2703 | 65754671 | 2026-11-30T17:24:19Z | LOW | 900 |
| U79 | 2711 | 65754850 | 2026-11-30T17:39:14Z | LOW | 895 |
| U80 | 2719 | 65755031 | 2026-11-30T17:54:19Z | LOW | 905 |
| U81 | 2727 | 65755212 | 2026-11-30T18:09:25Z | LOW | 906 |
| U82 | 2735 | 65755391 | 2026-11-30T18:24:20Z | LOW | 895 |
| U83 | 2743 | 65755580 | 2026-11-30T18:40:05Z | LOW | 945 |
| U84 | 2751 | 65755751 | 2026-11-30T18:54:20Z | LOW | 855 |
| U85 | 2759 | 65755931 | 2026-11-30T19:09:20Z | LOW | 900 |
| U86 | 2767 | 65756110 | 2026-11-30T19:24:15Z | LOW | 895 |
| U87 | 2775 | 65756291 | 2026-11-30T19:39:20Z | LOW | 905 |
| U88 | 2783 | 65756471 | 2026-11-30T19:54:20Z | LOW | 900 |
| U89 | 2791 | 65756651 | 2026-11-30T20:09:20Z | LOW | 900 |
| U90 | 2799 | 65756831 | 2026-11-30T20:24:20Z | LOW | 900 |
| U91 | 2807 | 65757011 | 2026-11-30T20:39:20Z | LOW | 900 |
| U92 | 2815 | 65761657 | 2026-12-01T03:06:32Z | CRITICAL | 23232 |
| U93 | 2823 | 65761898 | 2026-12-01T03:26:37Z | CRITICAL | 1205 |
| U94 | 2831 | 65762096 | 2026-12-01T03:43:07Z | CRITICAL | 990 |
| U95 | 2839 | 65762277 | 2026-12-01T03:58:12Z | CRITICAL | 905 |
| U96 | 2847 | 65762457 | 2026-12-01T04:13:12Z | CRITICAL | 900 |
| U97 | 2855 | 65763233 | 2026-12-01T05:17:52Z | CRITICAL | 3880 |
| U98 | 2863 | 65763414 | 2026-12-01T05:32:57Z | CRITICAL | 905 |
| U99 | 2871 | 65764328 | 2026-12-01T06:49:07Z | CRITICAL | 4570 |
| U100 | 2879 | 65764475 | 2026-12-01T07:01:22Z | CRITICAL | 735 |
| U101 | 2887 | 65764655 | 2026-12-01T07:16:23Z | CRITICAL | 901 |
| U102 | 2895 | 65764835 | 2026-12-01T07:31:23Z | CRITICAL | 900 |
| U103 | 2903 | 65765015 | 2026-12-01T07:46:23Z | CRITICAL | 900 |
| U104 | 2911 | 65765195 | 2026-12-01T08:01:23Z | CRITICAL | 900 |
| U105 | 2919 | 65765375 | 2026-12-01T08:16:23Z | CRITICAL | 900 |
| U106 | 2927 | 65765555 | 2026-12-01T08:31:23Z | CRITICAL | 900 |
| U107 | 2935 | 65765735 | 2026-12-01T08:46:23Z | CRITICAL | 900 |
| U108 | 2943 | 65765919 | 2026-12-01T09:01:43Z | CRITICAL | 920 |
| U109 | 2951 | 65766099 | 2026-12-01T09:16:43Z | CRITICAL | 900 |
| U110 | 2959 | 65766279 | 2026-12-01T09:31:43Z | CRITICAL | 900 |
| U111 | 2967 | 65766459 | 2026-12-01T09:46:43Z | CRITICAL | 900 |
| U112 | 2975 | 65766639 | 2026-12-01T10:01:44Z | CRITICAL | 901 |
| U113 | 2983 | 65766819 | 2026-12-01T10:16:44Z | CRITICAL | 900 |
| U114 | 2991 | 65766999 | 2026-12-01T10:31:44Z | CRITICAL | 900 |
| U115 | 2999 | 65767179 | 2026-12-01T10:46:44Z | CRITICAL | 900 |
| U116 | 3007 | 65767359 | 2026-12-01T11:01:44Z | CRITICAL | 900 |
| U117 | 3015 | 65767566 | 2026-12-01T11:18:59Z | CRITICAL | 1035 |
| U118 | 3023 | 65767766 | 2026-12-01T11:35:39Z | CRITICAL | 1000 |
| U119 | 3031 | 65768060 | 2026-12-01T12:00:09Z | CRITICAL | 1470 |
| U120 | 3039 | 65768240 | 2026-12-01T12:15:09Z | CRITICAL | 900 |
| U121 | 3047 | 65768420 | 2026-12-01T12:30:09Z | CRITICAL | 900 |
| U122 | 3055 | 65769206 | 2026-12-01T13:35:39Z | CRITICAL | 3930 |
| U123 | 3063 | 65769386 | 2026-12-01T13:50:40Z | CRITICAL | 901 |

### Intervals longer than G

The median interval is about 15 minutes, but the laptop that runs the local store slept, so
seven intervals exceed G = 3600 s.

| Between | From | To | Seconds | Where it lies |
|---|---|---|---:|---|
| U34 → U35 | 2026-11-29T22:26:28Z | 2026-11-30T02:02:50Z | 12982 | no event |
| U60 → U61 | 2026-11-30T09:18:47Z | 2026-11-30T10:43:12Z | 5065 | no event |
| U74 → U75 | 2026-11-30T14:16:28Z | 2026-11-30T16:09:19Z | 6771 | no event |
| U91 → U92 | 2026-11-30T20:39:20Z | 2026-12-01T03:06:32Z | 23232 | E2 entry bracket, outside the event |
| U96 → U97 | 2026-12-01T04:13:12Z | 2026-12-01T05:17:52Z | 3880 | inside E2 |
| U98 → U99 | 2026-12-01T05:32:57Z | 2026-12-01T06:49:07Z | 4570 | inside E2 |
| U121 → U122 | 2026-12-01T12:30:09Z | 2026-12-01T13:35:39Z | 3930 | inside E2 |

---

## Expected events

| Event | openAtStart | Entry after | Entry at | Exit after | Exit at | ongoing | Qualifies at | longestGap (s) | longGap |
|---|---|---|---|---|---|---|---|---:|---|
| E1 | false | U24 65739220 2026-11-29T19:56:36Z | U25 65739398 2026-11-29T20:11:26Z | U25 65739398 2026-11-29T20:11:26Z | U26 65739578 2026-11-29T20:26:26Z | false | U30 65740298 2026-11-29T21:26:27Z | 900 | false |
| E2 | false | U91 65757011 2026-11-30T20:39:20Z | U92 65761657 2026-12-01T03:06:32Z | absent | absent | true | absent | 4570 | true |

Two events. No other reading opens one: U1 to U24 and U31 to U91 are all LOW and no event is open
over them.

---

## Worked steps

### Before E1

- **U1** is LOW and the first reading. Nothing is open, so nothing is `openAtStart` (`13` §8).
- **U2 to U24** are LOW. A clean reading with no event open does nothing.

### E1: the one reading collapse of 29 November

- **U25** CRITICAL, 20:11:26, ledger 65739398. No event is open: **E1 opens**. Entry
  `afterLedger` U24 (2026-11-29T19:56:36Z), `atLedger` U25 (`13` §4, §6). The entry bracket is
  890 s.
- **U26** LOW, 20:26:26: run `{U26}`, count 1, span 0.
- **U27** LOW, 20:41:27: count 2, span 901 s.
- **U28** LOW, 20:56:27: count 3, span 1801 s.
- **U29** LOW, 21:11:27: count 4, span 2701 s. N is met, T is not (2701 < 3600).
- **U30** LOW, 21:26:27: count 5, span 3601 s. 3601 ≥ 3600 and 5 ≥ 4: **E1 closes; it qualifies
  at U30** (`13` §5.3).
- Exit marker: `afterLedger` U25, the only collapsed reading; `atLedger` U26, the first reading of
  the run that closed it (`13` §6).
- No interval between U26 and U30 exceeds G, so the run never restarted (`13` §5.2).
- Inside E1 = U25 to U26 (`13` §7, DEC-030 4.3): one interval, 900 s. longestGap **900**, not
  over G.

**What this case catches.** A collapse of one reading, entered at once and published
(DEC-030 point 3). It is the case DEC-030 section 3 kept on the record: EURC also left LOW at the
same ledger, so this reading may be an artifact of one scan pass; that is not diagnosed, and the
definition publishes it by design. Its exit needs five clean readings because T is measured across
the clean readings only (DEC-030 4.1 item 1): measured from U25, as option b would, U29 already
spans 3601 s and closes it a reading early.

### Between the events

- **U31 to U91** are LOW, and no event is open. Three intervals in this stretch exceed G
  (U34 → U35, 12982 s; U60 → U61, 5065 s; U74 → U75, 6771 s); with no event open they matter to
  nothing.

### E2: entered across a six and a half hour gap, still open

- **U92** CRITICAL, 2026-12-01T03:06:32Z, ledger 65761657. No event is open: **E2 opens**.
  Entry `afterLedger` U91 (2026-11-30T20:39:20Z), `atLedger` U92.
- **The entry bracket is 23232 s**, about six and a half hours, the night the laptop slept
  (`docs/evidences/2026-12-01-blend-exposure-sprint-start/`). The collapse began somewhere in it,
  and the marker says so instead of naming 03:06 (DEC-030 point 5).
- **U93 to U123** are all CRITICAL. No clean reading follows U92, so no run ever starts and
  E2 is never closed: **`ongoing: true`**, no exit marker, no qualifying reading (`13` §8).
- Inside E2 = U92 to U123, the last reading of the series (`13` §7). Its intervals are the
  Interval column of U93 to U123. Three exceed G: U96 → U97 (3880 s), U98 → U99 (4570 s) and
  U121 → U122 (3930 s). The largest is **4570 s**, so longestGap is **4570** and longGap is
  **true**. None of them ends the event (DEC-030 point 6).

**What this case catches.**

- **The entry bracket lies outside the event.** The 23232 s from U91 to U92 is the widest
  interval in the series and it is not E2's longestGap (DEC-030 4.3, confirmed in 4.7). A
  function that measures from the entry's `afterLedger` reports 23232 here.
- **Long gaps inside an ongoing event are noted, not exits.** Three of them, with no clean
  reading anywhere after U92.
- **Real cadence is irregular.** Beside the usual 900 s, intervals from 510 s (U35 → U36) to
  3276 s (U4 → U5) occur, and inside E2 735 s, 1205 s and 1470 s. Nothing in the rules assumes a
  cadence, and this series checks that nothing in the code does either.

---

## Expected windows

A window returns every event whose possible extent overlaps it: from the entry's `afterLedger` to
the exit's `atLedger`, or to the series' last reading when the event is ongoing (DEC-003 17.6
point 1, 17.7).

| Event | Extent from | Extent to |
|---|---|---|
| E1 | U24 65739220 | U26 65739578 |
| E2 | U91 65757011 | U123 65769386, the last reading (ongoing) |

| Window | From | To | Events returned |
|---|---:|---:|---|
| WU1 | 65759000 | 65760000 | E2 |
| WU2 | 65770000 | 65771000 | none |

- **WU1** lies wholly inside E2's entry bracket (U91 65757011 to U92 65761657), where the store
  holds no reading at all, because the laptop was asleep. E2 is returned: the collapse may already
  have been under way there. The rejected span "inside the event" (from U92) misses it. This is
  the case DEC-003 17.6 point 1 was chosen for, on real data.
- **WU2** lies wholly after U123 (65769386), the last reading of this fixture's series. E2 is
  ongoing, but its extent ends at its series' last reading (DEC-003 17.7), so nothing is
  returned. An extent left open to the present returns E2. In the full store this window would
  hold later readings; in the fixture it holds none, by construction.

No window bound equals an extent edge, so inclusive and exclusive bounds give the same result.

---

## For the verifier

1. **Recompute both events and both windows** from the readings table and `13`, without reading
   the worked steps first. The intervals in the table are derived from the times; recompute them
   too, at least for U24 to U31 and U90 to U123.
2. **Check the extract against the store if you want the input itself verified.** Run the query
   above on the local store and compare the SHA-256 of its output with the one in "Where the
   rows come from". The store is local, so this works on Al's laptop and nowhere else.
3. **The E1 exit is one second past T.** U30 qualifies at 3601 s, and U29 at 2701 s does not;
   the times come from the ledgers' close times, recorded to the second. If T were measured from
   U25 (option b, rejected) U29 would qualify at 3601 s. The conformance test must therefore
   compare `exitQualifiedLedgerSeq`, as in item 2 of the designed fixture's verifier list.

**Settled, and where:** every rule this file applies is already settled for the designed fixture
(its "For the verifier", settled list) and is not reopened here.
