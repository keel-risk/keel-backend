// The blend_pool_readings and blend_reserve_readings tables: raw reads of Blend v2
// lending pools, ledger stamped, for the Lending Exposure Map.
//
// migrations/0012_blend_pool_readings.sql carries the argument for the shape. This
// file only stores what internal/blend read and returns it. It computes nothing:
// no ratio against Keel's figures, because the exposure comparison rule is a
// methodology decision that has not been made.
//
// THE DECISION THIS FILE MAKES, in three sentences. A pool and all its reserves
// are written by ONE statement, a data modifying CTE that inserts the pool row and
// then the reserve rows from a JSONB array, so a reading is stored whole or not at
// all. The alternative rejected: BeginTx and two inserts, which is the usual idiom
// and needs a transaction that Store does not expose (its tests hand it a
// transaction as the dbtx, and a nested one is not available). The CTE costs a
// less obvious statement and buys atomicity with no new surface on Store.
//
// NO OVERWRITE. A second reading of the same pool at the same ledger under the
// same methodology version is refused and reported as not inserted, which is the
// rule SaveMetrics follows and for the same reason.

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// BlendReserve is one reserve of a stored pool reading.
//
// The four Raw fields are the integers the pool contract returned, as decimal
// strings; Supplied and Borrowed are derived from them by internal/blend and are
// stored beside them so a reader can check the derivation. A nil optional means
// the contract did not return that field, which is not zero.
type BlendReserve struct {
	Asset    string
	Decimals int
	Supplied decimal.Decimal
	Borrowed decimal.Decimal

	BSupplyRaw string
	BRateRaw   string
	DSupplyRaw string
	DRateRaw   string

	ReserveIndex *int
	CFactor      *int
	LFactor      *int
	Enabled      *bool
	SupplyCap    *decimal.Decimal

	LedgerSeq int64
}

// BlendPoolReading is one pool at one ledger, with its reserves in the order the
// contract listed them.
type BlendPoolReading struct {
	ID                 int64
	RunID              *int64
	FetchedAt          time.Time
	MethodologyVersion string

	Pool             string
	LedgerSeq        int64
	LedgerConsistent bool
	Status           int
	StatusLabel      string
	Oracle           string

	Reserves []BlendReserve
}

// reserveRow is the wire shape of one reserve inside the JSONB parameter. Every
// number is a STRING, for the reason store.go gives at its head.
type reserveRow struct {
	Ordinal      int     `json:"ordinal"`
	Asset        string  `json:"asset"`
	Decimals     int     `json:"decimals"`
	Supplied     string  `json:"supplied"`
	Borrowed     string  `json:"borrowed"`
	BSupplyRaw   string  `json:"b_supply_raw"`
	BRateRaw     string  `json:"b_rate_raw"`
	DSupplyRaw   string  `json:"d_supply_raw"`
	DRateRaw     string  `json:"d_rate_raw"`
	ReserveIndex *int    `json:"reserve_index"`
	CFactor      *int    `json:"c_factor"`
	LFactor      *int    `json:"l_factor"`
	Enabled      *bool   `json:"enabled"`
	SupplyCap    *string `json:"supply_cap"`
	LedgerSeq    int64   `json:"ledger_seq"`
}

// SaveBlendPoolReading stores a pool and its reserves atomically. inserted is
// false, with a nil error, when a reading for this pool, ledger and methodology
// version already exists: nothing is written and the stored row is left alone.
func (s *Store) SaveBlendPoolReading(ctx context.Context, r BlendPoolReading) (id int64, inserted bool, err error) {
	if err := validBlendPoolReading(r); err != nil {
		return 0, false, err
	}
	rows := make([]reserveRow, len(r.Reserves))
	for i, v := range r.Reserves {
		row := reserveRow{
			Ordinal: i, Asset: v.Asset, Decimals: v.Decimals,
			Supplied: v.Supplied.String(), Borrowed: v.Borrowed.String(),
			BSupplyRaw: v.BSupplyRaw, BRateRaw: v.BRateRaw, DSupplyRaw: v.DSupplyRaw, DRateRaw: v.DRateRaw,
			ReserveIndex: v.ReserveIndex, CFactor: v.CFactor, LFactor: v.LFactor, Enabled: v.Enabled,
			LedgerSeq: v.LedgerSeq,
		}
		if v.SupplyCap != nil {
			c := v.SupplyCap.String()
			row.SupplyCap = &c
		}
		rows[i] = row
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		return 0, false, fmt.Errorf("store: encode reserves of pool %s: %w", r.Pool, err)
	}

	err = s.db.QueryRowContext(ctx, `
		WITH p AS (
			INSERT INTO blend_pool_readings (
				run_id, fetched_at, methodology_version, pool,
				ledger_seq, ledger_consistent, status, status_label, oracle)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (pool, ledger_seq, methodology_version) DO NOTHING
			RETURNING id
		), r AS (
			INSERT INTO blend_reserve_readings (
				pool_reading_id, ordinal, asset, decimals, supplied, borrowed,
				b_supply_raw, b_rate_raw, d_supply_raw, d_rate_raw,
				reserve_index, c_factor, l_factor, enabled, supply_cap, ledger_seq)
			SELECT p.id, x.ordinal, x.asset, x.decimals, x.supplied::numeric, x.borrowed::numeric,
			       x.b_supply_raw::numeric, x.b_rate_raw::numeric, x.d_supply_raw::numeric, x.d_rate_raw::numeric,
			       x.reserve_index, x.c_factor, x.l_factor, x.enabled, x.supply_cap::numeric, x.ledger_seq
			  FROM p, jsonb_to_recordset($10::jsonb) AS x(
			       ordinal int, asset text, decimals int, supplied text, borrowed text,
			       b_supply_raw text, b_rate_raw text, d_supply_raw text, d_rate_raw text,
			       reserve_index int, c_factor int, l_factor int, enabled boolean,
			       supply_cap text, ledger_seq bigint)
			RETURNING 1
		)
		SELECT id FROM p`,
		r.RunID, r.FetchedAt.UTC(), r.MethodologyVersion, r.Pool,
		r.LedgerSeq, r.LedgerConsistent, r.Status, r.StatusLabel, r.Oracle, string(payload),
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("store: save blend pool reading %s at ledger %d: %w", r.Pool, r.LedgerSeq, err)
	}
	return id, true, nil
}

// LatestBlendPoolReading returns the newest reading of one pool under a
// methodology version, ErrNotFound when there is none.
func (s *Store) LatestBlendPoolReading(ctx context.Context, pool, methodologyVersion string) (BlendPoolReading, error) {
	row := s.db.QueryRowContext(ctx, blendPoolSelect+`
		 WHERE pool = $1 AND methodology_version = $2
		 ORDER BY ledger_seq DESC, id DESC
		 LIMIT 1`, pool, methodologyVersion)
	p, err := scanBlendPool(row)
	if errors.Is(err, sql.ErrNoRows) {
		return BlendPoolReading{}, ErrNotFound
	}
	if err != nil {
		return BlendPoolReading{}, fmt.Errorf("store: latest blend reading of %s: %w", pool, err)
	}
	if err := s.attachBlendReserves(ctx, []*BlendPoolReading{&p}); err != nil {
		return BlendPoolReading{}, err
	}
	return p, nil
}

// LatestBlendPoolReadings returns the newest reading of every pool under a
// methodology version, ordered by pool address so the order is reproducible.
func (s *Store) LatestBlendPoolReadings(ctx context.Context, methodologyVersion string) ([]BlendPoolReading, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ON (pool)
		       id, run_id, fetched_at, methodology_version, pool, ledger_seq,
		       ledger_consistent, status, status_label, oracle
		  FROM blend_pool_readings
		 WHERE methodology_version = $1
		 ORDER BY pool, ledger_seq DESC, id DESC`, methodologyVersion)
	if err != nil {
		return nil, fmt.Errorf("store: latest blend readings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []BlendPoolReading
	for rows.Next() {
		p, err := scanBlendPool(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ptrs := make([]*BlendPoolReading, len(out))
	for i := range out {
		ptrs[i] = &out[i]
	}
	if err := s.attachBlendReserves(ctx, ptrs); err != nil {
		return nil, err
	}
	return out, nil
}

const blendPoolSelect = `
		SELECT id, run_id, fetched_at, methodology_version, pool, ledger_seq,
		       ledger_consistent, status, status_label, oracle
		  FROM blend_pool_readings`

func scanBlendPool(sc scanner) (BlendPoolReading, error) {
	var (
		p     BlendPoolReading
		runID sql.NullInt64
	)
	if err := sc.Scan(&p.ID, &runID, &p.FetchedAt, &p.MethodologyVersion, &p.Pool, &p.LedgerSeq,
		&p.LedgerConsistent, &p.Status, &p.StatusLabel, &p.Oracle); err != nil {
		return BlendPoolReading{}, err
	}
	if runID.Valid {
		v := runID.Int64
		p.RunID = &v
	}
	p.FetchedAt = p.FetchedAt.UTC()
	return p, nil
}

// attachBlendReserves reads the reserves of the given pools in one query and puts
// each reserve on its pool, in the order the contract listed them.
func (s *Store) attachBlendReserves(ctx context.Context, pools []*BlendPoolReading) error {
	if len(pools) == 0 {
		return nil
	}
	byID := make(map[int64]*BlendPoolReading, len(pools))
	ids := make([]int64, 0, len(pools))
	for _, p := range pools {
		byID[p.ID] = p
		ids = append(ids, p.ID)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT pool_reading_id, asset, decimals, supplied::text, borrowed::text,
		       b_supply_raw::text, b_rate_raw::text, d_supply_raw::text, d_rate_raw::text,
		       reserve_index, c_factor, l_factor, enabled, supply_cap::text, ledger_seq
		  FROM blend_reserve_readings
		 WHERE pool_reading_id = ANY($1::bigint[])
		 ORDER BY pool_reading_id, ordinal`, ids)
	if err != nil {
		return fmt.Errorf("store: blend reserves: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			poolID             int64
			v                  BlendReserve
			supplied, borrowed string
			bs, br, ds, dr     string
			index, cf, lf      sql.NullInt64
			enabled            sql.NullBool
			supplyCap          sql.NullString
		)
		if err := rows.Scan(&poolID, &v.Asset, &v.Decimals, &supplied, &borrowed,
			&bs, &br, &ds, &dr, &index, &cf, &lf, &enabled, &supplyCap, &v.LedgerSeq); err != nil {
			return err
		}
		if v.Supplied, err = decimal.NewFromString(supplied); err != nil {
			return fmt.Errorf("store: column supplied: %q: %w", supplied, err)
		}
		if v.Borrowed, err = decimal.NewFromString(borrowed); err != nil {
			return fmt.Errorf("store: column borrowed: %q: %w", borrowed, err)
		}
		v.BSupplyRaw, v.BRateRaw, v.DSupplyRaw, v.DRateRaw = bs, br, ds, dr
		v.ReserveIndex, v.CFactor, v.LFactor = nullIntPtr(index), nullIntPtr(cf), nullIntPtr(lf)
		if enabled.Valid {
			b := enabled.Bool
			v.Enabled = &b
		}
		if v.SupplyCap, err = readNumeric(supplyCap, "supply_cap"); err != nil {
			return err
		}
		byID[poolID].Reserves = append(byID[poolID].Reserves, v)
	}
	return rows.Err()
}

func nullIntPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

// validBlendPoolReading refuses what the schema would refuse, earlier and with the
// field named, which is the habit validTradeReading sets.
func validBlendPoolReading(r BlendPoolReading) error {
	switch {
	case r.Pool == "":
		return errors.New("store: blend pool reading has no pool address")
	case r.LedgerSeq <= 0:
		return fmt.Errorf("store: blend pool reading of %s has no ledger sequence", r.Pool)
	case r.MethodologyVersion == "":
		return fmt.Errorf("store: blend pool reading of %s has no methodology version", r.Pool)
	case r.Oracle == "":
		return fmt.Errorf("store: blend pool reading of %s has no oracle", r.Pool)
	case r.FetchedAt.IsZero():
		return fmt.Errorf("store: blend pool reading of %s has no fetch time", r.Pool)
	}
	seen := make(map[string]bool, len(r.Reserves))
	for i, v := range r.Reserves {
		switch {
		case v.Asset == "":
			return fmt.Errorf("store: reserve %d of pool %s has no asset", i, r.Pool)
		case seen[v.Asset]:
			return fmt.Errorf("store: pool %s lists reserve %s twice", r.Pool, v.Asset)
		case v.Supplied.IsNegative() || v.Borrowed.IsNegative():
			return fmt.Errorf("store: reserve %s of pool %s has a negative balance", v.Asset, r.Pool)
		case v.LedgerSeq <= 0:
			return fmt.Errorf("store: reserve %s of pool %s has no ledger sequence", v.Asset, r.Pool)
		}
		seen[v.Asset] = true
	}
	return nil
}
