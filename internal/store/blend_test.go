package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// dec and decp come from store_test.go.
func ptrInt(n int) *int    { return &n }
func ptrBool(b bool) *bool { return &b }

func samplePool(pool string, ledger int64) BlendPoolReading {
	return BlendPoolReading{
		FetchedAt: time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC), MethodologyVersion: "1.0.8-draft",
		Pool: pool, LedgerSeq: ledger, LedgerConsistent: true,
		Status: 3, StatusLabel: "on-ice", Oracle: "CORACLE",
		Reserves: []BlendReserve{
			{
				Asset: "CUSDC", Decimals: 7,
				Supplied: dec("5500000"), Borrowed: dec("2500000"),
				// A forty digit raw value: an i128 can hold 39 and NUMERIC must keep them all.
				BSupplyRaw: "170141183460469231731687303715884105727", BRateRaw: "1100000000000",
				DSupplyRaw: "20000000000000", DRateRaw: "1250000000000",
				ReserveIndex: ptrInt(0), CFactor: ptrInt(9500000), LFactor: ptrInt(9500000),
				Enabled: ptrBool(true), SupplyCap: decp("100000000"), LedgerSeq: ledger,
			},
			{
				// Every optional field absent: unknown, which is not zero.
				Asset: "CXLM", Decimals: 7,
				Supplied: dec("0.0000004"), Borrowed: dec("0.0000001"),
				BSupplyRaw: "3", BRateRaw: "1500000000000", DSupplyRaw: "1", DRateRaw: "1000000000000",
				LedgerSeq: ledger,
			},
		},
	}
}

func TestSaveAndReadBlendPoolReadingRoundTrips(t *testing.T) {
	s, ctx := testStore(t)

	id, inserted, err := s.SaveBlendPoolReading(ctx, samplePool("CPOOLA", 100))
	if err != nil || !inserted || id == 0 {
		t.Fatalf("save: id=%d inserted=%v err=%v", id, inserted, err)
	}
	got, err := s.LatestBlendPoolReading(ctx, "CPOOLA", "1.0.8-draft")
	if err != nil {
		t.Fatal(err)
	}
	if got.LedgerSeq != 100 || !got.LedgerConsistent || got.Status != 3 || got.StatusLabel != "on-ice" || got.Oracle != "CORACLE" {
		t.Errorf("pool fields: %+v", got)
	}
	if len(got.Reserves) != 2 || got.Reserves[0].Asset != "CUSDC" || got.Reserves[1].Asset != "CXLM" {
		t.Fatalf("reserves must come back in the contract's order: %+v", got.Reserves)
	}
	u, x := got.Reserves[0], got.Reserves[1]
	if !u.Supplied.Equal(dec("5500000")) || !x.Supplied.Equal(dec("0.0000004")) {
		t.Errorf("supplied: %s %s", u.Supplied, x.Supplied)
	}
	if u.BSupplyRaw != "170141183460469231731687303715884105727" {
		t.Errorf("a 39 digit raw value must survive intact, got %s", u.BSupplyRaw)
	}
	if u.Enabled == nil || !*u.Enabled || u.CFactor == nil || *u.CFactor != 9500000 || u.SupplyCap == nil || !u.SupplyCap.Equal(dec("100000000")) {
		t.Errorf("optional fields lost: %+v", u)
	}
	if x.Enabled != nil || x.CFactor != nil || x.LFactor != nil || x.SupplyCap != nil || x.ReserveIndex != nil {
		t.Errorf("an absent optional field must stay nil and not become zero: %+v", x)
	}
}

func TestBlendReadingIsNeverOverwritten(t *testing.T) {
	s, ctx := testStore(t)
	if _, inserted, err := s.SaveBlendPoolReading(ctx, samplePool("CPOOLA", 100)); err != nil || !inserted {
		t.Fatalf("first save: %v %v", inserted, err)
	}
	changed := samplePool("CPOOLA", 100)
	changed.Reserves[0].Supplied = dec("1")
	_, inserted, err := s.SaveBlendPoolReading(ctx, changed)
	if err != nil {
		t.Fatal(err)
	}
	if inserted {
		t.Fatal("a second reading of the same pool, ledger and version must be refused")
	}
	got, _ := s.LatestBlendPoolReading(ctx, "CPOOLA", "1.0.8-draft")
	if !got.Reserves[0].Supplied.Equal(dec("5500000")) {
		t.Errorf("the stored figure changed to %s", got.Reserves[0].Supplied)
	}
	var n int
	// Counted for THIS pool only: the database may already hold real readings.
	if err := s.db.QueryRowContext(ctx, `
		SELECT count(*) FROM blend_reserve_readings r
		  JOIN blend_pool_readings p ON p.id = r.pool_reading_id
		 WHERE p.pool = 'CPOOLA'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("a refused reading must add no reserve rows: count=%d err=%v", n, err)
	}
}

// A reserve the schema refuses fails the whole save and leaves nothing readable.
// A negative supply cap passes the Go validation and is stopped by the reserve
// table's CHECK.
//
// WHAT THIS DOES AND DOES NOT PROVE. It proves the CHECK violation reaches the
// caller and that no half reading can be read afterwards. It does NOT prove the
// statement is atomic: that is Postgres's rule for a single statement, which is why
// SaveBlendPoolReading is one, and this harness cannot tell one statement from two.
// testStore runs every test inside one transaction, a failed statement aborts the
// whole of it, and the savepoint below only lets the read after it run; it would
// undo a stray pool row from a two statement version just as readily.
func TestBlendReadingIsAtomic(t *testing.T) {
	s, ctx := testStore(t)
	if _, err := s.db.ExecContext(ctx, `SAVEPOINT before_bad_save`); err != nil {
		t.Fatal(err)
	}
	bad := samplePool("CPOOLA", 100)
	bad.Reserves[0].SupplyCap = decp("-1")
	if _, _, err := s.SaveBlendPoolReading(ctx, bad); err == nil {
		t.Fatal("want the CHECK violation surfaced")
	}
	if _, err := s.db.ExecContext(ctx, `ROLLBACK TO SAVEPOINT before_bad_save`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LatestBlendPoolReading(ctx, "CPOOLA", "1.0.8-draft"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a failed save must leave no pool row behind, got %v", err)
	}
}

func TestLatestBlendReadingsAreNewestPerPoolInPoolOrder(t *testing.T) {
	s, ctx := testStore(t)
	for _, r := range []BlendPoolReading{samplePool("CPOOLB", 50), samplePool("CPOOLA", 100), samplePool("CPOOLA", 200), samplePool("CPOOLB", 60)} {
		if _, _, err := s.SaveBlendPoolReading(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.LatestBlendPoolReadings(ctx, "1.0.8-draft")
	if err != nil {
		t.Fatal(err)
	}
	// Only the pools this test wrote: a database that has already run `keel blend`
	// holds real readings under the same methodology version.
	var got []BlendPoolReading
	for _, p := range all {
		if strings.HasPrefix(p.Pool, "CPOOL") {
			got = append(got, p)
		}
	}
	if len(got) != 2 || got[0].Pool != "CPOOLA" || got[0].LedgerSeq != 200 || got[1].Pool != "CPOOLB" || got[1].LedgerSeq != 60 {
		t.Fatalf("want [A@200 B@60], got %+v", got)
	}
	if len(got[0].Reserves) != 2 || len(got[1].Reserves) != 2 {
		t.Errorf("every pool must carry its own reserves: %d %d", len(got[0].Reserves), len(got[1].Reserves))
	}
}

func TestBlendReadingOfAnotherVersionIsAnotherRow(t *testing.T) {
	s, ctx := testStore(t)
	a := samplePool("CPOOLA", 100)
	b := samplePool("CPOOLA", 100)
	b.MethodologyVersion = "1.0.9"
	if _, ins, err := s.SaveBlendPoolReading(ctx, a); err != nil || !ins {
		t.Fatal(ins, err)
	}
	if _, ins, err := s.SaveBlendPoolReading(ctx, b); err != nil || !ins {
		t.Fatalf("a different methodology version is a different row: %v %v", ins, err)
	}
}

func TestLatestBlendPoolReadingNotFound(t *testing.T) {
	s, ctx := testStore(t)
	if _, err := s.LatestBlendPoolReading(ctx, "CNOPE", "1.0.8-draft"); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestBlendRunKindIsAccepted(t *testing.T) {
	s, ctx := testStore(t)
	if _, err := s.StartRun(ctx, RunBlend, time.Now().UTC()); err != nil {
		t.Fatalf("the runs table must accept the blend kind: %v", err)
	}
}

// No database needed: these are refused before one is reached.
func TestValidBlendPoolReadingRefusals(t *testing.T) {
	ok := samplePool("CPOOLA", 100)
	cases := map[string]func(*BlendPoolReading){
		"pool address":     func(r *BlendPoolReading) { r.Pool = "" },
		"ledger sequence":  func(r *BlendPoolReading) { r.LedgerSeq = 0 },
		"methodology":      func(r *BlendPoolReading) { r.MethodologyVersion = "" },
		"oracle":           func(r *BlendPoolReading) { r.Oracle = "" },
		"fetch time":       func(r *BlendPoolReading) { r.FetchedAt = time.Time{} },
		"twice":            func(r *BlendPoolReading) { r.Reserves[1].Asset = r.Reserves[0].Asset },
		"negative balance": func(r *BlendPoolReading) { r.Reserves[0].Borrowed = dec("-1") },
		"reserve ledger":   func(r *BlendPoolReading) { r.Reserves[0].LedgerSeq = 0 },
	}
	for name, mutate := range cases {
		r := ok
		r.Reserves = append([]BlendReserve(nil), ok.Reserves...)
		mutate(&r)
		if err := validBlendPoolReading(r); err == nil {
			t.Errorf("%s: want a refusal", name)
		} else if !strings.Contains(err.Error(), "store:") {
			t.Errorf("%s: error should be the store's: %v", name, err)
		}
	}
	if err := validBlendPoolReading(ok); err != nil {
		t.Errorf("a good reading was refused: %v", err)
	}
}
