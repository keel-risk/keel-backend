// GET /exposures: Blend reserve exposure compared with Keel's capacity.
//
// The contract is docs/api/keel-openapi.yaml (1.12.0) and the rule is
// docs/methodology/12-exposure-comparison.md. This file only ASSEMBLES: it reads
// what was already stored, groups the reserves by asset, and hands each group to
// domain.CompareExposure, which decides every verdict, ratio and caveat. Nothing
// here is a formula. That is rule 1 of this package, and it is also why the file
// is short.
//
// THE DESIGN DECISIONS, in three sentences each.
//
// 1. The reserve is joined to Keel's asset by CONTRACT ADDRESS, and the address of
// each monitored asset is derived by a function the caller passes in
// (ContractResolver). The alternative rejected is importing internal/blend here and
// deriving it inline, which would put the Stellar SDK and an RPC client in this
// package's import graph for the sake of one hash, in a package whose first rule is
// that it never reaches an adapter. The cost is one more Config field, and the route
// is registered only when it is set, because a server without it would call every
// reserve NOT_MONITORED and look correct.
//
// 2. A row that Keel does not monitor is identified by its contract address alone
// and carries `asset: null` (DEC-003 section 14). The alternative rejected is
// guessing a code and an issuer from the ticker in the census file, which CLAUDE.md
// forbids and which would have made an unmonitored row look as complete as a
// monitored one. The contract says the same thing in its schema, so a consumer
// cannot mistake the null for a missing field.
//
// 3. Every reserve of every pool read appears, and the order is fixed: rows with an
// asset sort by code then issuer, rows without sort after them by contract address,
// and pools sort by address. The alternative rejected is the order the database
// returns, which changes with the plan and would make two responses to one input
// differ (non-negotiable rule 2). Map keys are sorted before they are iterated.

package api

import (
	"net/http"
	"sort"

	"github.com/shopspring/decimal"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

// ContractResolver derives the token contract address of an asset. It is pure: the
// address of a classic asset is a hash of the network and the asset, so no lookup
// happens. cmd/keel supplies one built on internal/blend.
type ContractResolver func(domain.Asset) (string, error)

const (
	exposureRatioPlaces = 6
	suppliedBasisLabel  = "UPPER_BOUND"
)

// The texts that go beside a caveat code. The codes are the contract's and the
// sentences are the ones its examples carry (12 section 6).
var caveatText = map[domain.ExposureCaveat]string{
	domain.CaveatChosenNotCalibrated: "The thresholds behind this capacity are chosen, not calibrated against a set of incidents.",
	domain.CaveatLiquidationTermOnly: "The manipulation term is unreachable, so this verdict comes from the liquidation term only.",
	domain.CaveatPathPaymentsAndCEX:  "Path payments and centralised exchange liquidity are not counted, so the ratio may overstate the risk.",
}

const caveatNotShownText = "Not shown: Keel produced no capacity figure for this asset, so there is no liquidation term and no reachability figure to describe."

type exposurePoolJSON struct {
	PoolAddress   string  `json:"poolAddress"`
	PoolLedgerSeq int64   `json:"poolLedgerSeq"`
	SuppliedUnits string  `json:"suppliedUnits"`
	ExposureUsdc  *string `json:"exposureUsdc"`
}

type exposureCaveatJSON struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

type exposureCaveatNotShownJSON struct {
	Code   string `json:"code"`
	Reason string `json:"reason"`
	Text   string `json:"text"`
}

// exposureRowBase is the members every row carries, whatever its coverage.
type exposureRowBase struct {
	Coverage           string             `json:"coverage"`
	ContractAddress    string             `json:"contractAddress"`
	Asset              *assetJSON         `json:"asset"`
	LedgerSeq          int64              `json:"ledgerSeq"`
	MethodologyVersion string             `json:"methodologyVersion"`
	SuppliedUnits      string             `json:"suppliedUnits"`
	ExposureUsdc       *string            `json:"exposureUsdc"`
	PoolLedgerSeqMin   int64              `json:"poolLedgerSeqMin"`
	PoolLedgerSeqMax   int64              `json:"poolLedgerSeqMax"`
	Pools              []exposurePoolJSON `json:"pools"`
}

type exposureRowMonitoredJSON struct {
	exposureRowBase
	Verdict                       string                       `json:"verdict"`
	CapacityIsZero                bool                         `json:"capacityIsZero"`
	MidPrice                      *string                      `json:"midPrice"`
	MaxSafeCollateral             *string                      `json:"maxSafeCollateral"`
	MaxSafeCollateralLiquidation  *string                      `json:"maxSafeCollateralLiquidation"`
	MaxSafeCollateralManipulation *string                      `json:"maxSafeCollateralManipulation"`
	SellDepthAtLiquidationDelta   *string                      `json:"sellDepthAtLiquidationDelta"`
	ManipulationState             *string                      `json:"manipulationState"`
	BindingTerm                   *string                      `json:"bindingTerm"`
	RatioA                        *string                      `json:"ratioA"`
	RatioLiq                      *string                      `json:"ratioLiq"`
	RatioMan                      *string                      `json:"ratioMan"`
	Caveats                       []exposureCaveatJSON         `json:"caveats"`
	CaveatsNotShown               []exposureCaveatNotShownJSON `json:"caveatsNotShown"`
	KeelLedgerSeq                 int64                        `json:"keelLedgerSeq"`
	LedgerGap                     int64                        `json:"ledgerGap"`
}

type exposureCountsJSON struct {
	Monitored    int `json:"monitored"`
	QuoteAsset   int `json:"quoteAsset"`
	NotMonitored int `json:"notMonitored"`
}

type exposureRatioDisplayJSON struct {
	DecimalPlaces int    `json:"decimalPlaces"`
	Rounding      string `json:"rounding"`
}

type exposureResponseJSON struct {
	Items              []any                    `json:"items"`
	CoverageCounts     exposureCountsJSON       `json:"coverageCounts"`
	RatioDisplay       exposureRatioDisplayJSON `json:"ratioDisplay"`
	SuppliedBasis      string                   `json:"suppliedBasis"`
	MethodologyVersion string                   `json:"methodologyVersion"`
}

// reserveGroup is everything the pools hold of one token contract.
type reserveGroup struct {
	contract string
	pools    []domain.PoolSupply
}

func (s *Server) handleExposures(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	readings, err := s.cfg.Reader.LatestBlendPoolReadings(ctx, domain.MethodologyVersion)
	if err != nil {
		s.fail(w, "exposures: pool readings", err)
		return
	}

	monitored, newest, err := s.monitoredByContract(r)
	if err != nil {
		s.fail(w, "exposures: monitored assets", err)
		return
	}
	quoteContract, err := s.cfg.ContractOf(domain.GlobalQuote())
	if err != nil {
		s.fail(w, "exposures: quote asset contract", err)
		return
	}

	// Group the reserves by token contract. A map is used for the grouping only and
	// is never iterated: the keys are sorted first.
	groups := map[string]*reserveGroup{}
	for _, pr := range readings {
		for _, res := range pr.Reserves {
			g := groups[res.Asset]
			if g == nil {
				g = &reserveGroup{contract: res.Asset}
				groups[res.Asset] = g
			}
			g.pools = append(g.pools, domain.PoolSupply{
				Pool: pr.Pool, Supplied: res.Supplied, LedgerSeq: uint32(pr.LedgerSeq),
			})
		}
	}
	contracts := make([]string, 0, len(groups))
	for c := range groups {
		contracts = append(contracts, c)
	}

	type built struct {
		code, issuer string
		hasAsset     bool
		contract     string
		row          any
		coverage     domain.ExposureCoverage
	}
	rows := make([]built, 0, len(contracts))
	for _, c := range contracts {
		g := groups[c]
		sort.Slice(g.pools, func(i, j int) bool { return g.pools[i].Pool < g.pools[j].Pool })

		in := domain.ExposureInput{Pools: g.pools}
		var m store.Metric
		switch mm, isMonitored := monitored[c]; {
		case c == quoteContract:
			in.Coverage = domain.CoverageQuoteAsset
		case isMonitored:
			in.Coverage = domain.CoverageMonitored
			m = mm
			domain.ApplyStoredCapacity(&in, m.Risk, s.cfg.Params)
		default:
			in.Coverage = domain.CoverageNotMonitored
		}

		res, err := domain.CompareExposure(in)
		if err != nil {
			s.fail(w, "exposures: comparison of "+c, err)
			return
		}

		b := built{contract: c, coverage: in.Coverage}
		switch in.Coverage {
		case domain.CoverageMonitored:
			a := asset(m.Risk.Base)
			b.code, b.issuer, b.hasAsset = a.Code, derefOr(a.Issuer, ""), true
			b.row = monitoredRow(c, &a, g.pools, res, in)
		case domain.CoverageQuoteAsset:
			a := asset(domain.GlobalQuote())
			b.code, b.issuer, b.hasAsset = a.Code, derefOr(a.Issuer, ""), true
			b.row = plainRow(c, &a, g.pools, res)
		default:
			b.row = plainRow(c, nil, g.pools, res)
		}
		rows = append(rows, b)
	}

	// Rows with an asset first, by code then issuer; the rest by contract address.
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.hasAsset != b.hasAsset {
			return a.hasAsset
		}
		if a.hasAsset {
			if a.code != b.code {
				return a.code < b.code
			}
			if a.issuer != b.issuer {
				return a.issuer < b.issuer
			}
		}
		return a.contract < b.contract
	})

	out := exposureResponseJSON{
		Items:              make([]any, 0, len(rows)),
		RatioDisplay:       exposureRatioDisplayJSON{DecimalPlaces: exposureRatioPlaces, Rounding: "CEILING"},
		SuppliedBasis:      suppliedBasisLabel,
		MethodologyVersion: domain.MethodologyVersion,
	}
	for _, b := range rows {
		out.Items = append(out.Items, b.row)
		switch b.coverage {
		case domain.CoverageMonitored:
			out.CoverageCounts.Monitored++
		case domain.CoverageQuoteAsset:
			out.CoverageCounts.QuoteAsset++
		default:
			out.CoverageCounts.NotMonitored++
		}
	}
	s.setStaleness(w, newest)
	s.writeJSON(w, http.StatusOK, out)
}

// monitoredByContract returns the newest stored result of every active asset, keyed
// by the token contract address of the asset, and the newest of them all, which sets
// the staleness header. It pages through LatestSummaries because that read is
// bounded at 200 rows.
func (s *Server) monitoredByContract(r *http.Request) (map[string]store.Metric, store.Metric, error) {
	out := map[string]store.Metric{}
	var newest store.Metric
	const page = 200
	for offset := 0; ; offset += page {
		rows, total, err := s.cfg.Reader.LatestSummaries(r.Context(), store.SummaryFilter{Limit: page, Offset: offset})
		if err != nil {
			return nil, store.Metric{}, err
		}
		for _, m := range rows {
			c, err := s.cfg.ContractOf(m.Risk.Base)
			if err != nil {
				return nil, store.Metric{}, err
			}
			out[c] = m
			if m.Risk.LedgerSeq > newest.Risk.LedgerSeq {
				newest = m
			}
		}
		if len(rows) == 0 || offset+len(rows) >= total {
			return out, newest, nil
		}
	}
}

func derefOr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

func exposureBase(contract string, a *assetJSON, coverage domain.ExposureCoverage, pools []domain.PoolSupply, res domain.ExposureResult) exposureRowBase {
	base := exposureRowBase{
		Coverage:           string(coverage),
		ContractAddress:    contract,
		Asset:              a,
		MethodologyVersion: domain.MethodologyVersion,
		SuppliedUnits:      str(res.SuppliedTotal),
		ExposureUsdc:       dec(res.ExposureUSDC),
		PoolLedgerSeqMin:   int64(res.LPoolMin),
		PoolLedgerSeqMax:   int64(res.LPoolMax),
		Pools:              make([]exposurePoolJSON, 0, len(pools)),
	}
	for i, p := range pools {
		var e *decimal.Decimal
		if res.PoolExposure != nil {
			e = res.PoolExposure[i]
		}
		base.Pools = append(base.Pools, exposurePoolJSON{
			PoolAddress:   p.Pool,
			PoolLedgerSeq: int64(p.LedgerSeq),
			SuppliedUnits: str(p.Supplied),
			ExposureUsdc:  dec(e),
		})
	}
	return base
}

// plainRow is a QUOTE_ASSET or NOT_MONITORED row: a quantity and a status, no
// verdict (DEC-028, point 3). Its ledgerSeq is the largest pool ledger, because no
// Keel reading exists for it (the contract's description of `ledgerSeq`).
func plainRow(contract string, a *assetJSON, pools []domain.PoolSupply, res domain.ExposureResult) exposureRowBase {
	base := exposureBase(contract, a, res.Coverage, pools, res)
	base.LedgerSeq = int64(res.LPoolMax)
	return base
}

func monitoredRow(contract string, a *assetJSON, pools []domain.PoolSupply, res domain.ExposureResult, in domain.ExposureInput) exposureRowMonitoredJSON {
	c := res.Comparison
	base := exposureBase(contract, a, domain.CoverageMonitored, pools, res)
	base.LedgerSeq = int64(c.KeelLedger)

	row := exposureRowMonitoredJSON{
		exposureRowBase:               base,
		Verdict:                       string(c.Verdict),
		CapacityIsZero:                c.CapacityIsZero,
		MaxSafeCollateral:             dec(c.CMax),
		MaxSafeCollateralLiquidation:  dec(c.LiquidationTerm),
		MaxSafeCollateralManipulation: dec(c.ManipulationTerm),
		RatioA:                        shown(c.RatioA),
		RatioLiq:                      shown(c.RatioLiq),
		RatioMan:                      shown(c.RatioMan),
		Caveats:                       make([]exposureCaveatJSON, 0, len(c.Caveats)),
		CaveatsNotShown:               make([]exposureCaveatNotShownJSON, 0, len(c.CaveatsNotShown)),
		KeelLedgerSeq:                 int64(c.KeelLedger),
		LedgerGap:                     int64(c.LedgerGap),
	}
	// D_sell(δ_liquidation), the depth inside the liquidation term and the
	// denominator of ratioLiq, read from the same stored metric (contract 1.13.0).
	row.SellDepthAtLiquidationDelta = dec(in.SellDepth)
	// A price of 0 is no price and is sent as null (DEC-027 D2).
	if in.MidPrice != nil && in.MidPrice.IsPositive() {
		row.MidPrice = dec(in.MidPrice)
	}
	if c.ManipulationState != nil {
		v := string(*c.ManipulationState)
		row.ManipulationState = &v
	}
	if c.BindingTerm != nil {
		v := string(*c.BindingTerm)
		row.BindingTerm = &v
	}
	for _, code := range c.Caveats {
		row.Caveats = append(row.Caveats, exposureCaveatJSON{Code: string(code), Text: caveatText[code]})
	}
	for _, n := range c.CaveatsNotShown {
		row.CaveatsNotShown = append(row.CaveatsNotShown, exposureCaveatNotShownJSON{
			Code: string(n.Code), Reason: n.Reason, Text: caveatNotShownText,
		})
	}
	return row
}

// shown renders a ratio to the contract's six places. The figure is already
// rounded up by the domain; this only fixes how many digits are written, so that
// 1 reads 1.000000 and not 1.
func shown(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.StringFixed(exposureRatioPlaces)
	return &s
}
