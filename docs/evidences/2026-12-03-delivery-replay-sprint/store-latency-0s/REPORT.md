# Delivery replay: PASS

Recorded transitions whose later reading closed from 2026-11-21T02:49:54Z to 2026-12-03T07:44:24Z, replayed through the
API server of commit be82f8693a909b4c37be473b08b6a37f2c41343d, 2026-12-03T12:52:27Z to 2026-12-03T13:01:13Z.

| | |
|---|---|
| Transitions replayed | 251 |
| Of another pair, set aside (not published) | 0 |
| Delivered within 900 s | 251 |
| Delivered late | 0 |
| Not emitted within the wait (20m0s) | 0 |
| Median / 95th percentile / maximum delivery | 13.529 / 20.530 / 34.530 s |

Delivery is emittedAt minus the later reading's ledgerClosedAt, both shifted by one
offset per transition. Its scanner part is each transition's recorded
computedAt minus ledgerClosedAt; its API part is measured. replay.csv has every row.
