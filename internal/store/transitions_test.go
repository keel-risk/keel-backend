package store

import (
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// transitionAsset is an identity no real reading carries, and the series below are
// dated in 2030, after every reading a developer's store can hold. The store tests
// run inside a rolled back transaction on whatever database KEEL_TEST_DSN names,
// often one with live readings in it, and a transition query reads every series:
// without both, real transitions of EURC and USTRY land in the result.
var transitionAsset = domain.Asset{
	Code:   "TSTT",
	Issuer: "GSYNTHTRANSITIONSABCDEFGHIJKLMNOPQRSTUVWXYZ234567ABCDEFG",
	Type:   domain.AssetTypeAlphanum4,
}

func seedTransitionAsset(t *testing.T, s *Store) int {
	t.Helper()
	id, err := s.UpsertAsset(t.Context(), transitionAsset, testUSDC, "synthetic, transitions test")
	if err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	return id
}

// seedSeries stores one reading per band, 15 minutes and 180 ledgers apart, under
// the given source and version, and returns the close time of each.
func seedSeries(t *testing.T, s *Store, assetID int, start time.Time, firstLedger uint32,
	source domain.DataSource, version string, bands ...domain.Band) []time.Time {
	t.Helper()
	ctx := t.Context()
	closes := make([]time.Time, 0, len(bands))
	for i, b := range bands {
		risk := fullRisk()
		risk.Base = transitionAsset
		risk.DataSource = source
		risk.MethodologyVersion = version
		risk.LedgerSeq = firstLedger + uint32(i)*180
		risk.LedgerClosedAt = start.Add(time.Duration(i) * 15 * time.Minute)
		risk.Band = b
		if b != domain.BandCritical {
			risk.Flags = nil
		}
		if _, inserted, err := s.SaveMetrics(ctx, assetID, risk.LedgerClosedAt.Add(5*time.Second), risk); err != nil || !inserted {
			t.Fatalf("save %s %d: inserted = %t, err = %v", source, risk.LedgerSeq, inserted, err)
		}
		closes = append(closes, risk.LedgerClosedAt)
	}
	return closes
}

// A transition is a change between CONSECUTIVE readings of ONE series (DEC-031
// point 1). The window starts inside the series, so the first transition in it
// has its earlier reading before the window: it must still be found.
func TestTransitionsPairsConsecutiveReadingsOfOneSeries(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	closes := seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandLow, domain.BandCritical, domain.BandHigh, domain.BandHigh)

	got, err := s.Transitions(ctx, closes[2], domain.MethodologyVersion)
	if err != nil {
		t.Fatalf("Transitions: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d transitions, want 2 (LOW to CRITICAL, CRITICAL to HIGH): %+v", len(got), got)
	}
	first := got[0]
	if first.Earlier.Band != domain.BandLow || first.Later.Band != domain.BandCritical {
		t.Errorf("first = %s to %s, want LOW to CRITICAL", first.Earlier.Band, first.Later.Band)
	}
	if first.Earlier.LedgerSeq != 900000180 || first.Later.LedgerSeq != 900000360 {
		t.Errorf("first bracket = %d to %d, want 900000180 to 900000360", first.Earlier.LedgerSeq, first.Later.LedgerSeq)
	}
	if !first.Earlier.LedgerClosedAt.Equal(closes[1]) || !first.Later.ComputedAt.Equal(closes[2].Add(5*time.Second)) {
		t.Errorf("first times = %v / %v", first.Earlier.LedgerClosedAt, first.Later.ComputedAt)
	}
	if len(first.Flags) == 0 {
		t.Error("the CRITICAL reading's flags are missing")
	}
	if first.DataSource != domain.DataSourceHorizon || !first.Asset.Base.Equal(transitionAsset) {
		t.Errorf("identity = %s %s", first.DataSource, first.Asset.Base)
	}
	if got[1].Earlier.Band != domain.BandCritical || got[1].Later.Band != domain.BandHigh {
		t.Errorf("second = %s to %s, want CRITICAL to HIGH", got[1].Earlier.Band, got[1].Later.Band)
	}

	// A window that starts after the last change holds none.
	later, err := s.Transitions(ctx, closes[4], domain.MethodologyVersion)
	if err != nil {
		t.Fatalf("Transitions: %v", err)
	}
	if len(later) != 0 {
		t.Errorf("got %d transitions after the last change, want 0", len(later))
	}
}

// Reconstructions are not news (DEC-031 point 2), and a methodology version
// boundary is not a market event (DEC-030 point 1). Neither may produce a
// transition, and neither may pair with a live reading.
func TestTransitionsReadOnlyLiveReadingsOfOneVersion(t *testing.T) {
	s, ctx := testStore(t)
	assetID := seedTransitionAsset(t, s)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	seedSeries(t, s, assetID, start, 900000000, domain.DataSourceHorizon, domain.MethodologyVersion,
		domain.BandLow, domain.BandLow)
	seedSeries(t, s, assetID, start.Add(time.Minute), 900000001, domain.DataSourceOffersImplied, domain.MethodologyVersion,
		domain.BandCritical, domain.BandLow)
	seedSeries(t, s, assetID, start.Add(2*time.Minute), 900000002, domain.DataSourceHorizon, "0.0.0-other",
		domain.BandCritical, domain.BandLow)

	got, err := s.Transitions(ctx, start.Add(-time.Hour), domain.MethodologyVersion)
	if err != nil {
		t.Fatalf("Transitions: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d transitions, want 0: another source or version was paired in: %+v", len(got), got)
	}
}
