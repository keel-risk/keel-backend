package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// SignalReading is one stored reading as a published collapse event names it: the
// bracket readings of a marker carry their computedAt, and the `at` reading its
// flags (contract 1.15.0, SignalEvent).
type SignalReading struct {
	TransitionReading
	Flags []domain.Flag
}

// SignalSeries is one whole `horizon` series under one methodology version, oldest
// first, which is what the collapse rule is computed over.
type SignalSeries struct {
	Asset              Asset
	DataSource         domain.DataSource
	MethodologyVersion string
	Readings           []SignalReading
}

// CollapseSeries returns, for every asset whose `horizon` series under
// methodologyVersion holds at least one CRITICAL reading, the whole of that series.
// The feed and the stream compute the DEC-030 events from it, so that a
// collapse_entry and a collapse_exit carry the same brackets /history sends
// (docs/methodology/13-collapse-timeline.md sections 9 and 11.2).
//
// WHOLE SERIES, for the reason SeriesBands gives: an event that began before the
// feed's window must not read as open at its start. Only `horizon`, because only
// `horizon` series are published (DEC-031 point 2).
//
// AN ASSET THAT WAS NEVER CRITICAL IS NOT READ, because it can hold no collapse
// event: an event opens on a CRITICAL reading (DEC-030 point 2). The subquery walks
// idx_metrics_band_bad. This is a filter on the input and not a rule of the output,
// so it puts no methodology into the store beyond the one band name.
//
// Rejected alternative: storing the events as the scanner writes readings. It
// would make the API cheaper per request, and it would give the definition a
// second home that a methodology change has to migrate, where computing at read
// time follows the code that /history already runs.
func (s *Store) CollapseSeries(ctx context.Context, methodologyVersion string) ([]SignalSeries, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.code, a.issuer, a.type, a.quote_code, a.quote_issuer, a.quote_type, a.active,
		       COALESCE(a.selection_note, ''),
		       m.ledger_seq, m.ledger_closed_at, m.computed_at, m.band, to_jsonb(m.flags)
		  FROM metrics m
		  JOIN assets a ON a.id = m.asset_id
		 WHERE m.data_source = 'horizon' AND m.methodology_version = $1
		   AND m.asset_id IN (
		       SELECT DISTINCT asset_id FROM metrics
		        WHERE band = 'CRITICAL' AND data_source = 'horizon' AND methodology_version = $1)
		 ORDER BY m.asset_id, m.ledger_seq`,
		methodologyVersion)
	if err != nil {
		return nil, fmt.Errorf("store: collapse series: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []SignalSeries
	for rows.Next() {
		var (
			a                   Asset
			issuer, quoteIssuer sql.NullString
			typ, quoteType      string
			r                   SignalReading
			seq                 int64
			closed, computed    time.Time
			band                string
			flagsBody           []byte
		)
		if err := rows.Scan(&a.ID, &a.Base.Code, &issuer, &typ,
			&a.Quote.Code, &quoteIssuer, &quoteType, &a.Active, &a.SelectionNote,
			&seq, &closed, &computed, &band, &flagsBody); err != nil {
			return nil, fmt.Errorf("store: collapse series: %w", err)
		}
		flags, err := decodeTextArray(flagsBody, "flags")
		if err != nil {
			return nil, fmt.Errorf("store: collapse series: %w", err)
		}
		r.LedgerSeq = uint32(seq)
		r.LedgerClosedAt = closed.UTC()
		r.ComputedAt = computed.UTC()
		r.Band = domain.Band(band)
		r.Flags = toFlags(flags)

		if n := len(out); n == 0 || out[n-1].Asset.ID != a.ID {
			a.Base.Issuer = issuer.String
			a.Base.Type = domain.AssetType(typ)
			a.Quote.Issuer = quoteIssuer.String
			a.Quote.Type = domain.AssetType(quoteType)
			out = append(out, SignalSeries{Asset: a, DataSource: domain.DataSourceHorizon, MethodologyVersion: methodologyVersion})
		}
		last := &out[len(out)-1]
		last.Readings = append(last.Readings, r)
	}
	return out, rows.Err()
}
