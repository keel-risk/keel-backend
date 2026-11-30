-- Raw reads of Blend v2 lending pools, ledger stamped, never overwritten.
--
-- SOW 2, Deliverable 1, Week 1: "store raw reads with ledger provenance". This is
-- the table the Lending Exposure Map reads from. It holds what a pool contract
-- returned at a ledger and nothing derived from it: no comparison against Keel's
-- depth figures, no safe size, no ratio. The exposure comparison rule is a
-- methodology decision that does not exist yet (docs/funding/
-- sow-2-statement-01-blend-v2-pool-count.md section 5), and a column computed
-- under a rule nobody has chosen would be a decision made in a migration.
--
-- TWO TABLES AND NOT ONE JSONB COLUMN OF RESERVES, which is the shape 0008 and
-- 0011 chose for notes. Those are produced together, read together and never
-- filtered. A reserve is the opposite: the whole point of the Exposure Map is to
-- join each reserve's asset to Keel's figures for the same asset, and to sum a
-- reserve across pools, so the asset has to be a column that can be indexed and
-- joined and the amounts have to be NUMERIC that can be added in SQL.
--
-- WHAT A POOL READING IS. One row per pool per ledger per methodology version, the
-- same key shape rule 3 of internal/store/CLAUDE.md gives metrics. A second read
-- of the same pool at the same ledger is the same measurement taken twice and is
-- refused (ON CONFLICT DO NOTHING in the Go), because a re-run that changed a
-- stored number would make the series useless as evidence.
--
-- ledger_consistent IS STORED, NOT ASSUMED. A pool read is several RPC calls and
-- each reports its own latest ledger. internal/blend retries to land them on one
-- ledger and, failing that, returns the reading flagged inconsistent rather than
-- dropping it. The 4 November census kept only the first call's ledger, so it
-- could not tell the two cases apart.
--
-- WHAT IS DELIBERATELY NOT HERE. The oracle's SOURCE CLASS (SDEX, external feed,
-- NAV). The reader returns the oracle contract address and this table stores it;
-- how an oracle is classified has not been decided, and a column added now would
-- either be empty or hold a guess. It is a later migration, on its own decision.
--
-- ASSET IDENTITY. A reserve's asset is a Soroban contract address (the stellar
-- asset contract of a classic asset, or a native token), while Keel keys assets by
-- code and issuer. Joining the two means deriving the contract address of each
-- monitored asset, which is deterministic. That mapping is not stored here; this
-- table keeps the address the pool reported, exactly.

-- ---------------------------------------------------------------- runs.kind
--
-- A fifth kind, for the reason 0006 and 0009 each gave for theirs: the pass opens
-- and closes a run row so an operator can see when it last succeeded, and a kind
-- borrowed from `scan` would make two different jobs indistinguishable.
ALTER TABLE runs DROP CONSTRAINT IF EXISTS runs_kind_check;
ALTER TABLE runs ADD CONSTRAINT runs_kind_check
    CHECK (kind IN ('scan', 'replay', 'holders', 'trades', 'blend'));

CREATE TABLE IF NOT EXISTS blend_pool_readings (
    id       BIGSERIAL PRIMARY KEY,

    -- The run that produced it. Nullable for the same reason holder_readings
    -- allows it: a reading taken by hand for an evidence file is still a reading.
    run_id   BIGINT REFERENCES runs (id),

    fetched_at          TIMESTAMPTZ NOT NULL,
    methodology_version TEXT        NOT NULL,

    -- The pool contract, a C... address.
    pool        TEXT   NOT NULL CHECK (pool LIKE 'C%'),

    -- The ledger of the first call of the read, and whether every call agreed.
    ledger_seq        BIGINT  NOT NULL CHECK (ledger_seq > 0),
    ledger_consistent BOOLEAN NOT NULL,

    -- The pool's own status code and its label. NO CHECK ON THE CODE: Blend v2
    -- defines 0 to 6 today, and a pool reporting a value this build has never seen
    -- is exactly the reading worth keeping, so the label is 'unknown' and the code
    -- is stored as returned.
    status       INT  NOT NULL,
    status_label TEXT NOT NULL,

    -- The oracle contract the pool is configured with, as returned.
    oracle       TEXT NOT NULL,

    UNIQUE (pool, ledger_seq, methodology_version)
);

CREATE INDEX IF NOT EXISTS blend_pool_readings_newest
    ON blend_pool_readings (pool, methodology_version, ledger_seq DESC);

CREATE TABLE IF NOT EXISTS blend_reserve_readings (
    id               BIGSERIAL PRIMARY KEY,
    pool_reading_id  BIGINT NOT NULL REFERENCES blend_pool_readings (id) ON DELETE CASCADE,

    -- The position in the pool's reserve list, so the list can be put back in the
    -- order the contract returned it.
    ordinal          INT    NOT NULL CHECK (ordinal >= 0),

    -- The asset's contract address, exactly as the pool reported it.
    asset            TEXT   NOT NULL,
    decimals         INT    NOT NULL CHECK (decimals >= 0),

    -- In whole tokens, to the token's decimals. supplied is floor(b_supply * b_rate / 1e12)
    -- (the contract's fixed_mul_floor) and borrowed is CEIL(d_supply * d_rate / 1e12) (its
    -- fixed_mul_ceil): what the pool owes depositors rounds down and what borrowers owe
    -- rounds up. NUMERIC, never a float. Non negative because a pool cannot hold a
    -- negative balance.
    supplied         NUMERIC NOT NULL CHECK (supplied >= 0),
    borrowed         NUMERIC NOT NULL CHECK (borrowed >= 0),

    -- The four integers those two come from, kept so a reader can redo the
    -- arithmetic without trusting the Go. i128 has at most 39 digits.
    b_supply_raw     NUMERIC NOT NULL CHECK (b_supply_raw >= 0),
    b_rate_raw       NUMERIC NOT NULL CHECK (b_rate_raw >= 0),
    d_supply_raw     NUMERIC NOT NULL CHECK (d_supply_raw >= 0),
    d_rate_raw       NUMERIC NOT NULL CHECK (d_rate_raw >= 0),

    -- Reserve configuration. NULL means the contract did not return the field,
    -- which is not the same as zero, and for enabled the difference is the whole
    -- meaning: NULL is unknown, FALSE is a reserve that cannot be used.
    reserve_index    INT,
    c_factor         INT,
    l_factor         INT,
    enabled          BOOLEAN,
    supply_cap       NUMERIC CHECK (supply_cap IS NULL OR supply_cap >= 0),

    -- The ledger THIS reserve was read at. It equals the pool's ledger_seq when the
    -- pool row is consistent and may differ when it is not.
    ledger_seq       BIGINT NOT NULL CHECK (ledger_seq > 0),

    UNIQUE (pool_reading_id, ordinal),
    UNIQUE (pool_reading_id, asset)
);

-- The join the Exposure Map exists for: a reserve's asset against everything else
-- keyed by asset, and one asset across every pool that lists it.
CREATE INDEX IF NOT EXISTS blend_reserve_readings_asset
    ON blend_reserve_readings (asset, pool_reading_id);

COMMENT ON TABLE blend_pool_readings IS
    'Raw Blend v2 pool reads at a ledger. Never overwritten. Carries no derived exposure '
    'figure; the comparison rule is a methodology decision. See migrations/0012.';
COMMENT ON COLUMN blend_pool_readings.ledger_consistent IS
    'TRUE when every RPC call of the read reported the same ledger. FALSE readings are kept.';
COMMENT ON COLUMN blend_reserve_readings.supplied IS
    'Whole tokens: floor(b_supply * b_rate / 1e12) scaled by decimals. See migrations/0012.';
COMMENT ON COLUMN blend_reserve_readings.borrowed IS
    'Whole tokens: CEIL(d_supply * d_rate / 1e12) scaled by decimals, rounded up as the pool contract does. See migrations/0012.';
