package blend

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// ---- ScVal builders. They are test scaffolding only.

func tSym(s string) xdr.ScVal {
	sym := xdr.ScSymbol(s)
	v, _ := xdr.NewScVal(xdr.ScValTypeScvSymbol, sym)
	return v
}

func tU32(n uint32) xdr.ScVal {
	u := xdr.Uint32(n)
	v, _ := xdr.NewScVal(xdr.ScValTypeScvU32, u)
	return v
}

func tBool(b bool) xdr.ScVal {
	v, _ := xdr.NewScVal(xdr.ScValTypeScvBool, b)
	return v
}

func tI128(n *big.Int) xdr.ScVal {
	// Split two's complement into a signed high half and an unsigned low half.
	mod := new(big.Int).Lsh(big.NewInt(1), 128)
	u := new(big.Int).Mod(n, mod)
	lo := new(big.Int).And(u, new(big.Int).SetUint64(^uint64(0)))
	hi := new(big.Int).Rsh(u, 64)
	if hi.Cmp(new(big.Int).Lsh(big.NewInt(1), 63)) >= 0 {
		hi.Sub(hi, new(big.Int).Lsh(big.NewInt(1), 64))
	}
	v, _ := xdr.NewScVal(xdr.ScValTypeScvI128, xdr.Int128Parts{Hi: xdr.Int64(hi.Int64()), Lo: xdr.Uint64(lo.Uint64())})
	return v
}

func tContractAddr(seed byte) (string, xdr.ScVal) {
	var id xdr.ContractId
	for i := range id {
		id[i] = seed
	}
	s := ContractString(id)
	v, _ := addressArg(s)
	return s, v
}

func tMap(entries ...[2]xdr.ScVal) xdr.ScVal {
	m := make(xdr.ScMap, 0, len(entries))
	for _, e := range entries {
		m = append(m, xdr.ScMapEntry{Key: e[0], Val: e[1]})
	}
	mp := &m
	v, _ := xdr.NewScVal(xdr.ScValTypeScvMap, mp)
	return v
}

func tVec(items ...xdr.ScVal) xdr.ScVal {
	vec := xdr.ScVec(items)
	vp := &vec
	v, _ := xdr.NewScVal(xdr.ScValTypeScvVec, vp)
	return v
}

func kv(name string, v xdr.ScVal) [2]xdr.ScVal { return [2]xdr.ScVal{tSym(name), v} }

func big10(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("bad integer " + s)
	}
	return n
}

// ---- a fake Soroban RPC that routes on the function inside the envelope it is
// sent. Decoding our own envelope here is what proves the envelope is well formed.

type fakeRPC struct {
	mu      sync.Mutex
	results map[string]xdr.ScVal // "<contract>.<fn>" or "<contract>.<fn>.<asset>"
	errs    map[string]string    // a simulation error to return for a key, checked before results
	ledgers []uint32             // ledger reported by successive simulate calls; the last repeats
	calls   int
	methods []string
	simErr  string
	events  []map[string]interface{}
}

func (f *fakeRPC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	f.mu.Lock()
	f.methods = append(f.methods, req.Method)
	f.mu.Unlock()

	reply := func(result interface{}) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc": "2.0", "id": 1, "result": result})
	}
	switch req.Method {
	case "simulateTransaction":
		var p struct {
			Transaction string `json:"transaction"`
		}
		_ = json.Unmarshal(req.Params, &p)
		var env xdr.TransactionEnvelope
		if err := xdr.SafeUnmarshalBase64(p.Transaction, &env); err != nil {
			http.Error(w, "bad envelope: "+err.Error(), 400)
			return
		}
		if len(env.V1.Signatures) != 0 {
			http.Error(w, "envelope must be unsigned", 400)
			return
		}
		inv := env.V1.Tx.Operations[0].Body.InvokeHostFunctionOp.HostFunction.InvokeContract
		key := ContractString(*inv.ContractAddress.ContractId) + "." + string(inv.FunctionName)
		if len(inv.Args) == 1 {
			a, _ := addressString(inv.Args[0])
			key += "." + a
		}
		f.mu.Lock()
		idx := f.calls
		f.calls++
		if idx >= len(f.ledgers) {
			idx = len(f.ledgers) - 1
		}
		ledger := f.ledgers[idx]
		simErr := f.simErr
		val, ok := f.results[key]
		keyErr, hasKeyErr := f.errs[key]
		f.mu.Unlock()
		if hasKeyErr {
			reply(map[string]interface{}{"latestLedger": ledger, "error": keyErr})
			return
		}
		if simErr != "" {
			reply(map[string]interface{}{"latestLedger": ledger, "error": simErr})
			return
		}
		if !ok {
			reply(map[string]interface{}{"latestLedger": ledger, "error": "no canned result for " + key})
			return
		}
		b64, _ := xdr.MarshalBase64(val)
		reply(map[string]interface{}{"latestLedger": ledger, "results": []map[string]string{{"xdr": b64}}})
	case "getHealth":
		reply(map[string]interface{}{"status": "healthy", "oldestLedger": 1000, "latestLedger": 130000})
	case "getEvents":
		reply(map[string]interface{}{"events": f.events, "cursor": "c"})
	default:
		http.Error(w, "unexpected method "+req.Method, 400)
	}
}

func newFake(t *testing.T, f *fakeRPC) *Client {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return NewClient(srv.URL)
}

// poolFixture builds a pool with two reserves. The expected figures are worked
// by hand in the assertions below, not read back from the code.
func poolFixture() (pool, usdc, xlm string, results map[string]xdr.ScVal) {
	pool, _ = tContractAddr(0x11)
	oracle, oracleV := tContractAddr(0x22)
	_ = oracle
	usdc, usdcV := tContractAddr(0x33)
	xlm, xlmV := tContractAddr(0x44)

	reserve := func(asset xdr.ScVal, decimals uint32, bSupply, bRate, dSupply, dRate string) xdr.ScVal {
		return tMap(
			kv("asset", asset),
			kv("config", tMap(
				kv("index", tU32(0)), kv("decimals", tU32(decimals)),
				kv("c_factor", tU32(9_500_000)), kv("l_factor", tU32(9_500_000)),
				kv("enabled", tBool(true)), kv("supply_cap", tI128(big10("1000000000000000"))),
			)),
			kv("data", tMap(
				kv("b_supply", tI128(big10(bSupply))), kv("b_rate", tI128(big10(bRate))),
				kv("d_supply", tI128(big10(dSupply))), kv("d_rate", tI128(big10(dRate))),
			)),
		)
	}
	results = map[string]xdr.ScVal{
		pool + ".get_config": tMap(
			kv("bstop_rate", tU32(100_000)), kv("max_positions", tU32(4)),
			kv("min_collateral", tI128(big.NewInt(0))), kv("oracle", oracleV), kv("status", tU32(3)),
		),
		pool + ".get_reserve_list": tVec(usdcV, xlmV),
		// 7 decimals. b_supply 5e13 base units at b_rate 1.1 = 5.5e13 = 5,500,000 tokens.
		// d_supply 2e13 at d_rate 1.25 = 2.5e13 = 2,500,000 tokens.
		pool + ".get_reserve." + usdc: reserve(usdcV, 7, "50000000000000", "1100000000000", "20000000000000", "1250000000000"),
		// 7 decimals, deliberately tiny, and chosen so the two sides round differently.
		// Supplied: 3 * 1.5 = 4.5 base units, rounded DOWN to 4 = 0.0000004 tokens.
		// Borrowed: 3 * 1.5 = 4.5 base units, rounded UP to 5 = 0.0000005 tokens. The pool
		// contract rounds what it owes the depositors down and what the borrowers owe up.
		pool + ".get_reserve." + xlm: reserve(xlmV, 7, "3", "1500000000000", "3", "1500000000000"),
	}
	return
}

func TestReadPoolValues(t *testing.T) {
	pool, usdc, xlm, results := poolFixture()
	client := newFake(t, &fakeRPC{results: results, ledgers: []uint32{65_000_000}})
	r := &Reader{RPC: client, MethodologyVersion: "1.0.8-draft"}

	got, err := r.ReadPool(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != 3 || got.StatusLabel != "on-ice" {
		t.Errorf("status = %d %q, want 3 on-ice", got.Status, got.StatusLabel)
	}
	if !got.Consistent || got.LedgerSeq != 65_000_000 {
		t.Errorf("ledger = %d consistent=%v, want 65000000 true", got.LedgerSeq, got.Consistent)
	}
	if got.MethodologyVersion != "1.0.8-draft" {
		t.Errorf("methodology = %q", got.MethodologyVersion)
	}
	if len(got.Reserves) != 2 || got.Reserves[0].Asset != usdc || got.Reserves[1].Asset != xlm {
		t.Fatalf("reserves not in list order: %+v", got.Reserves)
	}
	u, x := got.Reserves[0], got.Reserves[1]
	if u.Supplied.String() != "5500000" || u.Borrowed.String() != "2500000" {
		t.Errorf("usdc supplied/borrowed = %s/%s, want 5500000/2500000", u.Supplied, u.Borrowed)
	}
	if x.Supplied.String() != "0.0000004" || x.Borrowed.String() != "0.0000005" {
		t.Errorf("xlm supplied/borrowed = %s/%s, want 0.0000004/0.0000005 (supply rounds down, debt rounds up)", x.Supplied, x.Borrowed)
	}
	if u.BSupply != "50000000000000" || u.DRate != "1250000000000" {
		t.Errorf("raw fields not preserved: %+v", u)
	}
	if u.CFactor == nil || *u.CFactor != 9_500_000 || u.Enabled == nil || !*u.Enabled {
		t.Errorf("optional fields lost: %+v", u)
	}
	if u.SupplyCap == nil || u.SupplyCap.String() != "100000000" {
		t.Errorf("supply cap = %v, want 100000000", u.SupplyCap)
	}
	j, _ := json.Marshal(u)
	if !strings.Contains(string(j), `"supplied":"5500000"`) {
		t.Errorf("amounts must marshal as decimal strings, got %s", j)
	}
}

func TestReadPoolRetriesToOneLedger(t *testing.T) {
	pool, _, _, results := poolFixture()
	// First attempt: config on 100, then the list and both reserves drift to 101.
	// Second attempt: every call on 102.
	f := &fakeRPC{results: results, ledgers: []uint32{100, 101, 101, 101, 102}}
	r := &Reader{RPC: newFake(t, f), MethodologyVersion: "v"}
	got, err := r.ReadPool(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Consistent || got.LedgerSeq != 102 {
		t.Errorf("want a consistent reading at 102, got consistent=%v ledger=%d", got.Consistent, got.LedgerSeq)
	}
}

func TestReadPoolReturnsInconsistentReadingAfterAttempts(t *testing.T) {
	pool, _, _, results := poolFixture()
	seq := make([]uint32, 40)
	for i := range seq {
		seq[i] = uint32(200 + i) // every call lands on a new ledger
	}
	r := &Reader{RPC: newFake(t, &fakeRPC{results: results, ledgers: seq}), Attempts: 2}
	got, err := r.ReadPool(context.Background(), pool)
	if err != nil {
		t.Fatalf("an inconsistent reading is evidence, not an error: %v", err)
	}
	if got.Consistent {
		t.Error("Consistent must be false when the calls landed on different ledgers")
	}
}

func TestSimulationErrorIsAnError(t *testing.T) {
	pool, _, _, results := poolFixture()
	r := &Reader{RPC: newFake(t, &fakeRPC{results: results, ledgers: []uint32{1}, simErr: "HostError: Error(Contract, #50)"})}
	if _, err := r.ReadPool(context.Background(), pool); err == nil || !strings.Contains(err.Error(), "#50") {
		t.Fatalf("want the contract error surfaced, got %v", err)
	}
}

// Nothing in this package may ever send a transaction. The fake rejects any
// method it does not expect with HTTP 400, which the client surfaces as an error,
// so a regression that called sendTransaction would fail a read it should pass.
func TestOnlySimulatesAndNeverSends(t *testing.T) {
	pool, _, _, results := poolFixture()
	f := &fakeRPC{results: results, ledgers: []uint32{5}}
	r := &Reader{RPC: newFake(t, f)}
	if _, err := r.ReadPool(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	for _, m := range f.methods {
		if m != "simulateTransaction" {
			t.Errorf("unexpected RPC method %q", m)
		}
	}
}

func TestInt128Signed(t *testing.T) {
	cases := []string{"0", "1", "-1", "170141183460469231731687303715884105727", "-170141183460469231731687303715884105728", "18446744073709551616", "-18446744073709551617"}
	for _, c := range cases {
		want := big10(c)
		v := tI128(want)
		got := int128(*v.I128)
		if got.Cmp(want) != 0 {
			t.Errorf("round trip of %s gave %s", c, got)
		}
	}
}

func TestDeployTopicMatchesTheKnownEncoding(t *testing.T) {
	// The symbol "deploy" as ScVal XDR, worked out by hand: type SCV_SYMBOL is 15
	// (0000000f), length 6 (00000006), then "deploy" padded to eight bytes: 16 bytes
	// in all, which base64 writes as 24 characters ending in two padding signs.
	got, err := xdr.MarshalBase64(deploySymbol())
	if err != nil {
		t.Fatal(err)
	}
	if got != "AAAADwAAAAZkZXBsb3kAAA==" {
		t.Errorf("deploy topic = %s", got)
	}
}

func TestDeployedPoolsAndNewPools(t *testing.T) {
	a, aV := tContractAddr(0x51)
	b, bV := tContractAddr(0x52)
	enc := func(v xdr.ScVal) string { s, _ := xdr.MarshalBase64(v); return s }
	f := &fakeRPC{events: []map[string]interface{}{
		{"id": "0000000002-1", "ledger": 2000, "topic": []string{"x"}, "value": enc(bV)},
		{"id": "0000000001-1", "ledger": 1500, "topic": []string{"x"}, "value": enc(aV)},
	}}
	client := newFake(t, f)
	found, err := client.DeployedPools(context.Background(), BlendV2Factory)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 || found[0].Pool != a || found[1].Pool != b {
		t.Fatalf("want [a b] oldest first, got %+v", found)
	}
	fresh := NewPools(found, []string{a})
	if len(fresh) != 1 || fresh[0].Pool != b {
		t.Errorf("want only b as new, got %+v", fresh)
	}
}

func TestStatusLabelUnknown(t *testing.T) {
	if StatusLabel(1) != "active" || StatusLabel(99) != "unknown" {
		t.Error(fmt.Sprintf("labels: %q %q", StatusLabel(1), StatusLabel(99)))
	}
}

// The two conversions are the contract's: to_asset_from_b_token is fixed_mul_floor and
// to_asset_from_d_token is fixed_mul_ceil (blend-contracts-v2 v2.0.0,
// pool/src/pool/reserve.rs lines 174 to 184). Expected values worked by hand, in base units
// of a 7 decimal token written as whole tokens.
func TestSuppliedRoundsDownAndBorrowedRoundsUp(t *testing.T) {
	cases := []struct {
		name                       string
		amount, rate               string
		wantSupplied, wantBorrowed string
	}{
		{"exact, no rounding", "2000000", "1250000000000", "0.25", "0.25"},    // 2e6 * 1.25 = 2.5e6 = 0.25 tokens
		{"4.5 base units", "3", "1500000000000", "0.0000004", "0.0000005"},    // floor 4, ceil 5
		{"just above a unit", "1", "1000000000001", "0.0000001", "0.0000002"}, // 1.000000000001 -> floor 1, ceil 2
		{"zero", "0", "1000000000000", "0", "0"},
	}
	for _, c := range cases {
		got := suppliedTokens(big10(c.amount), big10(c.rate), 7)
		if got.String() != c.wantSupplied {
			t.Errorf("%s: supplied %s, want %s", c.name, got, c.wantSupplied)
		}
		got = borrowedTokens(big10(c.amount), big10(c.rate), 7)
		if got.String() != c.wantBorrowed {
			t.Errorf("%s: borrowed %s, want %s", c.name, got, c.wantBorrowed)
		}
	}
}
