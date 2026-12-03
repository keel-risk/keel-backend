package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// TransitionReading is one of the two stored readings that bracket a band
// transition.
type TransitionReading struct {
	LedgerSeq      uint32
	LedgerClosedAt time.Time
	ComputedAt     time.Time
	Band           domain.Band
}

// Transition is a change of band between two consecutive stored readings of one
// series (DEC-031 point 1, docs/methodology/13-collapse-timeline.md section 11).
// Flags are the ones triggered on Later.
type Transition struct {
	Asset              Asset
	DataSource         domain.DataSource
	MethodologyVersion string
	Earlier            TransitionReading
	Later              TransitionReading
	Flags              []domain.Flag
}

// Transitions returns every band transition of every `horizon` series under
// methodologyVersion whose later reading's ledger closed at or after since,
// oldest first.
//
// ONE SERIES, AS DEC-030 POINT 1 DEFINES IT. The pair is found with LAG over one
// asset's rows under one data source and one methodology version, so a version
// boundary is never a transition and a reconstruction is never paired with a live
// reading. Only `horizon` is read: DEC-031 point 2 publishes live readings only,
// and that is decided here rather than left to a caller.
//
// THE READING BEFORE `since` IS INCLUDED IN THE WINDOW OF EACH SERIES, and only
// that one. A transition whose later reading falls inside the window but whose
// earlier reading falls before it is still a transition inside the window, and a
// LAG over the window alone would read its first row as having no predecessor and
// drop it. Starting each series at its last reading before `since` keeps it,
// without scanning the whole history of every asset on every poll.
//
// THE SHAPE OF THE QUERY IS THE PERFORMANCE, and three parts of it are load
// bearing. Until 4 December 2026 it found each series' start with one GROUP BY
// over the table and read the series with a hash join, which is two sequential
// scans of every metrics row; on production on 3 December that was 12.7 s for a
// 7 day window, past the stream hub's 10 s poll timeout. Now:
//
//   - `bounds` is MATERIALIZED, so each asset's start is looked up once, by a
//     backward index scan. Without it the planner inlined the subquery into the
//     join filter and ran it once per metrics row: 290 s on production, measured
//     the same day, which is the failure this note exists to prevent.
//   - the series is read per asset through CROSS JOIN LATERAL with OFFSET 0, which
//     keeps the planner from flattening it back into one scan of the table. Each
//     asset is then an index range scan, index-only with migration 0013's
//     covering index.
//   - flags are joined back only for the rows that are a transition, because they
//     are an array the covering index does not hold.
//
// On a local copy of production's shape (612,000 rows): 9 ms over 24 hours and
// 63 ms over 7 days, against 1,075 ms before, with identical rows over windows of
// 1 day, 7 days, three months and the whole table (EXCEPT ALL both ways, zero).
// Without migration 0013 the same query took 220 ms. Rejected alternative: storing
// each transition as the scanner writes the reading, which would make this a
// lookup and give DEC-031's definition a second home that a methodology change
// would have to migrate.
//
// Rows are ordered by the later reading's close time, then by asset identity and
// ledger, so two calls over the same rows return the same order (rule 2).
func (s *Store) Transitions(ctx context.Context, since time.Time, methodologyVersion string) ([]Transition, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	rows, err := s.db.QueryContext(ctx, `
		WITH bounds AS MATERIALIZED (
		    SELECT a.id AS asset_id,
		           (SELECT m.ledger_seq FROM metrics m
		             WHERE m.asset_id = a.id AND m.methodology_version = $1 AND m.data_source = 'horizon'
		               AND m.ledger_closed_at < $2
		             ORDER BY m.ledger_seq DESC LIMIT 1) AS from_seq
		      FROM assets a
		), series AS (
		    SELECT s.asset_id, s.ledger_seq, s.ledger_closed_at, s.computed_at, s.band,
		           lag(s.ledger_seq)       OVER w AS prev_seq,
		           lag(s.ledger_closed_at) OVER w AS prev_closed,
		           lag(s.computed_at)      OVER w AS prev_computed,
		           lag(s.band)             OVER w AS prev_band
		      FROM bounds b
		     CROSS JOIN LATERAL (
		          SELECT m.asset_id, m.ledger_seq, m.ledger_closed_at, m.computed_at, m.band
		            FROM metrics m
		           WHERE m.asset_id = b.asset_id AND m.methodology_version = $1 AND m.data_source = 'horizon'
		             AND m.ledger_seq >= COALESCE(b.from_seq, 0)
		          OFFSET 0) s
		    WINDOW w AS (PARTITION BY s.asset_id ORDER BY s.ledger_seq)
		)
		SELECT a.id, a.code, a.issuer, a.type, a.quote_code, a.quote_issuer, a.quote_type, a.active,
		       COALESCE(a.selection_note, ''),
		       s.prev_seq, s.prev_closed, s.prev_computed, s.prev_band,
		       s.ledger_seq, s.ledger_closed_at, s.computed_at, s.band, to_jsonb(f.flags)
		  FROM series s
		  JOIN assets a ON a.id = s.asset_id
		  JOIN metrics f ON f.asset_id = s.asset_id AND f.ledger_seq = s.ledger_seq
		                AND f.methodology_version = $1 AND f.data_source = 'horizon'
		 WHERE s.prev_band IS NOT NULL AND s.prev_band <> s.band
		   AND s.ledger_closed_at >= $2
		 ORDER BY s.ledger_closed_at, a.code, a.issuer NULLS FIRST, s.ledger_seq`,
		methodologyVersion, since)
	if err != nil {
		return nil, fmt.Errorf("store: transitions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Transition
	for rows.Next() {
		var (
			t                   Transition
			issuer, quoteIssuer sql.NullString
			typ, quoteType      string
			prevBand, band      string
			flagsBody           []byte
			prevSeq, seq        int64
		)
		if err := rows.Scan(&t.Asset.ID, &t.Asset.Base.Code, &issuer, &typ,
			&t.Asset.Quote.Code, &quoteIssuer, &quoteType, &t.Asset.Active, &t.Asset.SelectionNote,
			&prevSeq, &t.Earlier.LedgerClosedAt, &t.Earlier.ComputedAt, &prevBand,
			&seq, &t.Later.LedgerClosedAt, &t.Later.ComputedAt, &band, &flagsBody); err != nil {
			return nil, fmt.Errorf("store: transitions: %w", err)
		}
		t.Asset.Base.Issuer = issuer.String
		t.Asset.Base.Type = domain.AssetType(typ)
		t.Asset.Quote.Issuer = quoteIssuer.String
		t.Asset.Quote.Type = domain.AssetType(quoteType)
		t.Earlier.LedgerSeq = uint32(prevSeq)
		t.Later.LedgerSeq = uint32(seq)
		t.Earlier.Band = domain.Band(prevBand)
		t.Later.Band = domain.Band(band)
		flags, err := decodeTextArray(flagsBody, "flags")
		if err != nil {
			return nil, fmt.Errorf("store: transitions: %w", err)
		}
		t.Flags = toFlags(flags)
		t.DataSource = domain.DataSourceHorizon
		t.MethodologyVersion = methodologyVersion
		out = append(out, t)
	}
	return out, rows.Err()
}
