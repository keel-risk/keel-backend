package blend

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// OracleStatus says how far a reserve's oracle could be followed.
type OracleStatus string

const (
	// OracleResolved means the pool's oracle is an aggregator, it configures the reserve,
	// and the oracle that actually prices it is known.
	OracleResolved OracleStatus = "resolved"
	// OracleNotAggregator means the pool's oracle does not expose `oracles()` and
	// `asset_configs()`, so what it wraps cannot be read through its interface.
	OracleNotAggregator OracleStatus = "not-aggregator"
	// OracleBaseAsset means the reserve is the aggregator's own base asset, which is what
	// every other price is quoted against and so has no entry in asset_configs().
	// It is reported apart so that the base asset is not mistaken for a gap.
	OracleBaseAsset OracleStatus = "base-asset"
	// OracleAssetNotConfigured means the aggregator has no configuration for the reserve.
	OracleAssetNotConfigured OracleStatus = "asset-not-configured"
	// OracleIndexUnknown means the reserve's configuration names an oracle index the
	// aggregator does not list.
	OracleIndexUnknown OracleStatus = "index-unknown"
)

// OracleResolution is what can be read on chain about the oracle behind one reserve.
//
// IT CLASSIFIES NOTHING. Whether the underlying oracle is an SDEX derived feed, an
// external feed or a NAV is a methodology decision that has not been made, and an
// address is the input that decision will need, not the decision. Every field here is
// something a contract returned.
type OracleResolution struct {
	Reserve string       `json:"reserve"` // the reserve's contract address
	Oracle  string       `json:"oracle"`  // the oracle the pool is configured with
	Status  OracleStatus `json:"status"`

	// Set only when Status is OracleResolved.
	Underlying  string  `json:"underlying,omitempty"`
	OracleIndex *uint32 `json:"oracleIndex,omitempty"`
	MaxDev      *uint32 `json:"maxDev,omitempty"`
	// LeafAsset is the asset the underlying oracle is ASKED for, which is not always the
	// reserve: an aggregator can translate an asset contract address into a symbol, so
	// the same XLM reserve is asked of one oracle as "Stellar:C..." and of another as
	// "Other:XLM". It is the aggregator's own configuration, as returned.
	LeafAsset string `json:"leafAsset,omitempty"`
	// LeafBase is what the underlying oracle says it quotes against, for example
	// "Stellar:C..." (an asset contract) or "Other:USD". Empty when it cannot be read.
	LeafBase string `json:"leafBase,omitempty"`

	// Detail is one sentence on why the status is not Resolved.
	Detail string `json:"detail,omitempty"`

	// LedgerSeq is the ledger of the `asset_configs()` read (or of the failed read).
	LedgerSeq          uint32 `json:"ledgerSeq"`
	MethodologyVersion string `json:"methodologyVersion"`
}

type assetConfig struct {
	index  uint32
	maxDev uint32
	asked  string // the asset the underlying oracle is asked for, as "Stellar:C..." or "Other:XLM"
}

type aggregator struct {
	isAggregator bool
	detail       string
	base         string // "Stellar:C..." or "Other:USD"; empty when base() cannot be read
	ledger       uint32
	leaves       map[uint32]string
	assets       map[string]assetConfig
}

// OracleResolver follows a pool's oracle to the oracle that prices a reserve.
// It caches each oracle it has read, so a pool's reserves cost one read of the
// aggregator and not one per reserve.
type OracleResolver struct {
	RPC                Invoker
	MethodologyVersion string

	cache    map[string]*aggregator
	leafBase map[string]string
}

// NewOracleResolver returns a resolver over the given RPC client.
func NewOracleResolver(rpc Invoker, methodologyVersion string) *OracleResolver {
	return &OracleResolver{
		RPC: rpc, MethodologyVersion: methodologyVersion,
		cache: map[string]*aggregator{}, leafBase: map[string]string{},
	}
}

// Resolve follows the chain for one reserve:
//
//	pool oracle, then asset_configs()[reserve].oracle_index, then oracles()[index].address
//
// An oracle that is not an aggregator, a reserve it does not configure, and an index
// it does not list are results (a Status), not errors: they are what the chain says.
// An error is a failure to read, which a caller may retry.
func (r *OracleResolver) Resolve(ctx context.Context, oracle, reserve string) (OracleResolution, error) {
	out := OracleResolution{Reserve: reserve, Oracle: oracle, MethodologyVersion: r.MethodologyVersion}
	agg, err := r.load(ctx, oracle)
	if err != nil {
		return OracleResolution{}, err
	}
	out.LedgerSeq = agg.ledger
	if !agg.isAggregator {
		out.Status, out.Detail = OracleNotAggregator, agg.detail
		return out, nil
	}
	if agg.base == "Stellar:"+reserve {
		out.Status = OracleBaseAsset
		out.Detail = "the reserve is the aggregator's base asset, so it has no entry in asset_configs()"
		return out, nil
	}
	cfg, ok := agg.assets["Stellar:"+reserve]
	if !ok {
		out.Status = OracleAssetNotConfigured
		out.Detail = "the aggregator's asset_configs() has no entry for this reserve"
		return out, nil
	}
	leaf, ok := agg.leaves[cfg.index]
	if !ok {
		out.Status = OracleIndexUnknown
		out.Detail = fmt.Sprintf("asset_configs() names oracle index %d, which oracles() does not list", cfg.index)
		return out, nil
	}
	idx, dev := cfg.index, cfg.maxDev
	out.Status, out.Underlying, out.OracleIndex, out.MaxDev = OracleResolved, leaf, &idx, &dev
	out.LeafAsset = cfg.asked
	base, err := r.baseOf(ctx, leaf)
	if err != nil {
		return OracleResolution{}, err
	}
	out.LeafBase = base
	return out, nil
}

// ResolvePool resolves every reserve of a reading, in the order the pool listed them.
func (r *OracleResolver) ResolvePool(ctx context.Context, reading PoolReading) ([]OracleResolution, error) {
	out := make([]OracleResolution, 0, len(reading.Reserves))
	for _, v := range reading.Reserves {
		res, err := r.Resolve(ctx, reading.Oracle, v.Asset)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}

func (r *OracleResolver) load(ctx context.Context, oracle string) (*aggregator, error) {
	if a, ok := r.cache[oracle]; ok {
		return a, nil
	}
	a := &aggregator{}
	oracles, err := r.RPC.Invoke(ctx, oracle, "oracles")
	if err != nil {
		if missing(err) {
			a.detail = "the oracle does not expose oracles(), so what it wraps is not readable through its interface"
			r.cache[oracle] = a
			return a, nil
		}
		return nil, err
	}
	configs, err := r.RPC.Invoke(ctx, oracle, "asset_configs")
	if err != nil {
		if missing(err) {
			a.detail = "the oracle exposes oracles() but not asset_configs(), so which oracle prices an asset is not readable"
			r.cache[oracle] = a
			return a, nil
		}
		return nil, err
	}
	if a.leaves, err = decodeOracleList(oracles.Value); err != nil {
		return nil, fmt.Errorf("blend: %s oracles(): %w", oracle, err)
	}
	if a.assets, err = decodeAssetConfigs(configs.Value); err != nil {
		return nil, fmt.Errorf("blend: %s asset_configs(): %w", oracle, err)
	}
	a.isAggregator, a.ledger = true, configs.LedgerSeq
	// The base is read last and its absence is not an error: an aggregator that
	// cannot say what it quotes against still resolves every asset it configures.
	if base, err := r.RPC.Invoke(ctx, oracle, "base"); err != nil {
		if !missing(err) {
			return nil, err
		}
	} else if a.base, err = oracleAssetKey(base.Value); err != nil {
		return nil, fmt.Errorf("blend: %s base(): %w", oracle, err)
	}
	r.cache[oracle] = a
	return a, nil
}

// baseOf reads what an underlying oracle quotes against. A leaf that cannot be asked
// is not an error: the address is still the result, and the base is a convenience.
func (r *OracleResolver) baseOf(ctx context.Context, leaf string) (string, error) {
	if b, ok := r.leafBase[leaf]; ok {
		return b, nil
	}
	call, err := r.RPC.Invoke(ctx, leaf, "base")
	if err != nil {
		if missing(err) {
			r.leafBase[leaf] = ""
			return "", nil
		}
		return "", err
	}
	b, err := oracleAssetKey(call.Value)
	if err != nil {
		return "", fmt.Errorf("blend: %s base(): %w", leaf, err)
	}
	r.leafBase[leaf] = b
	return b, nil
}

// missing reports whether a simulation failed because the contract has no such
// function. The RPC says `HostError: Error(WasmVm, MissingValue)` for it, observed on
// mainnet on 24 November 2026 against two oracles whose interface has no `oracles`.
func missing(err error) bool {
	var se *SimulationError
	return errors.As(err, &se) && strings.Contains(se.Message, "WasmVm, MissingValue")
}

// oracleAssetKey renders the oracle's Asset enum, `Stellar(Address)` or
// `Other(Symbol)`, as "Stellar:C..." or "Other:USD". The enum is serialized as a
// vector of a symbol tag and a payload.
func oracleAssetKey(v xdr.ScVal) (string, error) {
	if v.Type != xdr.ScValTypeScvVec || v.Vec == nil || *v.Vec == nil {
		return "", fmt.Errorf("expected an asset enum, got %s", v.Type)
	}
	items := **v.Vec
	if len(items) != 2 || items[0].Type != xdr.ScValTypeScvSymbol || items[0].Sym == nil {
		return "", fmt.Errorf("an asset enum is a tag and a payload, got %d item(s)", len(items))
	}
	switch tag := string(*items[0].Sym); tag {
	case "Stellar":
		a, err := addressString(items[1])
		if err != nil {
			return "", err
		}
		return "Stellar:" + a, nil
	case "Other":
		if items[1].Type != xdr.ScValTypeScvSymbol || items[1].Sym == nil {
			return "", fmt.Errorf("the Other asset payload is %s, not a symbol", items[1].Type)
		}
		return "Other:" + string(*items[1].Sym), nil
	default:
		return "", fmt.Errorf("unknown asset tag %q", tag)
	}
}

// decodeOracleList reads `oracles()`: a vector of {address, decimals, index, resolution}.
// It is keyed by the `index` field and not by position, because asset_configs() refers
// to the field.
func decodeOracleList(v xdr.ScVal) (map[uint32]string, error) {
	if v.Type != xdr.ScValTypeScvVec || v.Vec == nil || *v.Vec == nil {
		return nil, fmt.Errorf("expected a vector, got %s", v.Type)
	}
	out := map[uint32]string{}
	for i, it := range **v.Vec {
		f, err := structFields(it)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		addr, err := f.address("address")
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		idx, err := f.u32("index")
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		if prev, dup := out[idx]; dup {
			return nil, fmt.Errorf("oracle index %d is listed twice (%s and %s)", idx, prev, addr)
		}
		out[idx] = addr
	}
	return out, nil
}

// decodeAssetConfigs reads `asset_configs()`: a map from an Asset enum, the asset as the
// pool names it, to {asset, max_dev, oracle_index}, where `asset` is the asset as the
// underlying oracle is asked for it.
func decodeAssetConfigs(v xdr.ScVal) (map[string]assetConfig, error) {
	if v.Type != xdr.ScValTypeScvMap || v.Map == nil || *v.Map == nil {
		return nil, fmt.Errorf("expected a map, got %s", v.Type)
	}
	out := map[string]assetConfig{}
	for i, e := range **v.Map {
		key, err := oracleAssetKey(e.Key)
		if err != nil {
			return nil, fmt.Errorf("entry %d key: %w", i, err)
		}
		f, err := structFields(e.Val)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		idx, err := f.u32("oracle_index")
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		dev, err := f.u32("max_dev")
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		askedVal, err := f.get("asset")
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		asked, err := oracleAssetKey(askedVal)
		if err != nil {
			return nil, fmt.Errorf("entry %d asset: %w", i, err)
		}
		out[key] = assetConfig{index: idx, maxDev: dev, asked: asked}
	}
	return out, nil
}
