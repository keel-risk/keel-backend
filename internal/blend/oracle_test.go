package blend

import (
	"context"
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"
)

const errMissingFunction = "HostError: Error(WasmVm, MissingValue)"

func tAssetStellar(addr xdr.ScVal) xdr.ScVal { return tVec(tSym("Stellar"), addr) }
func tAssetOther(sym string) xdr.ScVal       { return tVec(tSym("Other"), tSym(sym)) }

func tOracleCfg(addr xdr.ScVal, index uint32) xdr.ScVal {
	return tMap(kv("address", addr), kv("decimals", tU32(14)), kv("index", tU32(index)), kv("resolution", tU32(300)))
}

func tAssetCfg(asset xdr.ScVal, maxDev, index uint32) xdr.ScVal {
	return tMap(kv("asset", asset), kv("max_dev", tU32(maxDev)), kv("oracle_index", tU32(index)))
}

// oracleFixture builds one aggregator with two underlying oracles and four reserves
// whose fates are known by construction:
//
//	R1 -> configured, oracle index 1 (leafY), max_dev 10
//	R2 -> configured, oracle index 0 (leafX), max_dev 0
//	R3 -> configured, but at oracle index 7, which oracles() does not list
//	R4 -> not configured at all
//	usdc -> the aggregator's own base asset
//
// leafX quotes Other:USD and leafY quotes the asset contract usdc.
type oracleFx struct {
	agg, notAgg, noConfigs, leafX, leafY, usdc, r1, r2, r3, r4 string
	results                                                    map[string]xdr.ScVal
	errs                                                       map[string]string
}

func oracleFixture() oracleFx {
	agg, _ := tContractAddr(0x61)
	notAgg, _ := tContractAddr(0x62)
	noConfigs, _ := tContractAddr(0x63)
	leafX, leafXV := tContractAddr(0x71)
	leafY, leafYV := tContractAddr(0x72)
	usdc, usdcV := tContractAddr(0x91)
	r1, r1V := tContractAddr(0x81)
	r2, r2V := tContractAddr(0x82)
	r3, r3V := tContractAddr(0x83)
	r4, _ := tContractAddr(0x84)

	fx := oracleFx{agg: agg, notAgg: notAgg, noConfigs: noConfigs, leafX: leafX, leafY: leafY, usdc: usdc,
		r1: r1, r2: r2, r3: r3, r4: r4}
	fx.results = map[string]xdr.ScVal{
		agg + ".oracles": tVec(tOracleCfg(leafXV, 0), tOracleCfg(leafYV, 1)),
		agg + ".asset_configs": tMap(
			[2]xdr.ScVal{tAssetStellar(r1V), tAssetCfg(tAssetStellar(r1V), 10, 1)},
			// R2 is asked of its oracle under a symbol, not its contract address.
			[2]xdr.ScVal{tAssetStellar(r2V), tAssetCfg(tAssetOther("XLM"), 0, 0)},
			[2]xdr.ScVal{tAssetStellar(r3V), tAssetCfg(tAssetStellar(r3V), 5, 7)},
		),
		agg + ".base":   tAssetStellar(usdcV),
		leafX + ".base": tAssetOther("USD"),
		leafY + ".base": tAssetStellar(usdcV),

		noConfigs + ".oracles": tVec(tOracleCfg(leafXV, 0)),
	}
	fx.errs = map[string]string{
		notAgg + ".oracles":          errMissingFunction,
		noConfigs + ".asset_configs": errMissingFunction,
	}
	return fx
}

func (fx oracleFx) resolver(t *testing.T) (*OracleResolver, *fakeRPC) {
	f := &fakeRPC{results: fx.results, errs: fx.errs, ledgers: []uint32{100, 101, 102, 103, 104, 105, 106, 107}}
	return NewOracleResolver(newFake(t, f), "1.0.8-draft"), f
}

func TestResolveFollowsPoolToAggregatorToUnderlyingOracle(t *testing.T) {
	fx := oracleFixture()
	r, _ := fx.resolver(t)
	ctx := context.Background()

	got1, err := r.Resolve(ctx, fx.agg, fx.r1)
	if err != nil {
		t.Fatal(err)
	}
	if got1.Status != OracleResolved || got1.Underlying != fx.leafY || got1.OracleIndex == nil || *got1.OracleIndex != 1 ||
		got1.MaxDev == nil || *got1.MaxDev != 10 || got1.LeafBase != "Stellar:"+fx.usdc || got1.LeafAsset != "Stellar:"+fx.r1 {
		t.Errorf("R1: %+v", got1)
	}
	got2, _ := r.Resolve(ctx, fx.agg, fx.r2)
	if got2.Status != OracleResolved || got2.Underlying != fx.leafX || *got2.OracleIndex != 0 || *got2.MaxDev != 0 || got2.LeafBase != "Other:USD" || got2.LeafAsset != "Other:XLM" {
		t.Errorf("R2: %+v", got2)
	}
	if got1.MethodologyVersion != "1.0.8-draft" || got1.LedgerSeq != 101 {
		t.Errorf("provenance: ledger %d (the asset_configs read is the second call, 101), methodology %q", got1.LedgerSeq, got1.MethodologyVersion)
	}
}

func TestResolveReportsWhatTheChainDoesNotSay(t *testing.T) {
	fx := oracleFixture()
	r, _ := fx.resolver(t)
	ctx := context.Background()

	got3, err := r.Resolve(ctx, fx.agg, fx.r3)
	if err != nil {
		t.Fatal(err)
	}
	if got3.Status != OracleIndexUnknown || got3.Underlying != "" || !strings.Contains(got3.Detail, "index 7") {
		t.Errorf("R3: %+v", got3)
	}
	got4, _ := r.Resolve(ctx, fx.agg, fx.r4)
	if got4.Status != OracleAssetNotConfigured || got4.Underlying != "" || got4.OracleIndex != nil {
		t.Errorf("R4: %+v", got4)
	}
}

// The aggregator's base asset has no asset_configs() entry by construction, and it must
// not be reported as a gap: a report that calls USDC "not configured" says something false.
func TestResolveTheBaseAssetIsNotAGap(t *testing.T) {
	fx := oracleFixture()
	r, _ := fx.resolver(t)
	got, err := r.Resolve(context.Background(), fx.agg, fx.usdc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != OracleBaseAsset || got.Underlying != "" || !strings.Contains(got.Detail, "base asset") {
		t.Errorf("%+v", got)
	}
}

// An aggregator whose base() cannot be read still resolves what it configures.
func TestResolveWithoutAReadableBaseStillResolves(t *testing.T) {
	fx := oracleFixture()
	fx.errs[fx.agg+".base"] = errMissingFunction
	r, _ := fx.resolver(t)
	got, err := r.Resolve(context.Background(), fx.agg, fx.r1)
	if err != nil || got.Status != OracleResolved || got.Underlying != fx.leafY {
		t.Errorf("%+v %v", got, err)
	}
}

func TestResolveAnOracleWithNoGettersIsAResultNotAnError(t *testing.T) {
	fx := oracleFixture()
	r, _ := fx.resolver(t)
	ctx := context.Background()

	got, err := r.Resolve(ctx, fx.notAgg, fx.r1)
	if err != nil {
		t.Fatalf("a setter only oracle is a result: %v", err)
	}
	if got.Status != OracleNotAggregator || got.Underlying != "" || !strings.Contains(got.Detail, "oracles()") {
		t.Errorf("%+v", got)
	}
	// oracles() present, asset_configs() absent: still not readable, and says which.
	got, err = r.Resolve(ctx, fx.noConfigs, fx.r1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != OracleNotAggregator || !strings.Contains(got.Detail, "asset_configs()") {
		t.Errorf("%+v", got)
	}
}

// Six lookups against one aggregator cost five reads, not eighteen: oracles(),
// asset_configs(), the aggregator's own base(), and one base() for each of the two
// leaves the reserves reach.
func TestResolveReadsEachOracleOnce(t *testing.T) {
	fx := oracleFixture()
	r, f := fx.resolver(t)
	for _, reserve := range []string{fx.r1, fx.r2, fx.r3, fx.r4, fx.r1, fx.r2} {
		if _, err := r.Resolve(context.Background(), fx.agg, reserve); err != nil {
			t.Fatal(err)
		}
	}
	if f.calls != 5 {
		t.Errorf("simulate calls = %d, want 5 (oracles, asset_configs, base of the aggregator, base of leafY, base of leafX)", f.calls)
	}
	for _, m := range f.methods {
		if m != "simulateTransaction" {
			t.Errorf("unexpected RPC method %q", m)
		}
	}
}

func TestResolveFailureToReadIsAnError(t *testing.T) {
	fx := oracleFixture()
	fx.errs[fx.agg+".oracles"] = "HostError: Error(Contract, #3)"
	r, _ := fx.resolver(t)
	if _, err := r.Resolve(context.Background(), fx.agg, fx.r1); err == nil {
		t.Fatal("a contract failure that is not a missing function must be an error, not a status")
	}
}

func TestResolvePoolKeepsTheReserveOrder(t *testing.T) {
	fx := oracleFixture()
	r, _ := fx.resolver(t)
	reading := PoolReading{Oracle: fx.agg, Reserves: []ReserveReading{{Asset: fx.r2}, {Asset: fx.r4}, {Asset: fx.r1}}}
	got, err := r.ResolvePool(context.Background(), reading)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Reserve != fx.r2 || got[1].Reserve != fx.r4 || got[2].Reserve != fx.r1 {
		t.Fatalf("order not kept: %+v", got)
	}
	if got[0].Status != OracleResolved || got[1].Status != OracleAssetNotConfigured || got[2].Status != OracleResolved {
		t.Errorf("statuses: %s %s %s", got[0].Status, got[1].Status, got[2].Status)
	}
}

func TestOracleAssetKey(t *testing.T) {
	addr, v := tContractAddr(0x55)
	if got, err := oracleAssetKey(tAssetStellar(v)); err != nil || got != "Stellar:"+addr {
		t.Errorf("Stellar: %q %v", got, err)
	}
	if got, err := oracleAssetKey(tAssetOther("USD")); err != nil || got != "Other:USD" {
		t.Errorf("Other: %q %v", got, err)
	}
	for name, bad := range map[string]xdr.ScVal{
		"unknown tag":    tVec(tSym("Fiat"), tSym("USD")),
		"one element":    tVec(tSym("Stellar")),
		"not a vector":   tU32(1),
		"Other not sym":  tVec(tSym("Other"), tU32(1)),
		"tag not symbol": tVec(tU32(1), tSym("USD")),
	} {
		if _, err := oracleAssetKey(bad); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestDecodeOracleListRefusesADuplicateIndex(t *testing.T) {
	_, a := tContractAddr(0x71)
	_, b := tContractAddr(0x72)
	if _, err := decodeOracleList(tVec(tOracleCfg(a, 0), tOracleCfg(b, 0))); err == nil {
		t.Fatal("two oracles claiming index 0 is ambiguous and must be refused, not resolved by position")
	}
}

func TestOracleIndexIsTheFieldAndNotThePosition(t *testing.T) {
	a, av := tContractAddr(0x71)
	b, bv := tContractAddr(0x72)
	// Listed in the opposite order to their indices: index 1 first.
	got, err := decodeOracleList(tVec(tOracleCfg(bv, 1), tOracleCfg(av, 0)))
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != a || got[1] != b {
		t.Errorf("index must come from the index field: %v", got)
	}
}
