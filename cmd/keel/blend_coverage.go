// `keel blend -coverage`: which Blend reserves are assets Keel monitors.
//
// It answers one question before any exposure endpoint is written: of the reserves
// the pools hold, how many can be placed next to Keel's depth figures at all? A
// reserve whose asset Keel does not monitor has no depth figure to sit beside, and
// the Exposure Map has to say that rather than leave a blank.
//
// It reads the census file (reserves as of 4 November 2026) and the public Keel API
// (the monitored assets), derives each monitored asset's contract address, and
// matches on the address. It needs no database and no RPC. It is a report, not a
// store: nothing it prints is written anywhere.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/Keel-Official/keel-backend/internal/blend"
)

// seedReserve is one reserve row of the census file.
type seedReserve struct {
	Pool     string `json:"pool"`
	Asset    string `json:"asset"`
	Symbol   string `json:"symbol"`
	Supplied string `json:"supplied"`
	Borrowed string `json:"borrowed"`
}

func loadSeedReserves(path string) ([]seedReserve, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("blend: seed file: %w", err)
	}
	var doc struct {
		Reserves []seedReserve `json:"reserves"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("blend: seed file %s: %w", path, err)
	}
	return doc.Reserves, nil
}

// parseKeelAssets reads the monitored assets out of GET /v1/assets. The asset is
// the BASE of each pair; the quote (USDC) is not a monitored asset in its own right.
func parseKeelAssets(raw []byte) ([]blend.AssetRef, error) {
	var doc struct {
		Items []struct {
			Asset struct {
				Code   string `json:"code"`
				Type   string `json:"type"`
				Issuer string `json:"issuer"`
			} `json:"asset"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("blend: decoding the assets response: %w", err)
	}
	out := make([]blend.AssetRef, 0, len(doc.Items))
	for _, it := range doc.Items {
		switch {
		case it.Asset.Type == "native":
			out = append(out, blend.AssetRef{Native: true})
		case it.Asset.Code != "" && it.Asset.Issuer != "":
			out = append(out, blend.AssetRef{Code: it.Asset.Code, Issuer: it.Asset.Issuer})
		default:
			return nil, fmt.Errorf("blend: an asset has neither native type nor code and issuer: %+v", it.Asset)
		}
	}
	return out, nil
}

func fetchKeelAssets(ctx context.Context, apiBase string) ([]blend.AssetRef, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(apiBase, "/")+"/assets?limit=200", nil)
	if err != nil {
		return nil, err
	}
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("blend: fetching the monitored assets: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("blend: GET %s: HTTP %d", req.URL, res.StatusCode)
	}
	return parseKeelAssets(raw)
}

// coverageLine is what one monitored asset's presence in the pools comes to.
type coverageLine struct {
	Asset         blend.AssetRef
	Contract      string // the reserve address the asset derives to
	Reserves      int    // reserve rows across pools
	WithSupply    int    // of those, rows with supplied > 0
	DistinctPools int
}

// matchCoverage joins the census reserves to the monitored assets. Unmatched holds
// the symbol of every reserve with supply that no monitored asset explains, counted
// per symbol, so the gap is visible and not silently dropped.
func matchCoverage(reserves []seedReserve, idx *blend.AssetIndex) (matched []coverageLine, unmatched map[string]int, total, totalWithSupply int, err error) {
	byAsset := map[string]*coverageLine{}
	pools := map[string]map[string]bool{}
	unmatched = map[string]int{}
	for _, r := range reserves {
		supplied, perr := decimal.NewFromString(r.Supplied)
		if perr != nil {
			return nil, nil, 0, 0, fmt.Errorf("blend: reserve %s of pool %s: supplied %q: %w", r.Asset, r.Pool, r.Supplied, perr)
		}
		has := supplied.IsPositive()
		total++
		if has {
			totalWithSupply++
		}
		ref, ok := idx.Lookup(r.Asset)
		if !ok {
			if has {
				unmatched[r.Symbol]++
			}
			continue
		}
		key := ref.String()
		line := byAsset[key]
		if line == nil {
			line = &coverageLine{Asset: ref, Contract: r.Asset}
			byAsset[key] = line
			pools[key] = map[string]bool{}
		}
		line.Reserves++
		if has {
			line.WithSupply++
		}
		pools[key][r.Pool] = true
	}
	keys := make([]string, 0, len(byAsset))
	for k := range byAsset {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		byAsset[k].DistinctPools = len(pools[k])
		matched = append(matched, *byAsset[k])
	}
	return matched, unmatched, total, totalWithSupply, nil
}

func runBlendCoverage(ctx context.Context, apiBase, seedPath string) error {
	assets, err := fetchKeelAssets(ctx, apiBase)
	if err != nil {
		return err
	}
	idx, err := blend.NewAssetIndex(assets)
	if err != nil {
		return err
	}
	reserves, err := loadSeedReserves(seedPath)
	if err != nil {
		return err
	}
	matched, unmatched, total, withSupply, err := matchCoverage(reserves, idx)
	if err != nil {
		return err
	}

	fmt.Printf("monitored assets: %d (from %s)\n", idx.Len(), apiBase)
	fmt.Printf("census reserves:  %d, of which %d hold supply (from %s)\n", total, withSupply, seedPath)
	fmt.Printf("matched to a monitored asset: %d distinct asset(s)\n", len(matched))
	for _, m := range matched {
		fmt.Printf("  %-70s %d reserve row(s) in %d pool(s), %d with supply\n", m.Asset, m.Reserves, m.DistinctPools, m.WithSupply)
		fmt.Printf("    contract %s\n", m.Contract)
	}
	matchedWithSupply := 0
	for _, m := range matched {
		matchedWithSupply += m.WithSupply
	}
	fmt.Printf("reserve rows with supply that Keel has a depth figure for: %d of %d\n", matchedWithSupply, withSupply)

	syms := make([]string, 0, len(unmatched))
	for s := range unmatched {
		syms = append(syms, s)
	}
	sort.Strings(syms)
	fmt.Printf("reserve rows with supply and NO monitored asset: %d\n", withSupply-matchedWithSupply)
	for _, s := range syms {
		fmt.Printf("  %-12s %d row(s)\n", s, unmatched[s])
	}
	return nil
}
