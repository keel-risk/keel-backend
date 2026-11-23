package blend

import (
	"context"
	"fmt"
	"math/big"

	"github.com/shopspring/decimal"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// poolStatusLabels are the Blend v2 pool statuses, from blend-contracts-v2
// pool/src/pool/status.rs, as the 4 November census recorded them.
var poolStatusLabels = map[uint32]string{
	0: "admin active",
	1: "active",
	2: "admin on-ice",
	3: "on-ice",
	4: "admin frozen",
	5: "frozen",
	6: "setup",
}

// StatusLabel names a status code, or "unknown" for one this build has not seen.
func StatusLabel(code uint32) string {
	if l, ok := poolStatusLabels[code]; ok {
		return l
	}
	return "unknown"
}

// rateScalar is Blend's fixed point scale for b_rate and d_rate (12 decimals).
// It is a constant of the contract, not a methodology choice.
var rateScalar = new(big.Int).Exp(big.NewInt(10), big.NewInt(12), nil)

// ReserveReading is one reserve of one pool as the pool contract reported it.
//
// Amounts are decimal.Decimal and marshal to JSON as strings. The four raw
// fields are the integers the contract returned, kept so a reader can redo the
// arithmetic without trusting this package's.
type ReserveReading struct {
	Asset    string  `json:"asset"`
	Index    *uint32 `json:"index,omitempty"`
	Decimals uint32  `json:"decimals"`

	// Supplied and Borrowed are in whole tokens, to the token's own decimals:
	// b_supply * b_rate rounded DOWN and d_supply * d_rate rounded UP, which is how the
	// pool contract converts them (fixed_mul_floor and fixed_mul_ceil). What it owes the
	// depositors rounds down and what the borrowers owe rounds up.
	Supplied decimal.Decimal `json:"supplied"`
	Borrowed decimal.Decimal `json:"borrowed"`

	BSupply string `json:"bSupplyRaw"`
	BRate   string `json:"bRateRaw"`
	DSupply string `json:"dSupplyRaw"`
	DRate   string `json:"dRateRaw"`

	// Optional configuration. A nil means the contract did not return the field,
	// which is not the same as zero.
	CFactor   *uint32          `json:"cFactor,omitempty"`
	LFactor   *uint32          `json:"lFactor,omitempty"`
	Enabled   *bool            `json:"enabled,omitempty"`
	SupplyCap *decimal.Decimal `json:"supplyCap,omitempty"`

	// LedgerSeq is the ledger this reserve was read at.
	LedgerSeq uint32 `json:"ledgerSeq"`
}

// PoolReading is one pool at one ledger.
type PoolReading struct {
	Pool        string `json:"pool"`
	Status      uint32 `json:"status"`
	StatusLabel string `json:"statusLabel"`
	// Oracle is the oracle contract the pool is configured with. Its source class
	// (SDEX, external feed, NAV) is NOT decided here.
	Oracle   string           `json:"oracle"`
	Reserves []ReserveReading `json:"reserves"`

	// LedgerSeq is the ledger of the first call of the read. Consistent is true
	// when every call of the read reported that same ledger.
	LedgerSeq          uint32 `json:"ledgerSeq"`
	Consistent         bool   `json:"ledgerConsistent"`
	MethodologyVersion string `json:"methodologyVersion"`
}

// Invoker is the one thing Reader needs from the RPC client, so tests can
// replace it.
type Invoker interface {
	Invoke(ctx context.Context, contract, fn string, args ...xdr.ScVal) (Invocation, error)
}

// Reader reads pools. MethodologyVersion is stamped on every reading, per rule 1
// of CLAUDE.md; it names the engine version the figures are published under and
// has no effect on what is read.
type Reader struct {
	RPC                Invoker
	MethodologyVersion string
	// Attempts bounds how many times a pool is re-read to get one ledger. Zero
	// means three.
	Attempts int
}

// ReadPool reads a pool's configuration and every reserve it lists. It retries
// when the calls land on different ledgers and, if no attempt is consistent,
// returns the last reading with Consistent false rather than an error, because an
// inconsistent reading is still evidence and the caller decides what to do.
func (r *Reader) ReadPool(ctx context.Context, pool string) (PoolReading, error) {
	attempts := r.Attempts
	if attempts <= 0 {
		attempts = 3
	}
	var last PoolReading
	for i := 0; i < attempts; i++ {
		reading, err := r.readOnce(ctx, pool)
		if err != nil {
			return PoolReading{}, err
		}
		if reading.Consistent {
			return reading, nil
		}
		last = reading
	}
	return last, nil
}

func (r *Reader) readOnce(ctx context.Context, pool string) (PoolReading, error) {
	cfgCall, err := r.RPC.Invoke(ctx, pool, "get_config")
	if err != nil {
		return PoolReading{}, err
	}
	cfg, err := structFields(cfgCall.Value)
	if err != nil {
		return PoolReading{}, fmt.Errorf("blend: %s get_config: %w", pool, err)
	}
	status, err := cfg.u32("status")
	if err != nil {
		return PoolReading{}, fmt.Errorf("blend: %s get_config: %w", pool, err)
	}
	oracle, err := cfg.address("oracle")
	if err != nil {
		return PoolReading{}, fmt.Errorf("blend: %s get_config: %w", pool, err)
	}

	listCall, err := r.RPC.Invoke(ctx, pool, "get_reserve_list")
	if err != nil {
		return PoolReading{}, err
	}
	assets, err := addressList(listCall.Value)
	if err != nil {
		return PoolReading{}, fmt.Errorf("blend: %s get_reserve_list: %w", pool, err)
	}

	out := PoolReading{
		Pool: pool, Status: status, StatusLabel: StatusLabel(status), Oracle: oracle,
		Reserves:  make([]ReserveReading, 0, len(assets)),
		LedgerSeq: cfgCall.LedgerSeq, Consistent: listCall.LedgerSeq == cfgCall.LedgerSeq,
		MethodologyVersion: r.MethodologyVersion,
	}
	for _, asset := range assets {
		arg, err := addressArg(asset)
		if err != nil {
			return PoolReading{}, err
		}
		call, err := r.RPC.Invoke(ctx, pool, "get_reserve", arg)
		if err != nil {
			return PoolReading{}, err
		}
		res, err := decodeReserve(asset, call)
		if err != nil {
			return PoolReading{}, fmt.Errorf("blend: %s get_reserve %s: %w", pool, asset, err)
		}
		if call.LedgerSeq != cfgCall.LedgerSeq {
			out.Consistent = false
		}
		out.Reserves = append(out.Reserves, res)
	}
	return out, nil
}

func addressList(v xdr.ScVal) ([]string, error) {
	if v.Type != xdr.ScValTypeScvVec || v.Vec == nil || *v.Vec == nil {
		return nil, fmt.Errorf("expected a vector, got %s", v.Type)
	}
	items := **v.Vec
	out := make([]string, 0, len(items))
	for i, it := range items {
		s, err := addressString(it)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		out = append(out, s)
	}
	return out, nil
}

func decodeReserve(asset string, call Invocation) (ReserveReading, error) {
	top, err := structFields(call.Value)
	if err != nil {
		return ReserveReading{}, err
	}
	cfg, err := top.structField("config")
	if err != nil {
		return ReserveReading{}, err
	}
	data, err := top.structField("data")
	if err != nil {
		return ReserveReading{}, err
	}
	decimals, err := cfg.u32("decimals")
	if err != nil {
		return ReserveReading{}, err
	}
	bSupply, err := data.i128("b_supply")
	if err != nil {
		return ReserveReading{}, err
	}
	bRate, err := data.i128("b_rate")
	if err != nil {
		return ReserveReading{}, err
	}
	dSupply, err := data.i128("d_supply")
	if err != nil {
		return ReserveReading{}, err
	}
	dRate, err := data.i128("d_rate")
	if err != nil {
		return ReserveReading{}, err
	}

	res := ReserveReading{
		Asset: asset, Decimals: decimals,
		Supplied: suppliedTokens(bSupply, bRate, decimals), Borrowed: borrowedTokens(dSupply, dRate, decimals),
		BSupply: bSupply.String(), BRate: bRate.String(), DSupply: dSupply.String(), DRate: dRate.String(),
		LedgerSeq: call.LedgerSeq,
	}
	if v, err := cfg.u32("index"); err == nil {
		res.Index = &v
	}
	if v, err := cfg.u32("c_factor"); err == nil {
		res.CFactor = &v
	}
	if v, err := cfg.u32("l_factor"); err == nil {
		res.LFactor = &v
	}
	if v, err := cfg.boolean("enabled"); err == nil {
		res.Enabled = &v
	}
	if v, err := cfg.i128("supply_cap"); err == nil {
		c := decimal.NewFromBigInt(v, -int32(decimals))
		res.SupplyCap = &c
	}
	return res, nil
}

// suppliedTokens is floor(b_supply * b_rate / 1e12) in the token's smallest unit, written
// as whole tokens. Down, because that is to_asset_from_b_token in the pool contract
// (fixed_mul_floor), and a figure that rounded up would claim a unit nobody can withdraw.
func suppliedTokens(bSupply, bRate *big.Int, decimals uint32) decimal.Decimal {
	n := new(big.Int).Mul(bSupply, bRate)
	n.Quo(n, rateScalar) // Quo truncates toward zero, which is floor for the non negative values a reserve holds.
	return decimal.NewFromBigInt(n, -int32(decimals))
}

// borrowedTokens is ceil(d_supply * d_rate / 1e12), written as whole tokens. UP, because
// that is to_asset_from_d_token (fixed_mul_ceil): a debt is rounded in the pool's favour.
// This function rounded down too until the Blend web app disagreed by one smallest unit
// on two borrowed amounts on 24 November 2026, which the Stellar CLI comparison could not
// show because it compares the raw integers and not the converted amounts.
func borrowedTokens(dSupply, dRate *big.Int, decimals uint32) decimal.Decimal {
	n := new(big.Int).Mul(dSupply, dRate)
	q, rem := new(big.Int).QuoRem(n, rateScalar, new(big.Int))
	if rem.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return decimal.NewFromBigInt(q, -int32(decimals))
}
