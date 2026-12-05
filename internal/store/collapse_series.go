package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// SeriesTail is the part of one asset's `horizon` series under one methodology
// version that comes after a given ledger, oldest first: ledger, close time and
// band, which is all the collapse rule reads.
type SeriesTail struct {
	Asset    Asset
	Readings []domain.SeriesReading
}

// SeriesKey names one stored reading of one asset's `horizon` series.
type SeriesKey struct {
	AssetID   int
	LedgerSeq uint32
}

// SignalReading is one stored reading as a published collapse event names it: the
// bracket readings of a marker carry their computedAt, and the `at` reading its
// flags (contract 1.15.0, SignalEvent).
type SignalReading struct {
	TransitionReading
	Flags []domain.Flag
}

// HorizonSeriesAfter returns, for every asset, the readings of its `horizon`
// series under methodologyVersion whose ledger is above after[asset id], oldest
// first. An asset missing from after is read whole. An asset with no reading past
// its mark is left out.
//
// WHY A TAIL AND NOT THE SERIES. The feed and the stream compute DEC-030's events
// over each whole series, as /history does, and on production on 3 December 2026
// reading every whole series took the whole metrics table, about 1.1 GB, on every
// feed request and every 15 s stream poll. That read was reverted (PR #23). The
// caller now keeps each series in memory and asks only for what it has not seen,
// which between two scan rounds is nothing and after one is a reading per asset.
// The definition still runs over the whole series; only the read is incremental.
//
// THE SHAPE IS Transitions': the asset list is MATERIALIZED so each mark is joined
// once, and each asset's tail is a LATERAL range scan with OFFSET 0, so the planner
// cannot flatten it into one scan of the table. Every column read is in migration
// 0013's covering index, so each scan is index-only. No flags are read here; they
// are an array the index does not hold, and only a handful of readings need them,
// which is SignalReadings.
//
// Rejected alternative: storing the events as the scanner writes readings. It would
// make this a lookup, and give the definition a second home that a methodology
// change would have to migrate.
func (s *Store) HorizonSeriesAfter(ctx context.Context, methodologyVersion string, after map[int]uint32) ([]SeriesTail, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	// Sorted, so the same marks always send the same parameters (rule 2).
	ids := make([]int64, 0, len(after))
	for id := range after {
		ids = append(ids, int64(id))
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	seqs := make([]int64, len(ids))
	for i, id := range ids {
		seqs[i] = int64(after[int(id)])
	}

	rows, err := s.db.QueryContext(ctx, `
		WITH marks AS MATERIALIZED (
		    SELECT a.id AS asset_id, COALESCE(x.after_seq, -1) AS after_seq
		      FROM assets a
		      LEFT JOIN unnest($2::bigint[], $3::bigint[]) AS x(asset_id, after_seq) ON x.asset_id = a.id
		)
		SELECT a.id, a.code, a.issuer, a.type, a.quote_code, a.quote_issuer, a.quote_type, a.active,
		       COALESCE(a.selection_note, ''),
		       t.ledger_seq, t.ledger_closed_at, t.band
		  FROM marks k
		  JOIN assets a ON a.id = k.asset_id
		 CROSS JOIN LATERAL (
		      SELECT m.ledger_seq, m.ledger_closed_at, m.band
		        FROM metrics m
		       WHERE m.asset_id = k.asset_id AND m.methodology_version = $1 AND m.data_source = 'horizon'
		         AND m.ledger_seq > k.after_seq
		       ORDER BY m.ledger_seq
		      OFFSET 0) t
		 ORDER BY a.id, t.ledger_seq`,
		methodologyVersion, ids, seqs)
	if err != nil {
		return nil, fmt.Errorf("store: horizon series after: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []SeriesTail
	for rows.Next() {
		var (
			a                   Asset
			issuer, quoteIssuer sql.NullString
			typ, quoteType      string
			seq                 int64
			closed              time.Time
			band                string
		)
		if err := rows.Scan(&a.ID, &a.Base.Code, &issuer, &typ,
			&a.Quote.Code, &quoteIssuer, &quoteType, &a.Active, &a.SelectionNote,
			&seq, &closed, &band); err != nil {
			return nil, fmt.Errorf("store: horizon series after: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].Asset.ID != a.ID {
			a.Base.Issuer = issuer.String
			a.Base.Type = domain.AssetType(typ)
			a.Quote.Issuer = quoteIssuer.String
			a.Quote.Type = domain.AssetType(quoteType)
			out = append(out, SeriesTail{Asset: a})
		}
		last := &out[len(out)-1]
		last.Readings = append(last.Readings, domain.SeriesReading{LedgerSeq: uint32(seq), LedgerClosedAt: closed.UTC(), Band: domain.Band(band)})
	}
	return out, rows.Err()
}

// SignalReadings returns the named readings of `horizon` series under
// methodologyVersion with their computedAt and flags, which a published collapse
// event carries on its bracket readings and the series in memory does not. A key
// with no stored reading is absent from the map.
//
// A stored reading never changes, so a caller may keep what this returns.
func (s *Store) SignalReadings(ctx context.Context, methodologyVersion string, keys []SeriesKey) (map[SeriesKey]SignalReading, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	out := make(map[SeriesKey]SignalReading, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	sorted := append([]SeriesKey(nil), keys...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].AssetID != sorted[j].AssetID {
			return sorted[i].AssetID < sorted[j].AssetID
		}
		return sorted[i].LedgerSeq < sorted[j].LedgerSeq
	})
	ids := make([]int64, len(sorted))
	seqs := make([]int64, len(sorted))
	for i, k := range sorted {
		ids[i], seqs[i] = int64(k.AssetID), int64(k.LedgerSeq)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT m.asset_id, m.ledger_seq, m.ledger_closed_at, m.computed_at, m.band, to_jsonb(m.flags)
		  FROM unnest($2::bigint[], $3::bigint[]) AS k(asset_id, ledger_seq)
		  JOIN metrics m ON m.asset_id = k.asset_id AND m.ledger_seq = k.ledger_seq
		                AND m.methodology_version = $1 AND m.data_source = 'horizon'`,
		methodologyVersion, ids, seqs)
	if err != nil {
		return nil, fmt.Errorf("store: signal readings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			assetID          int
			seq              int64
			closed, computed time.Time
			band             string
			flagsBody        []byte
		)
		if err := rows.Scan(&assetID, &seq, &closed, &computed, &band, &flagsBody); err != nil {
			return nil, fmt.Errorf("store: signal readings: %w", err)
		}
		flags, err := decodeTextArray(flagsBody, "flags")
		if err != nil {
			return nil, fmt.Errorf("store: signal readings: %w", err)
		}
		out[SeriesKey{AssetID: assetID, LedgerSeq: uint32(seq)}] = SignalReading{
			TransitionReading: TransitionReading{LedgerSeq: uint32(seq), LedgerClosedAt: closed.UTC(), ComputedAt: computed.UTC(), Band: domain.Band(band)},
			Flags:             toFlags(flags),
		}
	}
	return out, rows.Err()
}
