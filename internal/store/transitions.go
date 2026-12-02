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
// Rows are ordered by the later reading's close time, then by asset identity and
// ledger, so two calls over the same rows return the same order (rule 2).
func (s *Store) Transitions(ctx context.Context, since time.Time, methodologyVersion string) ([]Transition, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	rows, err := s.db.QueryContext(ctx, `
		WITH start AS (
		    SELECT asset_id, max(ledger_seq) AS from_seq
		      FROM metrics
		     WHERE data_source = 'horizon' AND methodology_version = $1
		       AND ledger_closed_at < $2
		     GROUP BY asset_id
		), series AS (
		    SELECT m.asset_id, m.ledger_seq, m.ledger_closed_at, m.computed_at, m.band, m.flags,
		           lag(m.ledger_seq)       OVER w AS prev_seq,
		           lag(m.ledger_closed_at) OVER w AS prev_closed,
		           lag(m.computed_at)      OVER w AS prev_computed,
		           lag(m.band)             OVER w AS prev_band
		      FROM metrics m
		      LEFT JOIN start st ON st.asset_id = m.asset_id
		     WHERE m.data_source = 'horizon' AND m.methodology_version = $1
		       AND m.ledger_seq >= COALESCE(st.from_seq, 0)
		    WINDOW w AS (PARTITION BY m.asset_id ORDER BY m.ledger_seq)
		)
		SELECT a.id, a.code, a.issuer, a.type, a.quote_code, a.quote_issuer, a.quote_type, a.active,
		       COALESCE(a.selection_note, ''),
		       s.prev_seq, s.prev_closed, s.prev_computed, s.prev_band,
		       s.ledger_seq, s.ledger_closed_at, s.computed_at, s.band, to_jsonb(s.flags)
		  FROM series s
		  JOIN assets a ON a.id = s.asset_id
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
