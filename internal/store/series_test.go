package store

import (
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// One series is one asset under one data source and one methodology version
// (13-collapse-timeline.md section 1). Readings of another source or another
// version of the same asset must not appear in it, and it comes back oldest first.
func TestSeriesBandsReadsOneWholeSeries(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	closes := seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandCritical, domain.BandHigh)
	seedSeries(t, s, assetID, start.Add(time.Minute), 900000001, domain.DataSourceOffersImplied, domain.MethodologyVersion,
		domain.BandCritical)
	seedSeries(t, s, assetID, start.Add(2*time.Minute), 900000002, domain.DataSourceHorizon, "0.0.0-other",
		domain.BandCritical)

	got, err := s.SeriesBands(ctx, assetID, domain.MethodologyVersion, domain.DataSourceHorizon)
	if err != nil {
		t.Fatalf("SeriesBands: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d readings, want 3: another source or version was read: %+v", len(got), got)
	}
	wantBands := []domain.Band{domain.BandLow, domain.BandCritical, domain.BandHigh}
	for i, r := range got {
		if r.LedgerSeq != 900000000+uint32(i)*180 || !r.LedgerClosedAt.Equal(closes[i]) || r.Band != wantBands[i] {
			t.Errorf("reading %d = %d %v %s, want %d %v %s", i, r.LedgerSeq, r.LedgerClosedAt, r.Band,
				900000000+uint32(i)*180, closes[i], wantBands[i])
		}
	}
}
