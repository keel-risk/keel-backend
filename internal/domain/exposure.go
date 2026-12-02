// The comparison of a Blend reserve's exposure with C_max.
//
// THE ORDERING RULE, ANSWERED OUT LOUD. Every function here is judged against
// testdata/fixtures/exposure-comparison.md, which exists and was verified under
// DEC-029 on 28 November 2026 (commit 0e90d8f) BEFORE this file was written. Its 29
// cases cover every verdict row, the three ratios and their display, the binding
// term, the caveats, the two ledgers and the three coverage values. The tests are in
// exposure_test.go and carry the fixture's numbers, not numbers this code produced.
// Neither side is adjusted to match the other: a disagreement is the finding.
//
// WHERE THE RULES COME FROM. docs/methodology/12-exposure-comparison.md is the
// definition, and where this file and that document disagree the document is right.
// It transcribes DEC-025 (with sections 3.1 to 3.4), DEC-027 and DEC-028. This file
// owns no threshold: the only constant it names is the 6 places of the display, and
// 12 section 3 says that number is chosen, not calibrated.
//
// WHAT THIS FILE DOES NOT DO. It does not compute C_max (ComputeMaxSafeCollateral
// does, and its results are inputs here), does not fetch a price or a pool, does not
// decide which assets Keel monitors, and does not write the sentence of a caveat.
// That is the adapter's and the API's, so this function stays pure.

package domain

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/shopspring/decimal"
)

// ExposureCoverage says whether the comparison is made for an asset (DEC-028).
type ExposureCoverage string

// The three coverage states of DEC-028.
const (
	CoverageMonitored    ExposureCoverage = "MONITORED"
	CoverageQuoteAsset   ExposureCoverage = "QUOTE_ASSET"
	CoverageNotMonitored ExposureCoverage = "NOT_MONITORED"
)

// ExposureVerdict is the headline of a MONITORED row. The string values belong to
// the contract (ExposureVerdict in docs/api/keel-openapi.yaml).
type ExposureVerdict string

// The verdicts a MONITORED row can carry.
const (
	VerdictNoExposure       ExposureVerdict = "NO_EXPOSURE"
	VerdictUnknown          ExposureVerdict = "UNKNOWN"
	VerdictExceeds          ExposureVerdict = "EXCEEDS"
	VerdictWithin           ExposureVerdict = "WITHIN"
	VerdictExposureUnpriced ExposureVerdict = "EXPOSURE_UNPRICED"
)

// ExposureBindingTerm names the smaller term of C_max (12 section 4).
type ExposureBindingTerm string

// The two terms of C_max.
const (
	BindingLiquidation  ExposureBindingTerm = "LIQUIDATION"
	BindingManipulation ExposureBindingTerm = "MANIPULATION"
)

// ManipulationState is the state of the manipulation term of C_max (12 sections 4
// and 6).
type ManipulationState string

// The three states of the manipulation term.
const (
	ManipulationReachable   ManipulationState = "REACHABLE"
	ManipulationUnreachable ManipulationState = "UNREACHABLE"
	ManipulationFreeToMove  ManipulationState = "FREE_TO_MOVE"
)

// ExposureCaveat is one of the three caveats of 12 section 6, as a code. The
// sentence belongs to the API layer.
type ExposureCaveat string

// The three caveats of 12 section 6.
const (
	CaveatChosenNotCalibrated ExposureCaveat = "CHOSEN_NOT_CALIBRATED"
	CaveatLiquidationTermOnly ExposureCaveat = "LIQUIDATION_TERM_ONLY"
	CaveatPathPaymentsAndCEX  ExposureCaveat = "PATH_PAYMENTS_AND_CEX_NOT_COUNTED"
)

// CaveatNotShown is a caveat the methodology removes on a row, with the reason
// (DEC-025 section 3.4 item 2; DEC-003 section 13).
type CaveatNotShown struct {
	Code   ExposureCaveat
	Reason string
}

// ReasonNoCapacityFigure is the one reason a caveat is removed: Keel produced no
// C_max, so there is no liquidation term for the caveat to describe.
const ReasonNoCapacityFigure = "NO_CAPACITY_FIGURE"

// ratioPlaces is the number of decimals a ratio is shown to, rounded up (12
// section 3). Chosen, not calibrated.
const ratioPlaces = 6

// PoolSupply is what one Blend pool holds of the asset, in units of the asset.
type PoolSupply struct {
	Pool      string
	Supplied  decimal.Decimal
	LedgerSeq uint32
}

// ExposureInput is everything the comparison needs, already read.
//
// CMax, LiquidationLimit and ManipulationLimit are the first three results of
// ComputeMaxSafeCollateral, passed through unchanged, so C_max has one definition.
// SellDepth is D_sell at the liquidation delta, and ManipulationCost is the cost at
// the critical delta: the raw denominators of R_liq and R_man, which differ from
// the two limits by the factors h and m (12 section 4).
type ExposureInput struct {
	Coverage ExposureCoverage
	Pools    []PoolSupply

	// MidPrice is Keel's USDC mid price at KeelLedger. Nil or not above 0 means no
	// price (DEC-027 D2).
	MidPrice *decimal.Decimal

	KeelLedger uint32

	CMax              *decimal.Decimal
	LiquidationLimit  *decimal.Decimal
	ManipulationLimit *decimal.Decimal
	SellDepth         *decimal.Decimal
	ManipulationCost  *decimal.Decimal
}

// ExposureComparison is the part of the result that exists on a MONITORED row and
// on no other (DEC-028 point 3).
type ExposureComparison struct {
	Verdict ExposureVerdict
	// CapacityIsZero is true exactly for the row 3 case, EXCEEDS with C_max = 0.
	CapacityIsZero bool

	CMax              *decimal.Decimal
	LiquidationTerm   *decimal.Decimal
	ManipulationTerm  *decimal.Decimal
	ManipulationState *ManipulationState
	BindingTerm       *ExposureBindingTerm

	// RatioA, RatioLiq and RatioMan are the SHOWN figures: 6 places, rounded up from
	// the exact quotient. Nothing may derive the verdict from them.
	RatioA   *decimal.Decimal
	RatioLiq *decimal.Decimal
	RatioMan *decimal.Decimal

	Caveats         []ExposureCaveat
	CaveatsNotShown []CaveatNotShown

	KeelLedger uint32
	LedgerGap  uint32
}

// ExposureResult is one asset row. Comparison is nil unless Coverage is MONITORED.
type ExposureResult struct {
	Coverage ExposureCoverage

	SuppliedTotal decimal.Decimal
	LPoolMin      uint32
	LPoolMax      uint32

	// ExposureUSDC is nil with no price and on every row that is not MONITORED
	// (DEC-027 D3; DEC-028 point 4). PoolExposure is parallel to the input pools.
	ExposureUSDC *decimal.Decimal
	PoolExposure []*decimal.Decimal

	Comparison *ExposureComparison
}

// CompareExposure applies docs/methodology/12-exposure-comparison.md to one asset.
//
// It returns an error only for an input that is not a reading at all: no pools, a
// negative supply, a negative price, or a C_max with no liquidation term. Every
// absence the methodology defines (no price, no C_max, an unreachable manipulation
// term) is a result and not an error.
func CompareExposure(in ExposureInput) (ExposureResult, error) {
	switch in.Coverage {
	case CoverageMonitored, CoverageQuoteAsset, CoverageNotMonitored:
	default:
		return ExposureResult{}, fmt.Errorf("exposure: unknown coverage %q", in.Coverage)
	}
	if len(in.Pools) == 0 {
		return ExposureResult{}, errors.New("exposure: an asset row needs at least one pool")
	}

	res := ExposureResult{Coverage: in.Coverage, LPoolMin: in.Pools[0].LedgerSeq, LPoolMax: in.Pools[0].LedgerSeq}
	for _, p := range in.Pools {
		if p.Supplied.IsNegative() {
			return ExposureResult{}, fmt.Errorf("exposure: pool %s has a negative supply", p.Pool)
		}
		res.SuppliedTotal = res.SuppliedTotal.Add(p.Supplied)
		if p.LedgerSeq < res.LPoolMin {
			res.LPoolMin = p.LedgerSeq
		}
		if p.LedgerSeq > res.LPoolMax {
			res.LPoolMax = p.LedgerSeq
		}
	}

	// A row that is not MONITORED shows the supply and the ledgers and nothing else
	// (12 section 1, DEC-028 points 3 and 4).
	if in.Coverage != CoverageMonitored {
		return res, nil
	}

	if in.MidPrice != nil && in.MidPrice.IsNegative() {
		return ExposureResult{}, errors.New("exposure: a negative price is not a price")
	}
	if in.CMax != nil && in.LiquidationLimit == nil {
		return ExposureResult{}, errors.New("exposure: C_max without a liquidation term")
	}

	priced := in.MidPrice != nil && in.MidPrice.IsPositive()
	if priced {
		total := decimal.Zero
		res.PoolExposure = make([]*decimal.Decimal, len(in.Pools))
		for i, p := range in.Pools {
			e := p.Supplied.Mul(*in.MidPrice)
			res.PoolExposure[i] = &e
			total = total.Add(e)
		}
		res.ExposureUSDC = &total
	}

	c := &ExposureComparison{
		CMax:             in.CMax,
		LiquidationTerm:  in.LiquidationLimit,
		ManipulationTerm: in.ManipulationLimit,
		KeelLedger:       in.KeelLedger,
	}
	res.Comparison = c

	c.LedgerGap = ledgerGap(in.Pools, in.KeelLedger)
	c.ManipulationState, c.BindingTerm = termStates(in)
	c.Caveats, c.CaveatsNotShown = caveats(in.CMax, c.ManipulationState)
	c.Verdict, c.CapacityIsZero = verdict(res.SuppliedTotal, in.CMax, priced, res.ExposureUSDC)

	// R_A exists only when the comparison itself decided the verdict (12 section 2).
	if (c.Verdict == VerdictExceeds && !c.CapacityIsZero) || c.Verdict == VerdictWithin {
		c.RatioA = ceilQuotient(*res.ExposureUSDC, *in.CMax)
	}

	// The raw ratios follow their own rule, not the verdict's (12 section 4,
	// DEC-025 section 3.3): exposure above 0, and the denominator above 0.
	if res.ExposureUSDC != nil && res.ExposureUSDC.IsPositive() {
		if in.SellDepth != nil && in.SellDepth.IsPositive() {
			c.RatioLiq = ceilQuotient(*res.ExposureUSDC, *in.SellDepth)
		}
		if c.ManipulationState != nil && *c.ManipulationState == ManipulationReachable &&
			in.ManipulationCost != nil && in.ManipulationCost.IsPositive() {
			c.RatioMan = ceilQuotient(*res.ExposureUSDC, *in.ManipulationCost)
		}
	}
	return res, nil
}

// verdict applies the rows of 12 section 2 in order and the first match wins. The
// comparison of rows 4 and 5 is exact and never goes through a ratio.
func verdict(total decimal.Decimal, cmax *decimal.Decimal, priced bool, exposure *decimal.Decimal) (ExposureVerdict, bool) {
	switch {
	case total.IsZero():
		return VerdictNoExposure, false
	case cmax == nil:
		return VerdictUnknown, false
	case cmax.IsZero():
		return VerdictExceeds, true
	case !priced:
		return VerdictExposureUnpriced, false
	case exposure.GreaterThan(*cmax):
		return VerdictExceeds, false
	default:
		return VerdictWithin, false
	}
}

// termStates names the state of the manipulation term and the binding term. Both
// are nil when there is no C_max: there is no term to name (12 section 4).
//
// The state is read from ManipulationLimit alone: nil is unreachable, 0 is free to
// move, anything else is reachable. A tie names liquidation, because it is the term
// that always exists (DEC-025 section 3.2 item B3b).
func termStates(in ExposureInput) (*ManipulationState, *ExposureBindingTerm) {
	if in.CMax == nil {
		return nil, nil
	}
	state := ManipulationReachable
	switch {
	case in.ManipulationLimit == nil:
		state = ManipulationUnreachable
	case in.ManipulationLimit.IsZero():
		state = ManipulationFreeToMove
	}
	binding := BindingLiquidation
	if in.ManipulationLimit != nil && in.ManipulationLimit.LessThan(*in.LiquidationLimit) {
		binding = BindingManipulation
	}
	return &state, &binding
}

// caveats returns the caveats of 12 section 6, in the order of the document, and the
// one removal DEC-025 section 3.4 item 2 records. Caveat 2 is shown exactly when the
// manipulation term is unreachable, and is removed with a reason when there is no
// C_max at all.
func caveats(cmax *decimal.Decimal, state *ManipulationState) ([]ExposureCaveat, []CaveatNotShown) {
	out := []ExposureCaveat{CaveatChosenNotCalibrated}
	if state != nil && *state == ManipulationUnreachable {
		out = append(out, CaveatLiquidationTermOnly)
	}
	out = append(out, CaveatPathPaymentsAndCEX)

	notShown := []CaveatNotShown{}
	if cmax == nil {
		notShown = append(notShown, CaveatNotShown{Code: CaveatLiquidationTermOnly, Reason: ReasonNoCapacityFigure})
	}
	return out, notShown
}

// ledgerGap is the largest |L_pool - L_keel| over the pools (12 section 7). It is
// not the spread of the pool ledgers, and not the distance of one chosen pool.
func ledgerGap(pools []PoolSupply, keel uint32) uint32 {
	var gap uint32
	for _, p := range pools {
		var d uint32
		if p.LedgerSeq >= keel {
			d = p.LedgerSeq - keel
		} else {
			d = keel - p.LedgerSeq
		}
		if d > gap {
			gap = d
		}
	}
	return gap
}

// ceilQuotient returns n / d rounded UP to ratioPlaces decimals, taken from the
// exact quotient (12 section 3). n and d must be positive.
//
// decimal.Div cuts at DivisionPrecision (16 places) before any rounding sees the
// result, and an excess smaller than that is lost, which is how 1 + 1e-19 would read
// 1.000000 beside EXCEEDS. So the quotient is formed from the coefficients and
// exponents as integers and rounded once, at the end.
func ceilQuotient(n, d decimal.Decimal) *decimal.Decimal {
	// n/d * 10^places = (cn * 10^en * 10^places) / (cd * 10^ed)
	num := new(big.Int).Set(n.Coefficient())
	den := new(big.Int).Set(d.Coefficient())
	shift := int(n.Exponent()) + ratioPlaces - int(d.Exponent())
	ten := big.NewInt(10)
	if shift >= 0 {
		num.Mul(num, new(big.Int).Exp(ten, big.NewInt(int64(shift)), nil))
	} else {
		den.Mul(den, new(big.Int).Exp(ten, big.NewInt(int64(-shift)), nil))
	}
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	out := decimal.NewFromBigInt(q, -ratioPlaces)
	return &out
}

// ApplyStoredCapacity fills the capacity members of an ExposureInput from a stored
// result. C_max and its two terms are the stored figures, passed through unchanged,
// so this is not a second computation of C_max and cannot drift from the first. The
// two raw denominators of R_liq and R_man are read from the stored ladders at the
// rungs the parameters name. A rung that is missing, or a target that is
// unreachable, leaves its denominator nil and its ratio absent: a missing rung is
// not a zero (the same refusal as findDepth).
func ApplyStoredCapacity(in *ExposureInput, r AssetRisk, p Params) {
	in.MidPrice = r.MidPrice
	in.KeelLedger = r.LedgerSeq
	in.CMax = r.MaxSafeCollateral
	in.LiquidationLimit = r.MaxSafeCollateralLiquidation
	in.ManipulationLimit = r.MaxSafeCollateralManipulation
	if d, ok := findDepth(r.Depth, p.LiquidationDelta); ok {
		sell := d.SellSide
		in.SellDepth = &sell
	}
	if m, ok := findManipulation(r.ManipulationCostOrderbookOnly, p.ManipulationCriticalDelta); ok && m.Reachable {
		cost := m.Cost
		in.ManipulationCost = &cost
	}
}
