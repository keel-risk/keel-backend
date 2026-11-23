package blend

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// BlendV2Factory is the Blend v2 pool factory on mainnet, from
// blend-capital/blend-utils mainnet.contracts.json (key poolFactoryV2), the same
// address the 4 November 2026 census used.
const BlendV2Factory = "CDSYOAVXFY7SM5S64IZPPPYB4GVGGLMQVFREPSQQEZVIWXX5R23G4QSU"

// Deployment is one pool the factory announced.
type Deployment struct {
	Pool      string `json:"pool"`
	LedgerSeq uint32 `json:"ledgerSeq"`
	EventID   string `json:"eventId"`
}

type healthResult struct {
	OldestLedger json.Number `json:"oldestLedger"`
	LatestLedger json.Number `json:"latestLedger"`
}

// Retention reports the oldest and latest ledgers the RPC still serves events for.
func (c *Client) Retention(ctx context.Context) (oldest, latest uint32, err error) {
	var h healthResult
	if err := c.call(ctx, "getHealth", nil, &h); err != nil {
		return 0, 0, err
	}
	o, err := strconv.ParseUint(h.OldestLedger.String(), 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("blend: getHealth oldestLedger %q: %w", h.OldestLedger, err)
	}
	l, err := strconv.ParseUint(h.LatestLedger.String(), 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("blend: getHealth latestLedger %q: %w", h.LatestLedger, err)
	}
	return uint32(o), uint32(l), nil
}

type eventsResult struct {
	Events []struct {
		ID     string   `json:"id"`
		Ledger uint32   `json:"ledger"`
		Topic  []string `json:"topic"`
		Value  string   `json:"value"`
	} `json:"events"`
	Cursor string `json:"cursor"`
}

// DeployedPools lists every `deploy` event the factory emitted inside the RPC's
// retention window, oldest first.
//
// THIS IS INCREMENTAL DISCOVERY AND NOT A CENSUS. Soroban RPC keeps events for
// about seven days, so a pool deployed earlier than that is invisible here. The
// complete list is the committed census (docs/evidences/2026-11-04-blend-v2-pool-census/pools.json);
// this function finds what was deployed since, and a caller that runs it more
// often than once a week cannot miss one.
func (c *Client) DeployedPools(ctx context.Context, factory string) ([]Deployment, error) {
	oldest, _, err := c.Retention(ctx)
	if err != nil {
		return nil, err
	}
	topic, err := xdr.MarshalBase64(deploySymbol())
	if err != nil {
		return nil, err
	}
	filters := []map[string]interface{}{{
		"type": "contract", "contractIds": []string{factory}, "topics": [][]string{{topic}},
	}}

	const page = 200
	var out []Deployment
	cursor := ""
	for {
		params := map[string]interface{}{"filters": filters}
		if cursor == "" {
			params["startLedger"] = oldest
			params["pagination"] = map[string]interface{}{"limit": page}
		} else {
			params["pagination"] = map[string]interface{}{"cursor": cursor, "limit": page}
		}
		var res eventsResult
		if err := c.call(ctx, "getEvents", params, &res); err != nil {
			return nil, err
		}
		for _, e := range res.Events {
			var v xdr.ScVal
			if err := xdr.SafeUnmarshalBase64(e.Value, &v); err != nil {
				return nil, fmt.Errorf("blend: event %s value: %w", e.ID, err)
			}
			pool, err := addressString(v)
			if err != nil {
				return nil, fmt.Errorf("blend: event %s: %w", e.ID, err)
			}
			out = append(out, Deployment{Pool: pool, LedgerSeq: e.Ledger, EventID: e.ID})
		}
		if len(res.Events) < page {
			break
		}
		cursor = res.Cursor
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LedgerSeq < out[j].LedgerSeq })
	return out, nil
}

// NewPools returns the deployments whose pool is not in known, in order.
func NewPools(found []Deployment, known []string) []Deployment {
	seen := make(map[string]bool, len(known))
	for _, k := range known {
		seen[k] = true
	}
	var fresh []Deployment
	for _, d := range found {
		if !seen[d.Pool] {
			fresh = append(fresh, d)
			seen[d.Pool] = true
		}
	}
	return fresh
}

func deploySymbol() xdr.ScVal {
	sym := xdr.ScSymbol("deploy")
	v, err := xdr.NewScVal(xdr.ScValTypeScvSymbol, sym)
	if err != nil {
		panic(fmt.Sprintf("blend: building the deploy topic: %v", err))
	}
	return v
}
