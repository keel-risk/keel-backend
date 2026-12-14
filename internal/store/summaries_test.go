package store

import (
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// LatestSummaries backs GET /assets and GET /exposures. These tests pin what it
// returns, independent of how the query finds the newest row, so a rewrite for
// speed cannot change the answer.

// saveAt stores fullRisk at one ledger with the given band, flags and version.
func saveAt(t *testing.T, s *Store, assetID int, ledger uint32, band domain.Band, flags []domain.Flag, version string) {
	t.Helper()
	r := fullRisk()
	r.LedgerSeq = ledger
	r.Band = band
	r.Flags = flags
	if version != "" {
		r.MethodologyVersion = version
	}
	if _, inserted, err := s.SaveMetrics(t.Context(), assetID, time.Now().UTC(), r); err != nil || !inserted {
		t.Fatalf("save ledger %d: inserted = %t, err = %v", ledger, inserted, err)
	}
}

func summaryLedgers(rows []Metric) map[int]uint32 {
	out := map[int]uint32{}
	for _, m := range rows {
		out[m.AssetID] = m.Risk.LedgerSeq
	}
	return out
}

func TestLatestSummariesIsTheNewestRowOfEachActiveAsset(t *testing.T) {
	s, ctx := testStore(t)
	recovered := seedAsset(ctx, t, s)
	critical, err := s.UpsertAsset(ctx, testUSDC, testXLM, "")
	if err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	inactive, err := s.UpsertAsset(ctx, testXLM, testUSDC, "")
	if err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	unmeasured, err := s.UpsertAsset(ctx, testUSTRY, testXLM, "")
	if err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	_ = unmeasured

	cheap := []domain.Flag{domain.FlagManipulationCheap}
	// CRITICAL with a flag at 100, recovered to LOW at 200. A newer row under another
	// methodology version must not count as the latest.
	saveAt(t, s, recovered, 100, domain.BandCritical, cheap, "")
	saveAt(t, s, recovered, 200, domain.BandLow, nil, "")
	saveAt(t, s, recovered, 300, domain.BandCritical, cheap, "1.0.4-draft")
	saveAt(t, s, critical, 150, domain.BandCritical, cheap, "")
	saveAt(t, s, inactive, 250, domain.BandCritical, cheap, "")
	if err := s.SetAssetActive(ctx, inactive, false); err != nil {
		t.Fatalf("SetAssetActive: %v", err)
	}

	for _, tc := range []struct {
		name   string
		filter SummaryFilter
		want   map[int]uint32
	}{
		// No row for unmeasured, and the inactive asset is left out.
		{"no filter", SummaryFilter{}, map[int]uint32{recovered: 200, critical: 150}},
		// The band is tested on the newest row, so the recovered asset's old
		// CRITICAL is not reported as current.
		{"band", SummaryFilter{Band: domain.BandCritical}, map[int]uint32{critical: 150}},
		{"flag", SummaryFilter{Flag: domain.FlagManipulationCheap}, map[int]uint32{critical: 150}},
		{"other version", SummaryFilter{MethodologyVersion: "1.0.4-draft"}, map[int]uint32{recovered: 300}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, total, err := s.LatestSummaries(ctx, tc.filter)
			if err != nil {
				t.Fatalf("LatestSummaries: %v", err)
			}
			got := summaryLedgers(rows)
			if total != len(tc.want) || len(got) != len(tc.want) {
				t.Fatalf("total = %d, rows = %v; want %v", total, got, tc.want)
			}
			for id, ledger := range tc.want {
				if got[id] != ledger {
					t.Errorf("asset %d at ledger %d, want %d", id, got[id], ledger)
				}
			}
		})
	}
}

// The total is counted before the page is cut, which is what lets
// monitoredByContract know when it has every asset.
func TestLatestSummariesTotalIsBeforePagination(t *testing.T) {
	s, ctx := testStore(t)
	a := seedAsset(ctx, t, s)
	b, err := s.UpsertAsset(ctx, testUSDC, testXLM, "")
	if err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	saveAt(t, s, a, 100, domain.BandLow, nil, "")
	saveAt(t, s, b, 100, domain.BandLow, nil, "")

	first, total, err := s.LatestSummaries(ctx, SummaryFilter{Limit: 1})
	if err != nil {
		t.Fatalf("LatestSummaries: %v", err)
	}
	if len(first) != 1 || total != 2 {
		t.Fatalf("page 1: %d rows, total %d; want 1 and 2", len(first), total)
	}
	second, total, err := s.LatestSummaries(ctx, SummaryFilter{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("LatestSummaries: %v", err)
	}
	if len(second) != 1 || total != 2 || second[0].AssetID == first[0].AssetID {
		t.Fatalf("page 2: %v, total %d; want the other asset and 2", summaryLedgers(second), total)
	}
}
