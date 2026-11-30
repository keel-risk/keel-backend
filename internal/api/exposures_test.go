package api

// Tests for GET /exposures. These prove the HTTP and the assembly: that every
// reserve appears, that a row is classified by contract address and not by ticker,
// that an absent figure is null and never 0, and that the order is fixed. The
// verdicts and ratios themselves are proven against the fixture in
// internal/domain/exposure_test.go, so the monitored row here borrows the inputs of
// fixture case 1 (testdata/fixtures/exposure-comparison.md) only to show that the
// domain's answer reaches the wire unchanged.

import (
	"encoding/json"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

const (
	contractTSTA  = "CTSTAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	contractUSDC  = "CUSDCAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	contractOther = "COTHERAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	poolOne       = "CPOOLONEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	poolTwo       = "CPOOLTWOAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

var tstA = domain.Asset{
	Code: "TSTA", Type: domain.AssetTypeAlphanum4,
	Issuer: "GSYNTHAABCDEFGHIJKLMNOPQRSTUVWXYZ234567ABCDEFGHIJKLMNOPQ",
}

// contractOfFake maps the two assets the test knows to their contracts. Anything
// else is an error, so a handler that asked about an unexpected asset fails loudly.
func contractOfFake(a domain.Asset) (string, error) {
	switch {
	case a.Equal(tstA):
		return contractTSTA, nil
	case a.Equal(domain.GlobalQuote()):
		return contractUSDC, nil
	}
	return "", http.ErrNotSupported
}

// monitoredTSTA is a stored result whose capacity is that of fixture case 1:
// D_sell 5000, MC_ob 16000 reachable, price 2.5, so C_max is 2500 (liquidation).
func monitoredTSTA() store.Metric {
	return store.Metric{Risk: domain.AssetRisk{
		Base: tstA, Quote: domain.GlobalQuote(),
		LedgerSeq: 1000, MethodologyVersion: domain.MethodologyVersion,
		DataSource: domain.DataSourceHorizon,
		MidPrice:   dp("2.5"), PriceSource: domain.PriceSourceBook,
		Depth: []domain.DepthPoint{{Delta: d("0.10"), SellSide: d("5000")}},
		ManipulationCostOrderbookOnly: []domain.ManipulationPoint{
			{Delta: d("0.5"), Cost: d("16000"), Reachable: true}},
		MaxSafeCollateral:             dp("2500"),
		MaxSafeCollateralLiquidation:  dp("2500"),
		MaxSafeCollateralManipulation: dp("4000"),
	}}
}

func twoPools() []store.BlendPoolReading {
	reserve := func(asset, supplied string) store.BlendReserve {
		return store.BlendReserve{Asset: asset, Supplied: d(supplied)}
	}
	return []store.BlendPoolReading{
		// poolTwo is listed first on purpose: the response must sort, not echo.
		{Pool: poolTwo, LedgerSeq: 1003, Reserves: []store.BlendReserve{
			reserve(contractTSTA, "400"), reserve(contractOther, "60")}},
		{Pool: poolOne, LedgerSeq: 1003, Reserves: []store.BlendReserve{
			reserve(contractTSTA, "600"), reserve(contractUSDC, "5000000"), reserve(contractOther, "40")}},
	}
}

func exposureServer(t *testing.T, f *fakeReader) http.Handler {
	t.Helper()
	s, err := New(Config{
		Reader: f, Params: domain.DefaultParams(), AllowedOrigins: []string{testOrigin},
		ContractOf: contractOfFake, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s.Handler()
}

func TestExposuresReturnsEveryReserveAndClassifiesByContract(t *testing.T) {
	f := &fakeReader{
		summaries: []store.Metric{monitoredTSTA()}, total: 1,
		blendReadings: twoPools(),
	}
	rec := get(t, exposureServer(t, f), BasePath+"/exposures")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items  []map[string]any `json:"items"`
		Counts map[string]any   `json:"coverageCounts"`
		Basis  string           `json:"suppliedBasis"`
		Method string           `json:"methodologyVersion"`
	}
	decodeBody(t, rec, &body)

	if body.Basis != "UPPER_BOUND" || body.Method != domain.MethodologyVersion {
		t.Errorf("basis %q, methodology %q", body.Basis, body.Method)
	}
	if len(body.Items) != 3 {
		t.Fatalf("items = %d, want 3: one monitored, the quote asset, one unmonitored", len(body.Items))
	}
	// Order: rows with an asset by code (TSTA, then USDC), then the row without one.
	order := []string{"MONITORED", "QUOTE_ASSET", "NOT_MONITORED"}
	for i, want := range order {
		if got := body.Items[i]["coverage"]; got != want {
			t.Errorf("row %d coverage = %v, want %s", i, got, want)
		}
	}
	for k, want := range map[string]string{"monitored": "1", "quoteAsset": "1", "notMonitored": "1"} {
		if got := body.Counts[k].(interface{ String() string }).String(); got != want {
			t.Errorf("coverageCounts.%s = %s, want %s", k, got, want)
		}
	}

	// The monitored row carries the domain's answer unchanged (fixture case 1).
	m := body.Items[0]
	for k, want := range map[string]string{
		"verdict": "WITHIN", "ratioA": "1.000000", "ratioLiq": "0.500000", "ratioMan": "0.156250",
		"suppliedUnits": "1000", "exposureUsdc": "2500", "bindingTerm": "LIQUIDATION",
		"manipulationState": "REACHABLE", "contractAddress": contractTSTA,
		"sellDepthAtLiquidationDelta": "5000",
	} {
		if got := m[k]; got != want {
			t.Errorf("monitored %s = %v, want %s", k, got, want)
		}
	}
	if got := m["keelLedgerSeq"].(interface{ String() string }).String(); got != "1000" {
		t.Errorf("keelLedgerSeq = %s", got)
	}
	if got := m["ledgerGap"].(interface{ String() string }).String(); got != "3" {
		t.Errorf("ledgerGap = %s, want 3", got)
	}

	// An unmonitored reserve is a status with a quantity, identified by address,
	// with no asset, no price figure and no verdict. None of those is a zero.
	n := body.Items[2]
	if n["asset"] != nil || n["exposureUsdc"] != nil {
		t.Errorf("unmonitored row: asset %v, exposureUsdc %v, both must be null", n["asset"], n["exposureUsdc"])
	}
	if n["contractAddress"] != contractOther || n["suppliedUnits"] != "100" {
		t.Errorf("unmonitored row identity or supply wrong: %v", n)
	}
	for _, absent := range []string{"verdict", "ratioA", "caveats", "keelLedgerSeq", "ledgerGap"} {
		if _, has := n[absent]; has {
			t.Errorf("unmonitored row carries %q", absent)
		}
	}
	// Pools are sorted by address, whatever order the store returned them in.
	pools := n["pools"].([]any)
	if pools[0].(map[string]any)["poolAddress"] != poolOne {
		t.Errorf("pools are not sorted by address: %v", pools)
	}
}

func TestExposuresWithNoReadingsIsAnEmptyList(t *testing.T) {
	rec := get(t, exposureServer(t, &fakeReader{}), BasePath+"/exposures")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []any `json:"items"`
	}
	decodeBody(t, rec, &body)
	if body.Items == nil || len(body.Items) != 0 {
		t.Errorf("items = %v, want an empty array and not null", body.Items)
	}
}

func TestExposuresRouteExistsOnlyWhenContractsCanBeDerived(t *testing.T) {
	// newTestServer sets no ContractOf: the route must be absent, not wrong.
	rec := get(t, newTestServer(t, &fakeReader{}), BasePath+"/exposures")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 when ContractOf is not set", rec.Code)
	}
}

func TestExposuresStorageFailureIsNot200(t *testing.T) {
	rec := get(t, exposureServer(t, &fakeReader{err: http.ErrAbortHandler}), BasePath+"/exposures")
	if rec.Code == http.StatusOK {
		t.Errorf("a storage failure answered 200: %s", rec.Body.String())
	}
}

// The mock is generated from the contract's own example, so its members are the
// contract's. A row the handler emits must carry exactly the members the mock row of
// the same coverage carries: a missing member is a contract the handler does not
// keep, and an extra one is a field no record names.
func TestExposureRowsCarryExactlyTheMembersOfTheContractExample(t *testing.T) {
	raw, err := os.ReadFile("../../docs/api/mocks/exposures-mixed.json")
	if err != nil {
		t.Fatal(err)
	}
	var mock struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &mock); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, it := range mock.Items {
		c := it["coverage"].(string)
		if _, seen := want[c]; !seen {
			want[c] = sortedKeys(it)
		}
	}

	f := &fakeReader{summaries: []store.Metric{monitoredTSTA()}, total: 1, blendReadings: twoPools()}
	rec := get(t, exposureServer(t, f), BasePath+"/exposures")
	var got struct {
		Items []map[string]any `json:"items"`
	}
	decodeBody(t, rec, &got)
	for _, it := range got.Items {
		c := it["coverage"].(string)
		if g, w := sortedKeys(it), want[c]; strings.Join(g, ",") != strings.Join(w, ",") {
			t.Errorf("%s row members differ from the contract example\n  got:  %v\n  want: %v", c, g, w)
		}
	}
	if len(got.Items) != 3 {
		t.Fatalf("rows = %d", len(got.Items))
	}
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
