// Tests for CompareExposure.
//
// EVERY EXPECTED VALUE BELOW IS TRANSCRIBED from testdata/fixtures/exposure-comparison.md,
// verified under DEC-029 on 28 November 2026 and committed (0e90d8f) before
// exposure.go existed. The case names are the fixture's. If a test here fails, the
// code is adjusted and the numbers are not: a disagreement between the two is the
// finding, and editing either side destroys it.
//
// WHAT THIS FILE DOES NOT COVER, SAID OUT LOUD.
//
//   - The first half of fixture case 14, the floor of b_supply x b_rate / 10^12.
//     That conversion happens before this rule (12 section 1) and lives in
//     internal/blend, so the case here starts from the supplied amount it produces.
//   - Every case has C_max built by ComputeMaxSafeCollateral from the case's D_sell
//     and MC_ob, so a wrong C_max would show up here, but that function still has no
//     hand computed oracle of its own (see the header of compute.go).

package domain

import (
	"testing"

	"github.com/shopspring/decimal"
)

type exposureCase struct {
	name     string
	coverage ExposureCoverage // zero means MONITORED
	supplied []string
	ledgers  []uint32 // zero means every pool at 1003
	keel     uint32   // zero means 1000
	price    string   // "" means no price
	dsell    string   // "" means no C_max at all
	mc       string
	reach    bool

	verdict   ExposureVerdict
	zero      bool
	exposure  string // "" means absent
	cmax      string // "" means absent
	liqTerm   string
	manTerm   string
	binding   ExposureBindingTerm
	state     ManipulationState
	ratioA    string // "" means absent; otherwise the SHOWN figure, 6 places
	ratioLiq  string
	ratioMan  string
	caveats   []ExposureCaveat
	notShown  int
	lMin      uint32
	lMax      uint32
	gap       uint32
	poolExpos []string // only where the fixture states them
}

var (
	cv1  = []ExposureCaveat{CaveatChosenNotCalibrated, CaveatPathPaymentsAndCEX}
	cv13 = cv1
	cv23 = []ExposureCaveat{CaveatChosenNotCalibrated, CaveatLiquidationTermOnly, CaveatPathPaymentsAndCEX}
)

func exposureCases() []exposureCase {
	return []exposureCase{
		{name: "1", supplied: []string{"600", "400"}, price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2500", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"1500", "1000"}},
		{name: "1b", supplied: []string{"600.0000001", "400"}, price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictExceeds, exposure: "2500.00000025", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000001", ratioLiq: "0.500001", ratioMan: "0.156251", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "1c", supplied: []string{"599.9999999", "400"}, price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2499.99999975", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "1d", supplied: []string{"400000000000.0000001", "600000000000"}, price: "1",
			dsell: "2000000000000", mc: "8000000000000", reach: true,
			verdict: VerdictExceeds, exposure: "1000000000000.0000001", cmax: "1000000000000",
			liqTerm: "1000000000000", manTerm: "2000000000000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000001", ratioLiq: "0.500001", ratioMan: "0.125001", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "2", supplied: []string{"100"}, price: "2", dsell: "0", mc: "0", reach: false,
			verdict: VerdictExceeds, zero: true, exposure: "200", cmax: "0", liqTerm: "0",
			binding: BindingLiquidation, state: ManipulationUnreachable, caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"200"}},
		{name: "2b", supplied: []string{"100"}, price: "2", dsell: "1000", mc: "0", reach: true,
			verdict: VerdictExceeds, zero: true, exposure: "200", cmax: "0", liqTerm: "500", manTerm: "0",
			binding: BindingManipulation, state: ManipulationFreeToMove,
			ratioLiq: "0.200000", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"200"}},
		{name: "3", supplied: []string{"100"}, price: "2",
			verdict: VerdictUnknown, exposure: "200", caveats: cv13, notShown: 1,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"200"}},
		{name: "4", supplied: []string{"0"}, price: "2", dsell: "6000", mc: "20000", reach: true,
			verdict: VerdictNoExposure, exposure: "0", cmax: "3000", liqTerm: "3000", manTerm: "5000",
			binding: BindingLiquidation, state: ManipulationReachable, caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"0"}},
		{name: "5", supplied: []string{"0"}, price: "2", dsell: "0", mc: "0", reach: false,
			verdict: VerdictNoExposure, exposure: "0", cmax: "0", liqTerm: "0",
			binding: BindingLiquidation, state: ManipulationUnreachable, caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"0"}},
		{name: "5b", supplied: []string{"0"}, price: "2",
			verdict: VerdictNoExposure, exposure: "0", caveats: cv13, notShown: 1,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"0"}},
		{name: "6", supplied: []string{"30", "70"}, price: "2", dsell: "0", mc: "0", reach: false,
			verdict: VerdictExceeds, zero: true, exposure: "200", cmax: "0", liqTerm: "0",
			binding: BindingLiquidation, state: ManipulationUnreachable, caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"60", "140"}},
		{name: "7a", supplied: []string{"600", "400"}, ledgers: []uint32{1003, 1003}, keel: 1000,
			price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2500", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"1500", "1000"}},
		{name: "7b", supplied: []string{"600", "400"}, ledgers: []uint32{4000, 4000}, keel: 1000,
			price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2500", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 4000, lMax: 4000, gap: 3000, poolExpos: []string{"1500", "1000"}},
		{name: "7c", supplied: []string{"600", "400"}, ledgers: []uint32{1000, 1000}, keel: 4000,
			price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2500", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 1000, lMax: 1000, gap: 3000, poolExpos: []string{"1500", "1000"}},
		{name: "7d", supplied: []string{"500", "300", "200"}, ledgers: []uint32{1003, 1006, 960}, keel: 1000,
			price: "2.5", dsell: "5000", mc: "16000", reach: true,
			verdict: VerdictWithin, exposure: "2500", cmax: "2500", liqTerm: "2500", manTerm: "4000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "1.000000", ratioLiq: "0.500000", ratioMan: "0.156250", caveats: cv13,
			lMin: 960, lMax: 1006, gap: 40, poolExpos: []string{"1250", "750", "500"}},
		{name: "8", supplied: []string{"100"}, dsell: "6000", mc: "20000", reach: true,
			verdict: VerdictExposureUnpriced, cmax: "3000", liqTerm: "3000", manTerm: "5000",
			binding: BindingLiquidation, state: ManipulationReachable, caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "8b", supplied: []string{"100"}, dsell: "0", mc: "0", reach: false,
			verdict: VerdictExceeds, zero: true, cmax: "0", liqTerm: "0",
			binding: BindingLiquidation, state: ManipulationUnreachable, caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "8c", supplied: []string{"0"}, dsell: "6000", mc: "20000", reach: true,
			verdict: VerdictNoExposure, cmax: "3000", liqTerm: "3000", manTerm: "5000",
			binding: BindingLiquidation, state: ManipulationReachable, caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "8d", supplied: []string{"100"}, price: "0", dsell: "6000", mc: "20000", reach: true,
			verdict: VerdictExposureUnpriced, cmax: "3000", liqTerm: "3000", manTerm: "5000",
			binding: BindingLiquidation, state: ManipulationReachable, caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "8e", supplied: []string{"100"},
			verdict: VerdictUnknown, caveats: cv13, notShown: 1,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "9", supplied: []string{"100"}, price: "10", dsell: "4000", mc: "8000", reach: true,
			verdict: VerdictWithin, exposure: "1000", cmax: "2000", liqTerm: "2000", manTerm: "2000",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "0.500000", ratioLiq: "0.250000", ratioMan: "0.125000", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3, poolExpos: []string{"1000"}},
		{name: "10", coverage: CoverageNotMonitored, supplied: []string{"40", "60"},
			lMin: 1003, lMax: 1003},
		{name: "10b", coverage: CoverageNotMonitored, supplied: []string{"40", "60"}, ledgers: []uint32{1003, 1006},
			lMin: 1003, lMax: 1006},
		{name: "11", coverage: CoverageQuoteAsset, supplied: []string{"5000000"},
			lMin: 1003, lMax: 1003},
		{name: "11b", coverage: CoverageNotMonitored, supplied: []string{"5000000"},
			lMin: 1003, lMax: 1003},
		{name: "12", supplied: []string{"300"}, price: "2", dsell: "10000", mc: "8000", reach: true,
			verdict: VerdictWithin, exposure: "600", cmax: "2000", liqTerm: "5000", manTerm: "2000",
			binding: BindingManipulation, state: ManipulationReachable,
			ratioA: "0.300000", ratioLiq: "0.060000", ratioMan: "0.075000", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "12b", supplied: []string{"1500"}, price: "2", dsell: "4000", mc: "0", reach: false,
			verdict: VerdictExceeds, exposure: "3000", cmax: "2000", liqTerm: "2000",
			binding: BindingLiquidation, state: ManipulationUnreachable,
			ratioA: "1.500000", ratioLiq: "0.750000", caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "13", supplied: []string{"161000000"}, price: "1", dsell: "2", mc: "8", reach: true,
			verdict: VerdictExceeds, exposure: "161000000", cmax: "1", liqTerm: "1", manTerm: "2",
			binding: BindingLiquidation, state: ManipulationReachable,
			ratioA: "161000000.000000", ratioLiq: "80500000.000000", ratioMan: "20125000.000000", caveats: cv13,
			lMin: 1003, lMax: 1003, gap: 3},
		{name: "14", supplied: []string{"0.0000004"}, price: "2", dsell: "2", mc: "0", reach: false,
			verdict: VerdictWithin, exposure: "0.0000008", cmax: "1", liqTerm: "1",
			binding: BindingLiquidation, state: ManipulationUnreachable,
			ratioA: "0.000001", ratioLiq: "0.000001", caveats: cv23,
			lMin: 1003, lMax: 1003, gap: 3},
	}
}

func optDec(s string) *decimal.Decimal {
	if s == "" {
		return nil
	}
	d := dec(s)
	return &d
}

// inputFor builds the ExposureInput of a case the way an adapter would: C_max comes
// from ComputeMaxSafeCollateral and is passed through, never restated.
func inputFor(c exposureCase) ExposureInput {
	cov := c.coverage
	if cov == "" {
		cov = CoverageMonitored
	}
	keel := c.keel
	if keel == 0 {
		keel = 1000
	}
	pools := make([]PoolSupply, len(c.supplied))
	for i, s := range c.supplied {
		l := uint32(1003)
		if len(c.ledgers) > 0 {
			l = c.ledgers[i]
		}
		pools[i] = PoolSupply{Pool: "pool", Supplied: dec(s), LedgerSeq: l}
	}
	in := ExposureInput{Coverage: cov, Pools: pools, KeelLedger: keel, MidPrice: optDec(c.price)}
	if c.dsell == "" {
		return in
	}
	p := DefaultParams()
	depth := []DepthPoint{{Delta: p.LiquidationDelta, SellSide: dec(c.dsell)}}
	mc := []ManipulationPoint{{Delta: p.ManipulationCriticalDelta, Cost: dec(c.mc), Reachable: c.reach}}
	in.CMax, in.LiquidationLimit, in.ManipulationLimit, _ = ComputeMaxSafeCollateral(depth, mc, p)
	sd := dec(c.dsell)
	in.SellDepth = &sd
	if c.reach {
		cost := dec(c.mc)
		in.ManipulationCost = &cost
	}
	return in
}

func eqDec(t *testing.T, label string, got *decimal.Decimal, want string) {
	t.Helper()
	switch {
	case want == "" && got != nil:
		t.Errorf("%s: want absent, got %s", label, got)
	case want != "" && got == nil:
		t.Errorf("%s: want %s, got absent", label, want)
	case want != "" && !got.Equal(dec(want)):
		t.Errorf("%s: want %s, got %s", label, want, got)
	}
}

func eqShown(t *testing.T, label string, got *decimal.Decimal, want string) {
	t.Helper()
	switch {
	case want == "" && got != nil:
		t.Errorf("%s: want absent, got %s", label, got.StringFixed(6))
	case want != "" && got == nil:
		t.Errorf("%s: want %s, got absent", label, want)
	case want != "" && got.StringFixed(6) != want:
		t.Errorf("%s: want %s, got %s", label, want, got.StringFixed(6))
	}
}

func TestCompareExposureAgainstTheFixture(t *testing.T) {
	for _, c := range exposureCases() {
		t.Run(c.name, func(t *testing.T) {
			res, err := CompareExposure(inputFor(c))
			if err != nil {
				t.Fatal(err)
			}
			total := decimal.Zero
			for _, s := range c.supplied {
				total = total.Add(dec(s))
			}
			if !res.SuppliedTotal.Equal(total) {
				t.Errorf("supplied total: want %s, got %s", total, res.SuppliedTotal)
			}
			if res.LPoolMin != c.lMin || res.LPoolMax != c.lMax {
				t.Errorf("L_pool min/max: want %d/%d, got %d/%d", c.lMin, c.lMax, res.LPoolMin, res.LPoolMax)
			}
			eqDec(t, "exposure_USDC", res.ExposureUSDC, c.exposure)
			if len(c.poolExpos) > 0 {
				if len(res.PoolExposure) != len(c.poolExpos) {
					t.Fatalf("per-pool exposure: want %d rows, got %d", len(c.poolExpos), len(res.PoolExposure))
				}
				for i, w := range c.poolExpos {
					eqDec(t, "pool exposure", res.PoolExposure[i], w)
				}
			}

			if c.coverage != "" && c.coverage != CoverageMonitored {
				if res.Comparison != nil {
					t.Fatalf("a %s row carries a comparison", c.coverage)
				}
				return
			}
			cmp := res.Comparison
			if cmp == nil {
				t.Fatal("a MONITORED row carries no comparison")
			}
			if cmp.Verdict != c.verdict {
				t.Errorf("verdict: want %s, got %s", c.verdict, cmp.Verdict)
			}
			if cmp.CapacityIsZero != c.zero {
				t.Errorf("capacityIsZero: want %v, got %v", c.zero, cmp.CapacityIsZero)
			}
			eqDec(t, "C_max", cmp.CMax, c.cmax)
			eqDec(t, "liquidation term", cmp.LiquidationTerm, c.liqTerm)
			eqDec(t, "manipulation term", cmp.ManipulationTerm, c.manTerm)
			eqShown(t, "R_A", cmp.RatioA, c.ratioA)
			eqShown(t, "R_liq", cmp.RatioLiq, c.ratioLiq)
			eqShown(t, "R_man", cmp.RatioMan, c.ratioMan)

			if c.cmax == "" {
				if cmp.BindingTerm != nil || cmp.ManipulationState != nil {
					t.Errorf("no C_max, yet a binding term or manipulation state was named")
				}
			} else {
				if cmp.BindingTerm == nil || *cmp.BindingTerm != c.binding {
					t.Errorf("binding term: want %s, got %v", c.binding, cmp.BindingTerm)
				}
				if cmp.ManipulationState == nil || *cmp.ManipulationState != c.state {
					t.Errorf("manipulation state: want %s, got %v", c.state, cmp.ManipulationState)
				}
			}

			if len(cmp.Caveats) != len(c.caveats) {
				t.Fatalf("caveats: want %v, got %v", c.caveats, cmp.Caveats)
			}
			for i := range c.caveats {
				if cmp.Caveats[i] != c.caveats[i] {
					t.Errorf("caveats: want %v, got %v", c.caveats, cmp.Caveats)
				}
			}
			if len(cmp.CaveatsNotShown) != c.notShown {
				t.Errorf("caveats not shown: want %d, got %v", c.notShown, cmp.CaveatsNotShown)
			}
			if cmp.LedgerGap != c.gap {
				t.Errorf("ledgerGap: want %d, got %d", c.gap, cmp.LedgerGap)
			}
		})
	}
}

// The verdict is decided by the exact comparison and never by the shown ratio
// (12 section 3). Case 1d is the one where the two disagree most: the shown ratio
// would read 1.000000 if the quotient were cut at 16 places before the ceiling.
func TestVerdictDoesNotDependOnTheShownRatio(t *testing.T) {
	var c exposureCase
	for _, x := range exposureCases() {
		if x.name == "1d" {
			c = x
		}
	}
	res, err := CompareExposure(inputFor(c))
	if err != nil {
		t.Fatal(err)
	}
	if res.Comparison.Verdict != VerdictExceeds {
		t.Fatalf("verdict: want EXCEEDS, got %s", res.Comparison.Verdict)
	}
	cut := res.ExposureUSDC.Div(*res.Comparison.CMax).Round(6)
	if cut.GreaterThan(decimal.NewFromInt(1)) {
		t.Fatalf("the case no longer discriminates: a quotient cut at the library precision already exceeds 1 (%s)", cut)
	}
	if !res.Comparison.RatioA.GreaterThan(decimal.NewFromInt(1)) {
		t.Errorf("R_A shown %s beside EXCEEDS: it must read above 1", res.Comparison.RatioA.StringFixed(6))
	}
}

func TestCompareExposureRefusesAnInputThatIsNotAReading(t *testing.T) {
	good := exposureCases()[0]
	for name, mut := range map[string]func(*ExposureInput){
		"no pools":          func(in *ExposureInput) { in.Pools = nil },
		"negative supply":   func(in *ExposureInput) { in.Pools[0].Supplied = dec("-1") },
		"negative price":    func(in *ExposureInput) { p := dec("-2"); in.MidPrice = &p },
		"c_max without liq": func(in *ExposureInput) { in.LiquidationLimit = nil },
		"unknown coverage":  func(in *ExposureInput) { in.Coverage = "SOMETHING" },
	} {
		t.Run(name, func(t *testing.T) {
			in := inputFor(good)
			mut(&in)
			if _, err := CompareExposure(in); err == nil {
				t.Error("want an error")
			}
		})
	}
}
