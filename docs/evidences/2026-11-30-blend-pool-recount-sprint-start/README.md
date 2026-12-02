# Blend v2 pool count at sprint start

**Status:** REVIEWED by Al, 02 December 2026. Claude produced the run; Al checked every pool related to the results inside keel blend results.
**Read:** 30 November 2026, 19:21 UTC (1 December 2026 in Jakarta, the proposed sprint start)
**For:** SOW 2, Deliverable 1 success target "all active Blend v2 pools at sprint start covered,
with the pool count recorded in Week 1", read as every factory pool under statement 01 section 4.

## 1. How it was read

```bash
go run ./cmd/keel blend -dry-run
```

From commit `832172d3` (main after PR #1). Read only: every call is a `simulateTransaction`,
nothing is signed, sent or stored. RPC `https://mainnet.sorobanrpc.com`. The raw output is
`raw/keel-blend-dry-run.txt`, unedited, SHA-256
`6204c17698bc3384960944ef6e25b358ede8a680ec907b4d742c2ea6efea25db`.

The pool list is the census seed (`docs/evidences/2026-11-04-blend-v2-pool-census/pools.json`)
plus the factory's `deploy` events in the RPC window: **0 events, 0 new pools**. The RPC keeps
events for about seven days, so this rules out a pool deployed since about 23 November, not since
the census. The weekly pass (`scripts/blend-ingestion/RUNBOOK.md` section 6) is what closes the
gap between 4 and 23 November, and it is not scheduled yet (decision sheet E3).

## 2. Result

**12 pools, 53 reserves, 0 failed, 0 on an inconsistent ledger. No pool is in active status.**

| Pool | Status | Reserves | Ledger |
|---|---|---:|---:|
| `CADR6Q2UOCDJAGXMAB2E6SRT35STLZ2IGLZUCXJQG7TC2LNKCU5RTQVY` | setup | 5 | 65756072 |
| `CAE7QVOMBLZ53CDRGK3UNRRHG5EZ5NQA7HHTFASEMYBWHG6MDFZTYHXC` | admin frozen | 4 | 65756072 |
| `CAIYBZSBI6XXI3W7EDXDRWLUBK3RCAPHTK4DNX74DZGWE53KYWBHE236` | setup | 3 | 65756073 |
| `CAJJZSGMMM3PD7N33TAPHGBUGTB43OC73HVIK2L2G6BNGGGYOSSYBXBD` | on-ice | 3 | 65756073 |
| `CALRF5I2OCJCU577R6MZBCY5IIXNMAAG6PNMN7GUKEYIXBJCJN2FJRVI` | setup | 5 | 65756073 |
| `CB4OFHAY2TAEYUVPOJS36S657C6NYMSIFUNCCA5AHYT46Y5XUID3O2ED` | setup | 4 | 65756074 |
| `CBNR7PYFY775UG7W37B4OJG2OBBUKLFW6VIBHFDKKLR2HECPRMRZMDK3` | setup | 7 | 65756074 |
| `CBYOBT7ZCCLQCBUYYIABZLSEGDPEUWXCUXQTZYOG3YBDR7U357D5ZIRF` | frozen | 4 | 65756075 |
| `CC4HHXPKR3FIXUQEC53MAK2IVWD6APAEBBXP5XCIW5FISN6PQOAC6UXG` | on-ice | 4 | 65756075 |
| `CCCCIQSDILITHMM7PBSLVDT5MISSY7R26MNZXCX4H7J5JQ5FPIYOGYFS` | on-ice | 8 | 65756076 |
| `CDMAVJPFXPADND3YRL4BSM3AKZWCTFMX27GLLXCML3PD62HEQS5FPVAI` | admin frozen | 5 | 65756076 |
| `CDZVHCO7LDUJZSME3PJPJXAKT7F6W5IXSOXTJ2QEK3Y2X2CDUREBUMUY` | admin on-ice | 1 | 65756076 |

By status: setup 5, on-ice 3, admin on-ice 1, frozen 1, admin frozen 2. Folding the admin
variants into their base status gives 5 setup, 4 on-ice, 3 frozen, which is the census of
4 November (statement 01 section 2). Ledgers 65756072 to 65756076; each pool is consistent within
itself, not across pools (DEC-025 section 3.2).

## 3. What this does and does not show

- It shows the count statement 01 recorded still holds at sprint start, from the same factory
  and the same reader.
- It does not store anything. The stored readings the exposure comparison uses are a separate
  `keel blend` pass on a database (runbook section 3), and on 29 November those were about five
  days old (`docs/evidences/2026-11-29-blend-exposure-first-run/`).
- The date is a boundary case: the read is 30 November in UTC and 1 December in UTC+7. Which
  of the two the sprint start means is Al's to state (decision sheet E5).
