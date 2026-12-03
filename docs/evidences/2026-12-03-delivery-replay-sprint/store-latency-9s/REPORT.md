# Delivery replay: PASS

Recorded transitions whose later reading closed from 2026-11-21T02:49:54Z to 2026-12-03T07:44:24Z, replayed through the
API server of commit 90615525a86afcd1c51c51859cc6c58aac9a0438, 2026-12-03T13:30:49Z to 2026-12-03T13:39:53Z.

| | |
|---|---|
| Transitions replayed | 251 |
| Of another pair, set aside (not published) | 0 |
| Delivered within 900 s | 251 |
| Delivered late | 0 |
| Not emitted within the wait (20m0s) | 0 |
| Store read latency simulated | 9s |
| Median / 95th percentile / maximum delivery | 22.232 / 30.230 / 37.232 s |

Delivery is emittedAt minus the later reading's ledgerClosedAt, both shifted by one
offset per transition. Its scanner part is each transition's recorded
computedAt minus ledgerClosedAt; its API part is measured. replay.csv has every row.
