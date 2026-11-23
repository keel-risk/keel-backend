# SOW 2, Deliverable 1, Week 1, Part 1: the Blend pool reader

**Status:** DRAFT. Claude wrote the code and this record; Al reviews and signs.
**Date:** 23 November 2026
**Applies to:** `Docs/Keel SOW 2 Instawards Statement of Work.docx`, Deliverable 1
(Week 1: "Build the Blend pool reader on Soroban RPC (pools, reserves, supplied
collateral, oracle contract) ... store raw reads with ledger provenance").
**The SOW itself is not edited.** Nothing here reinterprets it. This record says
what was built, how, what was decided on the way, and what is still open.

## 1. Result in one paragraph

`internal/blend` reads any Blend v2 pool from public Soroban RPC with no key: its
status, its oracle contract, and for every reserve the supplied and borrowed
amounts, with the four raw integers they come from, the reserve configuration, and
the ledger the read happened at. Every call is a `simulateTransaction` with an
unsigned envelope; nothing in the package can submit a transaction. It also finds
pools the factory deployed since the last census. On 23 November 2026 it read the
Fixed pool (`CAJJZSGM...`, status on-ice, 3 reserves) at ledger 65617370 with all
calls on one ledger. The full backend suite passes (572 tests, `-race`).

**Part 2, 23 November 2026: storage and the ingestion command.** Migration 0012 adds
`blend_pool_readings` and `blend_reserve_readings`, `internal/store/blend.go` writes
a pool and its reserves in one statement without ever overwriting, and
`keel blend` reads the 12 census pools plus any newly deployed one and stores them.
Run against public mainnet RPC into a throwaway Postgres it read all 12 pools and 53
reserves with 0 failures and 0 inconsistent ledgers (ledgers 65617466 to 65617471);
status and reserve counts match the 4 November census pool for pool. See sections 2,
3.5 to 3.7 and 4.

## 2. What exists now

| Path | What it does |
| --- | --- |
| `internal/blend/rpc.go` | JSON-RPC client; `Invoke` simulates one contract call and decodes the return value |
| `internal/blend/scval.go` | contract address parsing, struct field access, signed i128 reassembly |
| `internal/blend/reader.go` | `Reader.ReadPool`: config, reserve list, every reserve, one consistent ledger |
| `internal/blend/discover.go` | `Client.DeployedPools` and `NewPools`: factory `deploy` events inside the RPC window |
| `internal/blend/reader_test.go` | nine offline tests against a fake RPC that decodes the real envelope |
| `internal/blend/live_test.go` | one live probe, skipped unless `KEEL_BLEND_LIVE=1` |
| `migrations/0012_blend_pool_readings.sql` | two tables, the `blend` run kind, `UNIQUE (pool, ledger_seq, methodology_version)` |
| `internal/store/blend.go` | `SaveBlendPoolReading` (atomic, no overwrite), `LatestBlendPoolReading`, `LatestBlendPoolReadings` |
| `internal/store/blend_test.go` | seven integration tests (need `KEEL_TEST_DSN`) and one pure validation test |
| `cmd/keel/blend.go` | `keel blend`: seed list, discovery, read, store, one run row per pass |
| `cmd/keel/blend_test.go` | seed file is the 12 census pools; the store mapping changes no figure |
| `internal/blend/sac.go` | `AssetRef.ContractID` and `AssetIndex`: the deterministic contract address of a monitored asset, so a reserve can be matched to it |
| `internal/blend/sac_test.go` | the derivation reproduces the native and USDC addresses that pools themselves list |
| `cmd/keel/blend_coverage.go` | `keel blend -coverage`: which census reserves are assets Keel monitors (no RPC, no database) |
| `cmd/keel/blend_coverage_test.go` | hand worked counts for the coverage join |

Output shape (`PoolReading`, `ReserveReading`): amounts are `decimal.Decimal` and
marshal as strings; `LedgerSeq`, `ledgerConsistent` and `MethodologyVersion` are on
every pool reading; raw integers are kept as `bSupplyRaw`, `bRateRaw`,
`dSupplyRaw`, `dRateRaw`; optional configuration (`cFactor`, `lFactor`, `enabled`,
`supplyCap`, `index`) is a pointer, so "the contract did not return it" is not
confused with zero.

### How a figure is computed

`supplied = floor(b_supply * b_rate / 10^12)` in the token's smallest unit, then
scaled by the reserve's `decimals`; `borrowed` is the same with `d_supply` and
`d_rate`. Floor, not round, because the pool contract itself uses `fixed_mul_floor`.
The 4 November census did the same integer division, so the two agree.
`10^12` is Blend's rate scalar, a constant of the contract and not a methodology
choice.

### How to run it

```
go test ./internal/blend -race -count=1                 # offline, no network
KEEL_BLEND_LIVE=1 go test ./internal/blend -run Live -v # one real read
KEEL_BLEND_POOL=<C...> KEEL_BLEND_LIVE=1 go test ./internal/blend -run Live -v
KEEL_SOROBAN_RPC=<url> ...                               # another RPC endpoint
```

No API key is needed by anything in this package.

The ingestion command (needs the schema applied first, `make up && make migrate`):

```
go run ./cmd/keel blend -dry-run          # read and print, no database
go run ./cmd/keel blend                    # read every known pool and store
go run ./cmd/keel blend -no-discover       # seed list only
go run ./cmd/keel blend -rpc <url>         # or KEEL_SOROBAN_RPC
```

Run it from the repository root (the seed path is relative) and at least weekly,
for the discovery reason in 3.4. The integration tests of the store need a
Postgres: `KEEL_TEST_DSN=... go test ./internal/store -run Blend`.

## 3. Decisions made on the way

### 3.1 SDK or hand written XDR (YELLOW zone: three sentences and a rejected alternative)

**Decision:** use `github.com/stellar/go-stellar-sdk/xdr` and `strkey` for the
envelope and every decode, over a JSON-RPC client written here.
**Alternative rejected:** a hand written XDR subset in the manner of
`internal/horizon/offerxdr.go`.
**Why:** that file's own header says that when a second XDR need appears the trade
flips and it should be deleted rather than extended, and this is the second need,
larger than the first (strkey with CRC16, a transaction envelope, ScVal maps,
vectors, addresses and i128), in a place where a wrong width decodes silently into
a plausible number. Al chose this on 23 November 2026 after the flip condition was
put in front of them; the first answer, given without that condition, was the other
way.

**What it cost, and was not obvious at the time of choosing:** no release of the SDK
supports Go 1.23. The oldest (v0.1.0) needs 1.24 and v0.9.0 needs 1.25. So the
change moved `go.mod` from `go 1.23.0` to `go 1.25.0` (and `golang.org/x/crypto`,
`sync`, `text` with it), and the same commit moves `Dockerfile` (`golang:1.25-alpine`),
`.github/workflows/ci.yml`, `.github/workflows/record.yml` and the README's Go
version. The recorder (`record.yml`) runs on a schedule, so its first run on 1.25
should be watched. **No image was built and nothing was deployed** (deploy is Al's,
per the `scripts/deploy/` row).

### 3.2 One package

`internal/blend`, YELLOW, holds both the RPC client and the Blend logic. The
alternative, `internal/soroban` plus `internal/blend`, is cleaner for reuse by other
protocols but is two rows and more structure than a 30 day sprint with one Soroban
consumer needs. Split it if a second protocol ever appears.

### 3.3 Consistency over speed

A pool read is several calls and each reports its own `latestLedger`. `ReadPool`
re-reads up to three times to get one ledger, and if none is consistent it returns
the last reading with `ledgerConsistent: false` instead of an error, because an
inconsistent reading is still evidence and the caller decides. The census recorded
only the first call's ledger; this records whether they all agree.

### 3.4 Discovery is incremental, not a census

Soroban RPC keeps events for about seven days. `DeployedPools` therefore only sees
pools deployed inside that window. The full list is the committed census
(`docs/evidences/2026-11-04-blend-v2-pool-census/pools.json`, 12 pools); discovery
finds what came after it. Run at least weekly and nothing can be missed.

### 3.5 Two tables, and no derived figure (GREEN zone, stated anyway)

A pool and its reserves are two tables, not one JSONB column of reserves as 0008 and
0011 chose for notes, because the Exposure Map joins a reserve's asset to Keel's
figures and sums it across pools, which needs an indexed column and NUMERIC amounts.
Nothing derived is stored: no ratio, no safe size, no exposure. The comparison rule
is still open, and a column computed under a rule nobody has chosen would be that
decision made in a migration. The oracle's source class is also absent on purpose; the
address is stored and classification is a later migration on its own decision.

### 3.6 One statement instead of a transaction

`SaveBlendPoolReading` writes the pool and its reserves with one data modifying CTE
(`INSERT ... RETURNING` into a second `INSERT ... SELECT FROM jsonb_to_recordset`), so
the reading is stored whole or not at all. Rejected: `BeginTx` and two inserts, the
usual idiom, because `Store` exposes no transaction (its tests hand it one as `dbtx`
and a nested one is unavailable). The atomicity is Postgres's rule for one statement;
the store test proves the CHECK violation surfaces and nothing half stored can be
read, and its own comment says it cannot tell one statement from two.

### 3.7 A pass keeps going, and says so

One pool failing to read is counted and printed and the pass continues, so one RPC
error cannot hide the other eleven. The run row records ok, failed and inconsistent
counts, and the command exits non-zero if any pool failed. Discovery failing is
reported and the seed list is still read. `-dry-run` opens no database and writes no
run row.

## 4. Findings during the work

1. **stellar.expert now answers HTTP 402 (Payment Required)** to the events endpoint
   `census.mjs` used. `recheck.sh` therefore cannot rebuild the pool list. The
   committed census is unaffected (the script fails before writing). The Go reader
   does not depend on stellar.expert. An earlier statement in this session that
   `recheck.sh` needs no key was wrong for this endpoint.
2. **DefiLlama TVL is now $97,323,484** (23 November 2026, `recheck.sh`), against
   $141.08 million in the SOW (20 October) and $126.7 million on 4 November. The
   SOW is not edited; the figure is re-checked on submission day. Keel reports 85
   monitored assets at ledger 65617105, methodology `1.0.8-draft`, matching the SOW.
3. **A test constant of mine was wrong, and the code was right.** The expected
   base64 of the `deploy` topic was written from memory as `AAAADwAAAAZkZXBsb3kAAAA=`.
   Derived byte by byte (`00 00 00 0f`, `00 00 00 06`, `deploy` plus two pad bytes,
   16 bytes) it is `AAAADwAAAAZkZXBsb3kAAA==`; the old string decoded to 17 bytes,
   which is not valid XDR. The constant was corrected from that derivation, not
   copied from the program's output. This is a test of the package's own scaffolding
   and not a fixture in `testdata/fixtures`, which stays Al's.
4. **Remote branch `recordings`** holds 3,408 raw Horizon order book snapshots for
   8 pairs from 26 August 2026. It contains nothing about Blend and does not help D1.
   It is a candidate source for replaying band transitions in D3 and for replaying a
   collapse definition in D2.
5. **A reserve's asset is a Soroban contract address, and Keel keys assets by code and
   issuer.** The Exposure Map's join ("each reserve's exposure next to Keel's depth
   figures for the same asset") therefore needs the contract address of each of the
   85 monitored assets. That address is deterministic (the stellar asset contract id
   derived from the asset and the network), so it is computed rather than looked up.
   **Done 23 November 2026** in `internal/blend/sac.go`. The derivation reproduces two
   addresses it did not produce, the native token and USDC, exactly as pools list them
   on chain (`sac_test.go`). `blend_reserve_readings.asset` still holds the address as
   the pool reported it; the join happens when the endpoint is written.
   **What the join showed** (`keel blend -coverage`, census reserves of 4 November,
   monitored assets from the public API on 23 November): 28 of the 53 reserve rows
   hold supply; 13 of those are an asset Keel monitors (native, USTRY, EURC, AQUA,
   USDGLO, USDx) and **15 are not**. Four of the 15 are USDC, which is the quote of all
   85 pairs and so is never measured. The rest are CETES, TESOURO, EURx, GBPx, PYUSD,
   oUSD, SolvBTC, xSolvBTC and `wPT-steakUSDC(USDC)-2026/11/02`. This is raised as a statement for Al
   in `sow-2-statement-02-reserves-without-a-keel-figure.md`.
6. **Discovery has not yet seen a real event.** On 23 November 2026 it ran against
   mainnet and returned a well formed empty result (0 deploy events in the RPC
   window, no error), which is expected because the last deployment was on 26 August.
   The event parsing is covered by the fake RPC only. The first time a pool is
   deployed inside the window, check the log line `discover: NEW pool`.
7. **The pool figures are plausible against the census, not cross-checked.** For the
   Fixed pool, XLM supplied was 699,318,822 on 4 November (ledger 65299691) and
   698,779,436 on 23 November (65617467); USDC fell from 51.10 million to 39.68
   million; EURC from 114,318 to 73,860. These are different ledgers nine days apart,
   so this shows the reader returns believable numbers and nothing more. The SOW's
   cross-check (at least 10 reserves against the contract getters and the Blend web
   app at the same ledger) is still to do.
8. **A test of mine assumed an empty database.** `TestLatestBlendReadings...` counted
   every pool in the table and failed once a real `keel blend` run had populated it,
   and `TestBlendReadingIsNeverOverwritten` counted every reserve row. Both now look
   only at the pools they wrote. Found by running the suite against a database that
   already held 12 real readings, which is the state a developer database will be in.
9. **How the SQL was verified.** Docker was not running on the machine, and the
   Postgres on port 5432 is the host's own, which CLAUDE.md warns is not this
   project's. A throwaway Postgres 18 was initialised under the session scratchpad on
   port 55432 (loopback, no unix socket), all twelve migrations were applied to it,
   the store suite and `keel blend` were run against it, and it was stopped and
   deleted. The server on 5432 was not touched. The legacy "transaction already in
   progress" warnings seen while applying 0005 to 0008 come from those files carrying
   their own BEGIN and COMMIT; 0012 applies without any warning.

## 5. What this does NOT yet do (Week 1 remainder)

| Week 1 item in the SOW | State |
| --- | --- |
| Pool reader on Soroban RPC (pools, reserves, supplied, oracle contract) | **Done** (this record) |
| Raw reads with ledger provenance | **Done**: `LedgerSeq`, `ledger_consistent` and `MethodologyVersion` on every pool reading, `LedgerSeq` on every reserve |
| Store raw reads | **Done in code and verified on a throwaway database**; **not applied to your database** (needs `make up && make migrate`) |
| Classify oracle source per reserve (SDEX, external feed, NAV) | **Not started**: the oracle contract address is read and stored, the class is not decided |
| Pool count recorded | **Done in evidence**: 12 factory pools, none active; the reader confirmed the same 12 statuses on 23 November |
| Ingestion command that reads every known pool | **Done**: `keel blend` (seed plus discovery); discovery has seen no real event yet (finding 6) |
| Map each reserve's contract address to a monitored asset | **Done** (finding 5); the endpoint that uses it is Week 2 |
| Exposure comparison rule in `docs/methodology` | **Open, Al's decision** |
| Statement 01 sign-off | **Open, Al's** |
| First customer interviews scheduled | **Not started** (supporting, not funded) |

## 6. Needs Al

1. **Zone row.** `internal/blend` has no row in the zone table of `CLAUDE.md`, and that
   file is YELLOW because it is Claude's own brief, so Claude did not edit it.
   Proposed row:
   `| internal/blend | YELLOW | read only Soroban RPC reads of Blend pools. Simulates, never signs or submits. Reports what a contract returned at a ledger and compares nothing against Keel's figures: the exposure comparison rule is RED and lives in docs/methodology |`
   P2-9 in `scripts/audit-verification.sh` reads `git ls-files`, so it reports the
   directory as unowned once these files are committed without the row.
2. **Review the toolchain change** (section 3.1) before any deploy or the next
   scheduled recorder run.
3. **Decide the exposure comparison rule** (statement 01 section 5) and sign
   statement 01. It does not block the next code steps, but it is due by the end of
   Week 1 and the endpoints cannot be written without it.
4. **Apply migration 0012 to your database** (`make up && make migrate`). It is the
   only step that changes a database you own, so it is yours to run, in the same way
   `scripts/deploy/` leaves applying to you. After that, `go run ./cmd/keel blend` is
   the first real ingestion. Nothing has been committed.

## 7. Next steps, in order

1. Decide statement 02: what the Exposure Map shows for a reserve Keel does not
   measure (15 of the 28 reserves with supply, including USDC).
2. Oracle source class per reserve, which needs a decision on how an oracle contract
   is classified (read the oracle's own interface, or a reviewed table).
3. Cross-check at least 10 reserves against the contract getters called directly and
   against the Blend web app at the same ledger.
4. Schedule `keel blend` (at least weekly, daily is better for the Exposure Map) the
   way `holders` and `trades` are scheduled.
5. Endpoints and OpenAPI examples (Week 2), after the comparison rule exists.

## Sign-off

| Role | Name | Date | Decision |
| --- | --- | --- | --- |
| Builder | Al | 23 November | Accepted |
