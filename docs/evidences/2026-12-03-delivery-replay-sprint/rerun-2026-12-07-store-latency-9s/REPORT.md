# Delivery replay: PASS

Recorded transitions whose later reading closed from 2026-11-21T02:49:54Z to 2026-12-03T07:44:24Z, replayed through the
API server of commit 92993b9c2ba81b3cab879357a97639b33bd525ca, 2026-12-07T13:05:44Z to 2026-12-07T13:14:48Z.

| | |
|---|---|
| Transitions replayed | 251 |
| Of another pair, set aside (not published) | 0 |
| Delivered within 900 s | 251 |
| Delivered late | 0 |
| Not emitted within the wait (20m0s) | 0 |
| Store read latency simulated | 9s |
| Median / 95th percentile / maximum delivery | 22.439 / 30.438 / 37.439 s |

Delivery is emittedAt minus the later reading's ledgerClosedAt, both shifted by one
offset per transition. Its scanner part is each transition's recorded
computedAt minus ledgerClosedAt; its API part is measured. replay.csv has every row.
