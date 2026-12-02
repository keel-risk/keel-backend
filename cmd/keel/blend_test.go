package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/Keel-Official/keel-backend/internal/blend"
)

// The seed file is the committed census, and it is the real input of this command.
// Twelve pools were counted from the factory on 4 November 2026
// (docs/funding/sow-2-statement-01-blend-v2-pool-count.md), and the file's
// `reserves` entries also carry a `pool` key, which must NOT be read as pools.
func TestLoadSeedPoolsReadsTheCommittedCensus(t *testing.T) {
	path := filepath.Join("..", "..", defaultBlendSeed)
	pools, err := loadSeedPools(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pools) != 12 {
		t.Fatalf("the census counted 12 pools, got %d", len(pools))
	}
	seen := map[string]bool{}
	for _, p := range pools {
		if len(p) != 56 || p[0] != 'C' {
			t.Errorf("%q is not a contract address", p)
		}
		if seen[p] {
			t.Errorf("%s listed twice", p)
		}
		seen[p] = true
	}
}

func TestLoadSeedPoolsRefusesAMissingFile(t *testing.T) {
	if _, err := loadSeedPools(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("want an error for a missing seed file")
	}
}

// The mapping changes no number and keeps absent optionals absent.
func TestToStoreReadingCopiesWithoutChangingAFigure(t *testing.T) {
	idx, cf := uint32(2), uint32(9500000)
	enabled := true
	in := blend.PoolReading{
		Pool: "CPOOL", Status: 3, StatusLabel: "on-ice", Oracle: "CORACLE",
		LedgerSeq: 65617370, Consistent: true, MethodologyVersion: "1.0.8-draft",
		Reserves: []blend.ReserveReading{
			{Asset: "CA", Decimals: 7, Supplied: decimal.RequireFromString("5500000.1234567"), Borrowed: decimal.RequireFromString("0"),
				BSupply: "1", BRate: "2", DSupply: "3", DRate: "4", Index: &idx, CFactor: &cf, Enabled: &enabled, LedgerSeq: 65617370},
			{Asset: "CB", Decimals: 6, LedgerSeq: 65617371},
		},
	}
	runID := int64(9)
	at := time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)
	out := toStoreReading(in, at, &runID)

	if out.Pool != "CPOOL" || out.LedgerSeq != 65617370 || !out.LedgerConsistent || out.Status != 3 || out.Oracle != "CORACLE" || out.RunID == nil || *out.RunID != 9 {
		t.Errorf("pool fields: %+v", out)
	}
	a, b := out.Reserves[0], out.Reserves[1]
	if !a.Supplied.Equal(in.Reserves[0].Supplied) || a.BSupplyRaw != "1" || a.DRateRaw != "4" || a.ReserveIndex == nil || *a.ReserveIndex != 2 || a.CFactor == nil || *a.CFactor != 9500000 {
		t.Errorf("first reserve changed: %+v", a)
	}
	if b.CFactor != nil || b.LFactor != nil || b.ReserveIndex != nil || b.Enabled != nil || b.SupplyCap != nil || b.LedgerSeq != 65617371 {
		t.Errorf("an absent optional must stay nil, and a reserve keeps its own ledger: %+v", b)
	}
}

func TestFormatOracleResolution(t *testing.T) {
	idx, dev := uint32(1), uint32(10)
	resolved := blend.OracleResolution{
		Reserve: "CRES", Oracle: "CAGG", Status: blend.OracleResolved, Underlying: "CLEAF",
		OracleIndex: &idx, MaxDev: &dev, LeafAsset: "Other:XLM", LeafBase: "Other:USD", LedgerSeq: 65634640,
	}
	want := "resolve CRES resolved underlying=CLEAF asked_as=Other:XLM index=1 max_dev=10 leaf_base=Other:USD ledger=65634640"
	if got := formatOracleResolution(resolved); got != want {
		t.Errorf("resolved:\n got %q\nwant %q", got, want)
	}
	resolved.LeafBase = ""
	if got := formatOracleResolution(resolved); !strings.Contains(got, "leaf_base=unreadable") {
		t.Errorf("an unreadable base must be said, not left blank: %q", got)
	}
	not := blend.OracleResolution{Reserve: "CRES", Status: blend.OracleNotAggregator, Detail: "no oracles()"}
	if got := formatOracleResolution(not); got != "resolve CRES not-aggregator (no oracles())" {
		t.Errorf("not resolved: %q", got)
	}
	// Nothing in the report names a class: classification is a methodology decision.
	for _, word := range []string{"SDEX", "NAV", "external"} {
		if strings.Contains(formatOracleResolution(resolved), word) {
			t.Errorf("the report must not classify, but contains %q", word)
		}
	}
}

// An absent configuration field is printed as "absent", never as 0: the contract not
// returning a field is not the same as returning zero, and a report that blurred the two
// would show a missing collateral factor as a disabled one.
func TestFormatReserveConfigNeverShowsAnAbsentFieldAsZero(t *testing.T) {
	idx, cf, lf := uint32(0), uint32(7500000), uint32(7500000)
	enabled := true
	supplyCap := decimal.RequireFromString("10000000000")
	full := blend.ReserveReading{Index: &idx, CFactor: &cf, LFactor: &lf, Enabled: &enabled, SupplyCap: &supplyCap}
	if got, want := formatReserveConfig(full), "index=0 c_factor=7500000 l_factor=7500000 enabled=true supply_cap=10000000000"; got != want {
		t.Errorf("full:\n got %q\nwant %q", got, want)
	}
	if got, want := formatReserveConfig(blend.ReserveReading{}), "index=absent c_factor=absent l_factor=absent enabled=absent supply_cap=absent"; got != want {
		t.Errorf("empty:\n got %q\nwant %q", got, want)
	}
	zero := uint32(0)
	disabled := false
	if got := formatReserveConfig(blend.ReserveReading{CFactor: &zero, Enabled: &disabled}); !strings.Contains(got, "c_factor=0") || !strings.Contains(got, "enabled=false") {
		t.Errorf("a real zero and a real false must still be printed as such: %q", got)
	}
}

// A pool found by discovery is stored, and discovery only sees about seven days of
// events, so every later pass has to read it back from the store. The seed keeps
// its order and nothing is listed twice.
func TestMergePoolsAddsStoredPoolsOnce(t *testing.T) {
	seed := []string{"CA", "CB"}
	got := mergePools(seed, []string{"CB", "CC", "CC"})
	want := []string{"CA", "CB", "CC"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := mergePools(seed, nil); strings.Join(got, ",") != "CA,CB" {
		t.Fatalf("with nothing stored, got %v", got)
	}
}
