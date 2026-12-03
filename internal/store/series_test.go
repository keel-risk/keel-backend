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

// CollapseSeries reads the whole horizon series of an asset that was ever CRITICAL,
// with the computedAt and flags a published collapse event carries, and leaves out
// a series that never was.
func TestCollapseSeriesReadsSeriesThatWereEverCritical(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	closes := seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandCritical, domain.BandHigh)
	seedSeries(t, s, assetID, start.Add(time.Minute), 900000001, domain.DataSourceOffersImplied, domain.MethodologyVersion,
		domain.BandCritical)
	seedSeries(t, s, assetID, start.Add(2*time.Minute), 900000002, domain.DataSourceHorizon, "0.0.0-never-critical",
		domain.BandLow, domain.BandHigh)

	find := func(version string) *SignalSeries {
		t.Helper()
		all, err := s.CollapseSeries(ctx, version)
		if err != nil {
			t.Fatalf("CollapseSeries(%s): %v", version, err)
		}
		for i := range all {
			if all[i].Asset.ID == assetID {
				return &all[i]
			}
		}
		return nil
	}

	got := find(domain.MethodologyVersion)
	if got == nil {
		t.Fatal("the series holds a CRITICAL reading and was not read")
	}
	if got.DataSource != domain.DataSourceHorizon || !got.Asset.Base.Equal(transitionAsset) {
		t.Errorf("series = %s %+v, want horizon %+v", got.DataSource, got.Asset.Base, transitionAsset)
	}
	if len(got.Readings) != 3 {
		t.Fatalf("got %d readings, want 3: another source was read: %+v", len(got.Readings), got.Readings)
	}
	for i, r := range got.Readings {
		if !r.LedgerClosedAt.Equal(closes[i]) || !r.ComputedAt.Equal(closes[i].Add(5*time.Second)) {
			t.Errorf("reading %d closed %v computed %v, want %v and 5 s later", i, r.LedgerClosedAt, r.ComputedAt, closes[i])
		}
	}
	if len(got.Readings[1].Flags) == 0 || len(got.Readings[0].Flags) != 0 {
		t.Errorf("flags = %v and %v, want the CRITICAL reading's only", got.Readings[0].Flags, got.Readings[1].Flags)
	}

	if find("0.0.0-never-critical") != nil {
		t.Error("a series with no CRITICAL reading was read")
	}
}
