# Runbook: reading the Blend v2 pools (`keel blend`)

**Status:** DRAFT. Claude wrote it; Al reviews and applies the scheduling half.
**Date:** 24 November 2026, sections 7 and 9 updated 1 December 2026, sections 6 and 8 on 3 December 2026
**For:** SOW 2, Deliverable 1, evidence item "the ingestion runbook".
**Zone:** `scripts/` (GREEN). Same split as `scripts/deploy/`: Claude prepares, Al applies. Nothing
here installs a schedule, touches a host or holds a key.

Every command below was run on 24 November 2026 against the local database, except those marked
"not run".

## 1. What it does, in four lines

1. Reads the known Blend v2 pools (the census file) and looks for newly deployed ones from the
   factory's `deploy` events.
2. For each pool, calls `get_config` and the reserve getters through Soroban RPC **simulation**.
   Nothing is signed or sent. No API key is needed.
3. Retries up to three times until all calls of one pool land on the same ledger. If none does, the
   last reading is kept with `consistent=false` rather than dropped.
4. Stores one pool reading and its reserve rows, stamped with the ledger and the methodology
   version, as decimal strings in `numeric` columns. A reading already stored for the same pool,
   ledger and methodology version is **never overwritten**.

## 2. Before the first run

| Need | Check |
|---|---|
| Postgres up | `make up` (host port 5433, user and database `keel`) |
| Migration 0012 applied | `make migrate` should list `0012_blend_pool_readings.sql` as `skip` or `apply` |
| A built binary or Go | `go build -o keel ./cmd/keel`, or `go run ./cmd/keel` as below |
| Network | HTTPS to `https://mainnet.sorobanrpc.com`, or the endpoint in `KEEL_SOROBAN_RPC` or `-rpc` |

If the migration is missing the command stops at once with `migration 0012... is not applied; run
make migrate` and writes nothing.

## 3. Running it

```bash
# look first: reads and prints, opens no database
go run ./cmd/keel blend -dry-run

# the real pass: stores every reading
go run ./cmd/keel blend

# other read-only reports
go run ./cmd/keel blend -coverage   # which reserves are assets Keel monitors; no RPC, no database
go run ./cmd/keel blend -oracles    # which oracle prices each reserve; implies -dry-run
```

| Flag | Default | Use |
|---|---|---|
| `-dsn`, or `KEEL_DSN` | local Postgres on 5433 | the database to write |
| `-rpc`, or `KEEL_SOROBAN_RPC` | `https://mainnet.sorobanrpc.com` | the RPC endpoint |
| `-seed` | the census `pools.json` | the known pools |
| `-no-discover` | off | skip the search for new pools |
| `-timeout` | 10 minutes | bound for the whole pass |

A successful pass ends with one line and exit code 0:

```
pass: 12 pool(s) read, 0 failed, 0 on an inconsistent ledger; rpc https://mainnet.sorobanrpc.com
```

Each pool line shows its status, reserve count, ledger, and whether it was `stored` or `already
stored at this ledger`.

## 4. Checking that it worked

```bash
docker compose exec -T postgres psql -U keel -d keel -At -c "
select count(*), count(distinct pool), min(ledger_seq), max(ledger_seq),
       bool_and(ledger_consistent), min(methodology_version)
from blend_pool_readings where run_id = (select max(id) from runs where kind='blend')"
```

Expected after the 24 November pass: `12|12|65645424|65645432|t|1.0.8-draft`. The run record is in
`runs` (`kind = 'blend'`): `assets_ok` is the pools read, `assets_failed` the failures, `notes`
the line above.

A reserve row whose ledger differs from its pool's, or has none, is a defect; there were 0 of 53.

## 5. When it fails

| You see | Meaning | Do |
|---|---|---|
| `migration 0012 ... is not applied; run make migrate` | schema is behind | `make migrate`, run again |
| `FAIL <pool>: ...` and the pass ends with `N of 12 pool(s) failed to read`, exit code 1 | the RPC refused or timed out for that pool, or a call returned an unexpected shape | run again; if one pool keeps failing, read its message, which names the contract and function |
| `consistent=false` on a pool line | three attempts all spanned more than one ledger; the reading is kept and flagged | run again later; do not treat the flagged reading as a single-ledger snapshot |
| `discover: 0 deploy event(s) in the RPC window` | normal when no pool was deployed | none |
| the whole pass times out | RPC slow or down | run again, or pass a longer `-timeout` or another `-rpc` |

**Discovery needs a run at least weekly.** The RPC keeps events for about seven days, and a pool
deployed and not seen in that window is missed. The production cadence in section 6 is six hours,
well inside it.

## 6. Scheduling it

### 6.1 Production: the `keel-blend` service (applied)

**Decided by Al on 3 December 2026 (Jakarta), running since the deploy of 2 December 2026 (UTC).** The pass runs every six
hours as the `keel-blend` service in `docker-compose.prod.yml` (`keel blend -interval 6h`, container
`keel-prod-blend`), built and deployed by the same CI job as the API, so it always runs the same
commit as `keel serve`. `scripts/deploy/RUNBOOK.md` section 12 is the route to production. Its
first pass wrote the readings that `docs/evidences/2026-12-02-blend-exposure-production/` reads.

To check it on the host:

```bash
docker logs --since 7h keel-prod-blend 2>&1 | grep -E 'pass:|failed|inconsistent'
```

One `pass:` line every six hours, with `0 failed`, is a healthy service. A pass that fails is
retried at the next tick (`cmd/keel/blend.go`), so one bad line is not an outage; two in a row is.

### 6.2 A host or laptop without compose: `weekly.sh` (not applied, not needed in production)

Kept as written on 24 November 2026, because it still serves a machine that runs one pass at a time.

`scripts/blend-ingestion/weekly.sh` runs the pass with a timestamp on every line and passes the
exit code through. It reads `KEEL_DSN` and, optionally, `KEEL_BIN` (default `keel`).

Not run, shown as the shape of the entry for such a machine:

```
17 6 * * 1  KEEL_DSN='postgres://...' /path/to/scripts/blend-ingestion/weekly.sh >> /var/log/keel-blend.log 2>&1
```

Do not add it on the production host as well: it would write a second reading beside the service's,
which is harmless (a reading is never overwritten) and doubles the RPC load for nothing. Where the
DSN is kept is Al's. Claude does not hold the host or its credentials (`scripts/deploy/RUNBOOK.md`).

## 7. What it never does

- Sign or submit a transaction, or call any state-changing function.
- Overwrite a stored reading, or delete one.
- Compare exposure with `C_max`. `keel blend` only reads and stores. The comparison is made at
  request time by `GET /v1/exposures` (`keel serve`), under `docs/methodology/12-exposure-comparison.md`
  (ratified at 1.3.0-draft) and DEC-025, DEC-027 and DEC-028. Section 9 shows how to capture it.

## 8. Known limits (re-checked 3 December 2026)

- **All 12 factory pools are still in a non-active status**, so every reading is of a market that
  cannot lend now. Re-read on 3 December 2026 with `go run ./cmd/keel blend -dry-run` (ledgers
  65801256 to 65801261, 12 read, 0 failed, all on a consistent ledger, 53 reserves): 5 `setup`,
  3 `on-ice`, 1 `admin on-ice`, 1 `frozen`, 2 `admin frozen`. Discovery found 0 deploy events in the
  RPC window, so no pool was added. The status is the pool contract's; the run is not stored, and
  re-running the same command reproduces it at a later ledger.
- The census file cannot be rebuilt from its original source (`stellar.expert` now answers 402);
  `-seed` therefore names a fixed list, and new pools are found only from factory events.
- `supplied` is total supplied and an **upper bound** on collateral (DEC-025). It is rounded down
  from bTokens, and `borrowed` is rounded up, as the pool contract does.
- The two cross-checks live in `docs/evidences/2026-11-24-blend-reserve-crosscheck/` and
  `docs/evidences/2026-11-24-blend-webapp-crosscheck/`; re-run them after any change to the reader.
  The same-ledger cross-checks of 29 November are `docs/evidences/2026-11-29-blend-same-ledger-crosscheck/`
  and `docs/evidences/2026-11-29-blend-webapp-same-ledger/`.
- On 1 December 2026 the count was re-run at sprint start: still 12 pools, 53 reserves, none
  active (`docs/evidences/2026-11-30-blend-pool-recount-sprint-start/`).

## 9. Capturing the exposure comparison as evidence

Run on 1 December 2026 to produce `docs/evidences/2026-12-01-blend-exposure-sprint-start/`.

```bash
# 1. fresh pool readings, minutes after a scan so the ledger gap stays small
go run ./cmd/keel blend

# 2. the read-only API on loopback
go build -o /tmp/keel ./cmd/keel && /tmp/keel serve -addr 127.0.0.1:3099 &

# 3. the response, unedited, and its flattened table
D=docs/evidences/$(date -u +%F)-blend-exposure
mkdir -p "$D/raw"
curl -s http://127.0.0.1:3099/v1/exposures > "$D/raw/exposures.json"
python3 -I scripts/blend-exposure-evidence/flatten.py "$D/raw/exposures.json" "$D/exposures-by-pool.csv"
```

`flatten.py` copies strings and does no arithmetic, so the CSV can be checked against the JSON
by eye. The Keel side of the comparison is whatever the store being served holds: a local run
compares against the local scanner's monitored set, which is not the public API's.
