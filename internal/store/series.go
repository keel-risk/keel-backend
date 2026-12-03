package store

import (
	"context"
	"fmt"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// SeriesBands returns every stored reading of one series, oldest first, as the
// collapse rule reads it: ledger, close time and band, and nothing else.
//
// ONE SERIES AND ALL OF IT. A collapse event is computed over the whole series,
// never over a window, because an event that began before the window would
// otherwise read as open at the start (docs/methodology/13-collapse-timeline.md
// section 9, DEC-030 4.4). So there is no window and no limit here. The rows are
// three narrow columns and the read walks idx_metrics_history_series, whose key
// is exactly this series; a year at the 15 minute scan cadence is about 35,000
// of them.
//
// Rejected alternative: reading the series from the window's start back to the
// last clean run before it. It reads less, and it needs the rule's own state to
// know where to stop, which puts methodology into the store.
func (s *Store) SeriesBands(ctx context.Context, assetID int, methodologyVersion string, source domain.DataSource) ([]domain.SeriesReading, error) {
	if methodologyVersion == "" {
		methodologyVersion = domain.MethodologyVersion
	}
	if source == "" {
		source = domain.DataSourceHorizon
	}
	if !source.Valid() {
		return nil, fmt.Errorf("store: data source %q is not one of the four", source)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT ledger_seq, ledger_closed_at, band
		  FROM metrics
		 WHERE asset_id = $1 AND methodology_version = $2 AND data_source = $3
		 ORDER BY ledger_seq ASC`,
		assetID, methodologyVersion, string(source))
	if err != nil {
		return nil, fmt.Errorf("store: series bands asset %d: %w", assetID, err)
	}
	defer func() { _ = rows.Close() }()

	var out []domain.SeriesReading
	for rows.Next() {
		var (
			seq    int64
			closed time.Time
			band   string
		)
		if err := rows.Scan(&seq, &closed, &band); err != nil {
			return nil, fmt.Errorf("store: series bands asset %d: %w", assetID, err)
		}
		out = append(out, domain.SeriesReading{LedgerSeq: uint32(seq), LedgerClosedAt: closed.UTC(), Band: domain.Band(band)})
	}
	return out, rows.Err()
}
