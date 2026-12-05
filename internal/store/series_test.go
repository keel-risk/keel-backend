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

// HorizonSeriesAfter reads each asset's horizon series under one version past its
// mark, and nothing of another source or version; an asset with no mark is read
// whole, and one whose mark is its last reading is left out.
func TestHorizonSeriesAfterReadsOnlyTheTail(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	closes := seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandCritical, domain.BandHigh)
	seedSeries(t, s, assetID, start.Add(time.Minute), 900000001, domain.DataSourceOffersImplied, domain.MethodologyVersion,
		domain.BandCritical)
	seedSeries(t, s, assetID, start.Add(2*time.Minute), 900000002, domain.DataSourceHorizon, "0.0.0-other",
		domain.BandLow)

	find := func(after map[int]uint32) *SeriesTail {
		t.Helper()
		all, err := s.HorizonSeriesAfter(ctx, domain.MethodologyVersion, after)
		if err != nil {
			t.Fatalf("HorizonSeriesAfter(%v): %v", after, err)
		}
		for i := range all {
			if all[i].Asset.ID == assetID {
				return &all[i]
			}
		}
		return nil
	}

	whole := find(nil)
	if whole == nil || len(whole.Readings) != 3 {
		t.Fatalf("whole = %+v, want the 3 horizon readings of this version", whole)
	}
	if !whole.Asset.Base.Equal(transitionAsset) || !whole.Asset.Quote.Equal(testUSDC) {
		t.Errorf("asset = %+v", whole.Asset)
	}
	for i, r := range whole.Readings {
		if r.LedgerSeq != 900000000+uint32(i)*180 || !r.LedgerClosedAt.Equal(closes[i]) {
			t.Errorf("reading %d = %d at %v, want %d at %v", i, r.LedgerSeq, r.LedgerClosedAt, 900000000+uint32(i)*180, closes[i])
		}
	}
	if whole.Readings[1].Band != domain.BandCritical {
		t.Errorf("band = %s, want CRITICAL", whole.Readings[1].Band)
	}

	tail := find(map[int]uint32{assetID: 900000180})
	if tail == nil || len(tail.Readings) != 1 || tail.Readings[0].LedgerSeq != 900000360 {
		t.Errorf("tail = %+v, want the one reading after ledger 900000180", tail)
	}
	if got := find(map[int]uint32{assetID: 900000360}); got != nil {
		t.Errorf("an asset with nothing past its mark was returned: %+v", got)
	}
}

// SignalReadings returns the named readings with the computedAt and flags a
// published event carries, and nothing for a key with no reading.
func TestSignalReadingsReturnsTheNamedReadings(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	closes := seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandCritical)
	seedSeries(t, s, assetID, start, 900000180, domain.DataSourceOffersImplied, domain.MethodologyVersion,
		domain.BandLow)

	critical := SeriesKey{AssetID: assetID, LedgerSeq: 900000180}
	low := SeriesKey{AssetID: assetID, LedgerSeq: 900000000}
	absent := SeriesKey{AssetID: assetID, LedgerSeq: 900000001}
	got, err := s.SignalReadings(ctx, domain.MethodologyVersion, []SeriesKey{critical, low, absent})
	if err != nil {
		t.Fatalf("SignalReadings: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d readings, want 2: %+v", len(got), got)
	}
	c := got[critical]
	if c.Band != domain.BandCritical || !c.LedgerClosedAt.Equal(closes[1]) || !c.ComputedAt.Equal(closes[1].Add(5*time.Second)) {
		t.Errorf("critical = %+v", c)
	}
	if len(c.Flags) == 0 || len(got[low].Flags) != 0 {
		t.Errorf("flags = %v and %v, want the CRITICAL reading's only", c.Flags, got[low].Flags)
	}
	if empty, err := s.SignalReadings(ctx, domain.MethodologyVersion, nil); err != nil || len(empty) != 0 {
		t.Errorf("no keys = %v, %v", empty, err)
	}
}
