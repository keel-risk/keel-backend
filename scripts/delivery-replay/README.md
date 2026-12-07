# Delivery replay, SOW 2 Deliverable 3

The target: "every band transition observed during the sprint delivered within the
900-second staleness target, or, if none occurs, delivery demonstrated with transitions
replayed from recorded history". DEC-031 4.3 reads "the sprint" as transitions whose later
reading closed from 2026-11-21T00:00:00Z, and the replay clause as covering those that
happened before a live delivery log existed. The live log (`scripts/delivery-log/`) has run on
the host since **2026-12-03T10:33:57Z**; everything before that is this replay's.

## What is real and what is replayed

Delivery is `emittedAt − ledgerClosedAt` of the later reading (DEC-031 point 4), and has two
parts:

| Part | In the replay |
|---|---|
| The scanner storing the reading: `computedAt − ledgerClosedAt` | **from history**: each transition is stored exactly as long after its ledger close as it was in production |
| The API emitting it once stored | **measured**: `internal/api` as `keel serve` runs it (the hub, its 15 s poll, the SSE handler, the `emittedAt` stamp) on a loopback port, read by a real SSE client |

Only the store is replaced, by an in-memory reader that returns a transition once its storage
time has passed, as `store.Transitions` does once the row exists. The calendar is shifted to the
present by one offset per transition, because the hub reads a 24 hour lookback; the gap
between the two readings and the storage delay are kept exactly. Transitions are spaced
`-spacing` (2 s) apart in recorded order, so each poll emits a handful, as in production.

## Running it

**1. Export (Al, on the host, read only).** `export.sql` is `store.Transitions` with the sprint
start written in, inside `BEGIN READ ONLY`:

```bash
cd /srv/app/keel/keel-backend && sudo git fetch origin main
sudo git show origin/main:scripts/delivery-replay/export.sql \
  | docker exec -i keel-prod-postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -X -q -v ON_ERROR_STOP=1' \
  > ~/transitions-sprint.csv
wc -l ~/transitions-sprint.csv && head -2 ~/transitions-sprint.csv
```

Then copy `~/transitions-sprint.csv` off the host (for example `scp`) into the evidence
directory, where it is the raw input and is kept unedited.

**2. Replay (anyone with Go, no database):**

```bash
go run ./scripts/delivery-replay \
  -in docs/evidences/<dir>/transitions-sprint.csv \
  -out docs/evidences/<dir> \
  -until 2026-12-03T10:33:57Z
```

Add `-store-latency 9s` to read the store at production's speed: the transitions read took 12.7 s
on production on 3 December 2026, and the in-memory store answers at once, which flatters the
API part. Keep it under 10 s, the hub's read timeout (`internal/api/signals.go`), or every poll
fails and nothing is emitted; at 15 s that is what happened, on all 251 transitions of
`docs/evidences/2026-12-03-delivery-replay-sprint/store-latency-15s/`.

It writes `replay.csv` (one row per transition: recorded close and storage delay, replayed
emission, delivery, within 900 s), `summary.json` and `REPORT.md`, and exits 1 if any
transition was late or not emitted. Runtime is about `spacing × transitions` plus the largest
storage delay.

## What it does not show

- **That production emitted these transitions when they happened.** No stream existed before
  Week 3, so nothing did; that is why the SOW's replay clause is used.
- **The network between the API and a reader.** The client is on loopback. The live log on
  the host, which reads through Cloudflare, covers that from 10:33:57Z on.
- **Collapse kinds.** The 900 s target is stated for transitions (contract, `SignalEvent`), and
  only transitions are replayed.

## Checked on 3 December 2026

Against the 116 transitions of the production feed's seven days (26 November to 3 December,
built from `/v1/feed.atom`, which carries `computedAt`): 116 delivered within 900 s, median
13.4 s, 95th percentile 21.4 s, maximum 34.4 s. With an instant store, the API part (delivery minus recorded storage
delay) was 0.07 to 14.89 s on every row, inside the 15 s poll, and never negative; production's
own was 18 to 34 s, because its read is slow, which is what `-store-latency` is for. A row stored 120 s after its
close was delivered at 130.1 s. A row stored 905 s after its close was delivered at 914 s and
reported as late: `REPORT.md` read FAIL, listed it under "Over the target", and the program
exited 1, so a late transition cannot pass unnoticed.
