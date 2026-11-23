package blend

import (
	"context"
	"os"
	"testing"
	"time"
)

// A LIVE probe against public Soroban RPC, skipped unless KEEL_BLEND_LIVE is set.
//
//	KEEL_BLEND_LIVE=1 go test ./internal/blend -run Live -v
//
// WHY IT IS NOT IN THE ORDINARY SUITE. The fake in reader_test.go answers with
// ScVals this repository built, so it would keep passing if Blend renamed a
// struct field or Soroban RPC changed the shape of a simulate response. Only a
// real read can falsify those.
//
// It asserts SHAPE and never a figure, because a pool's balances move between two
// runs. What is checked: the pool is read, its reserves have non empty raw
// fields, the reading says which ledger it is from, and no reserve reports more
// borrowed than supplied (which the pool contract itself forbids).
//
// The pool is the Fixed pool from the 4 November 2026 census, which holds the
// largest balances of the twelve. Set KEEL_BLEND_POOL to read another.
func TestLiveReadPoolAgainstPublicRPC(t *testing.T) {
	if os.Getenv("KEEL_BLEND_LIVE") == "" {
		t.Skip("set KEEL_BLEND_LIVE=1 to read a real pool from public Soroban RPC")
	}
	pool := os.Getenv("KEEL_BLEND_POOL")
	if pool == "" {
		pool = "CAJJZSGMMM3PD7N33TAPHGBUGTB43OC73HVIK2L2G6BNGGGYOSSYBXBD"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client := NewClient(os.Getenv("KEEL_SOROBAN_RPC"))
	got, err := (&Reader{RPC: client, MethodologyVersion: "live-test"}).ReadPool(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if got.LedgerSeq == 0 || got.Oracle == "" || len(got.Reserves) == 0 {
		t.Fatalf("incomplete reading: %+v", got)
	}
	t.Logf("pool %s status=%s ledger=%d consistent=%v reserves=%d", got.Pool, got.StatusLabel, got.LedgerSeq, got.Consistent, len(got.Reserves))
	for _, r := range got.Reserves {
		if r.BSupply == "" || r.BRate == "" || r.DSupply == "" || r.DRate == "" {
			t.Errorf("reserve %s has an empty raw field", r.Asset)
		}
		if r.Borrowed.GreaterThan(r.Supplied) {
			t.Errorf("reserve %s borrowed %s exceeds supplied %s", r.Asset, r.Borrowed, r.Supplied)
		}
	}
}

// A live probe of the oracle resolver, under the same KEEL_BLEND_LIVE gate.
//
// WHY THESE TWO CASES. The fake answers with the error text the resolver was written to
// expect, so it could pass for ever while the real RPC said something else. The first
// case reads an oracle whose interface has no `oracles()` and requires a RESULT, which
// is what pins the real message (`HostError: Error(WasmVm, MissingValue)`, seen on
// 24 November 2026). The second follows the YieldBlox pool's oracle to the oracle that
// prices USTRY.
//
// BOTH ARE FACTS ABOUT ADMIN CONFIGURED CONTRACTS and hold until an admin changes them.
// A failure here means the chain changed or the RPC's wording did; it is not
// necessarily a defect, and the two addresses are in
// docs/evidences/2026-11-24-blend-oracle-landscape/README.md.
func TestLiveResolveOraclesAgainstPublicRPC(t *testing.T) {
	if os.Getenv("KEEL_BLEND_LIVE") == "" {
		t.Skip("set KEEL_BLEND_LIVE=1 to read oracles from public Soroban RPC")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	r := NewOracleResolver(NewClient(os.Getenv("KEEL_SOROBAN_RPC")), "live-test")

	const (
		setterOnlyOracle = "CAD2MCFUXSNE4NU3G3YQUIWRZYPAUIPN45NHQCEBGJXRGFXU62JQOTUU"
		yieldBloxOracle  = "CD74A3C54EKUVEGUC6WNTUPOTHB624WFKXN3IYTFJGX3EHXDXHCYMXXR"
		ustry            = "CBLV4ATSIWU67CFSQU2NVRKINQIKUZ2ODSZBUJTJ43VJVRSBTZYOPNUR"
	)
	got, err := r.Resolve(ctx, setterOnlyOracle, ustry)
	if err != nil {
		t.Fatalf("an oracle with no oracles() must be a result, not an error: %v", err)
	}
	if got.Status != OracleNotAggregator {
		t.Errorf("setter only oracle: status %q, want %q", got.Status, OracleNotAggregator)
	}

	got, err = r.Resolve(ctx, yieldBloxOracle, ustry)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("YieldBlox oracle, USTRY: status=%s underlying=%s base=%s ledger=%d", got.Status, got.Underlying, got.LeafBase, got.LedgerSeq)
	if got.Status != OracleResolved || got.Underlying == "" || got.LeafBase == "" || got.LedgerSeq == 0 {
		t.Errorf("incomplete resolution: %+v", got)
	}
}
