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
