// `keel blend`: read the Blend v2 lending pools from Soroban RPC and store the raw
// reads, for the Lending Exposure Map (SOW 2, Deliverable 1).
//
// WHAT IT READS. A seed list of pools, the committed census of 4 November 2026
// (docs/evidences/2026-11-04-blend-v2-pool-census/pools.json), plus any pool the
// factory deployed since, found from its `deploy` events. Soroban RPC keeps events
// for about seven days, so discovery is incremental: run this at least weekly and
// no pool can slip between the census and the next run. Every pool is read whatever
// its status, because the exposure lives in pools that are on-ice or frozen, not
// only in active ones (docs/funding/sow-2-statement-01-blend-v2-pool-count.md).
//
// WHAT IT DOES NOT DO, each of them deliberate. It computes no exposure figure and
// compares nothing with Keel's depth: that rule is a methodology decision that is
// still open. It does not classify the oracle, only records its address. It never
// signs or submits: every call is a simulation.
//
// A pool that fails to read is counted and reported, and the pass goes on. One
// pool's RPC error must not hide the other eleven, and the count in the run row is
// what makes the failure visible afterwards.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"

	"github.com/Keel-Official/keel-backend/internal/blend"
	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

const defaultBlendSeed = "docs/evidences/2026-11-04-blend-v2-pool-census/pools.json"

// requiredBlendMigration is the file a database must have applied before this
// command writes to it.
const requiredBlendMigration = "0012_blend_pool_readings.sql"

func runBlend(args []string) error {
	fs := flag.NewFlagSet("blend", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	dsn := fs.String("dsn", envOr(envDSN, store.DefaultDSN), "Postgres DSN, or set KEEL_DSN")
	rpcURL := fs.String("rpc", envOr(envSorobanRPC, blend.DefaultRPC), "Soroban RPC endpoint, or set KEEL_SOROBAN_RPC")
	seed := fs.String("seed", defaultBlendSeed, "the census file listing the known pools")
	factory := fs.String("factory", blend.BlendV2Factory, "the Blend pool factory to discover new pools from")
	noDiscover := fs.Bool("no-discover", false, "read only the seed pools, do not look for new deployments")
	dryRun := fs.Bool("dry-run", false, "read and print, store nothing and open no database")
	timeout := fs.Duration("timeout", 10*time.Minute, "bound for the whole pass")
	coverage := fs.Bool("coverage", false, "report which census reserves are assets Keel monitors, then exit; no RPC and no database")
	apiBase := fs.String("api", "https://api.keels.app/v1", "with -coverage, the Keel API the monitored assets are read from")
	oracles := fs.Bool("oracles", false, "also follow each reserve to the oracle that prices it; report only, implies -dry-run")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, `keel blend - read the Blend v2 lending pools from Soroban RPC

  keel blend                 read every known pool and store the readings
  keel blend -dry-run        read and print only, no database
  keel blend -no-discover    skip the search for newly deployed pools
  keel blend -coverage       which reserves are assets Keel monitors (report only)
  keel blend -oracles        which oracle prices each reserve, no classification (report only)

Needs no API key. Every call is a simulation; nothing is ever signed or sent.
Run it at least once a week: new pools are found from factory events, and the RPC
keeps events for about seven days.

`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *oracles {
		// Resolving oracles stores nothing: the class is not decided, so there is
		// nothing yet that belongs in a table.
		*dryRun = true
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *coverage {
		return runBlendCoverage(ctx, *apiBase, *seed)
	}

	client := blend.NewClient(*rpcURL)

	pools, err := loadSeedPools(*seed)
	if err != nil {
		return err
	}
	fmt.Printf("seed: %d pool(s) from %s\n", len(pools), *seed)

	if !*noDiscover {
		found, err := client.DeployedPools(ctx, *factory)
		if err != nil {
			// Discovery failing must not stop the known pools being read; it is
			// reported and the pass continues on the seed.
			fmt.Fprintf(os.Stderr, "discover: %v (continuing with the seed list)\n", err)
		} else {
			fresh := blend.NewPools(found, pools)
			for _, d := range fresh {
				fmt.Printf("discover: NEW pool %s deployed at ledger %d\n", d.Pool, d.LedgerSeq)
				pools = append(pools, d.Pool)
			}
			fmt.Printf("discover: %d deploy event(s) in the RPC window, %d new\n", len(found), len(fresh))
		}
	}
	sort.Strings(pools)

	var (
		s     *store.Store
		runID *int64
		start = time.Now().UTC()
	)
	if !*dryRun {
		s, err = openStore(ctx, *dsn)
		if err != nil {
			return err
		}
		defer func() { _ = s.Close() }()
		if err := requireMigration(ctx, s); err != nil {
			return err
		}
		id, err := s.StartRun(ctx, store.RunBlend, start)
		if err != nil {
			return err
		}
		runID = &id
	}

	reader := &blend.Reader{RPC: client, MethodologyVersion: domain.MethodologyVersion}
	resolver := blend.NewOracleResolver(client, domain.MethodologyVersion)
	ok, failed, inconsistent := 0, 0, 0
	for _, pool := range pools {
		reading, err := reader.ReadPool(ctx, pool)
		if err != nil {
			failed++
			fmt.Printf("FAIL  %s: %v\n", pool, err)
			continue
		}
		if !reading.Consistent {
			inconsistent++
		}
		line := fmt.Sprintf("%-6s %s status=%s reserves=%d ledger=%d consistent=%t",
			"read", pool, reading.StatusLabel, len(reading.Reserves), reading.LedgerSeq, reading.Consistent)
		if s == nil {
			fmt.Println(line)
			// A dry run is how a person looks at the figures, so it shows them. Each
			// reserve is on its own line, in the order the contract listed them.
			for _, v := range reading.Reserves {
				fmt.Printf("         reserve %s supplied=%s borrowed=%s ledger=%d b_supply=%s b_rate=%s d_supply=%s d_rate=%s\n",
					v.Asset, v.Supplied, v.Borrowed, v.LedgerSeq, v.BSupply, v.BRate, v.DSupply, v.DRate)
				fmt.Printf("                 config %s\n", formatReserveConfig(v))
			}
			if *oracles {
				fmt.Printf("         oracle %s\n", reading.Oracle)
				resolved, err := resolver.ResolvePool(ctx, reading)
				if err != nil {
					failed++
					fmt.Printf("FAIL  %s: oracles: %v\n", pool, err)
					continue
				}
				for _, o := range resolved {
					fmt.Println("         " + formatOracleResolution(o))
				}
			}
			ok++
			continue
		}
		id, inserted, err := s.SaveBlendPoolReading(ctx, toStoreReading(reading, time.Now().UTC(), runID))
		if err != nil {
			failed++
			fmt.Printf("FAIL  %s: %v\n", pool, err)
			continue
		}
		ok++
		fmt.Printf("%s -> %s id=%d\n", line, map[bool]string{true: "stored", false: "already stored at this ledger"}[inserted], id)
	}

	note := fmt.Sprintf("%d pool(s) read, %d failed, %d on an inconsistent ledger; rpc %s", ok, failed, inconsistent, *rpcURL)
	if s != nil && runID != nil {
		if err := s.FinishRun(ctx, *runID, time.Now().UTC(), ok, failed, note); err != nil {
			return fmt.Errorf("blend: %w", err)
		}
	}
	fmt.Println("pass:", note)
	if failed > 0 {
		return fmt.Errorf("%d of %d pool(s) failed to read", failed, len(pools))
	}
	return nil
}

// requireMigration refuses to write against a schema that predates the tables, so
// the failure is one sentence rather than a missing relation halfway through.
func requireMigration(ctx context.Context, s *store.Store) error {
	applied, err := s.SchemaVersion(ctx)
	if err != nil {
		return fmt.Errorf("blend: reading schema_migrations: %w\n  hint: run make migrate", err)
	}
	for _, f := range applied {
		if f == requiredBlendMigration {
			return nil
		}
	}
	return fmt.Errorf("blend: migration %s is not applied; run make migrate", requiredBlendMigration)
}

// loadSeedPools reads the pool addresses out of the census file. Only the
// top level `pools` array is read: the file's `reserves` entries also carry a
// `pool` key and are not a list of pools.
func loadSeedPools(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("blend: seed file: %w\n  hint: run from the repository root, or pass -seed", err)
	}
	var doc struct {
		Pools []struct {
			Pool string `json:"pool"`
		} `json:"pools"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("blend: seed file %s: %w", path, err)
	}
	if len(doc.Pools) == 0 {
		return nil, errors.New("blend: seed file lists no pools")
	}
	seen := make(map[string]bool, len(doc.Pools))
	out := make([]string, 0, len(doc.Pools))
	for _, p := range doc.Pools {
		if p.Pool == "" || seen[p.Pool] {
			continue
		}
		seen[p.Pool] = true
		out = append(out, p.Pool)
	}
	return out, nil
}

// toStoreReading maps what internal/blend read onto what internal/store keeps.
// It changes no number: every figure is copied, and the optional fields stay nil
// when the contract did not return them.
func toStoreReading(r blend.PoolReading, fetchedAt time.Time, runID *int64) store.BlendPoolReading {
	out := store.BlendPoolReading{
		RunID: runID, FetchedAt: fetchedAt, MethodologyVersion: r.MethodologyVersion,
		Pool: r.Pool, LedgerSeq: int64(r.LedgerSeq), LedgerConsistent: r.Consistent,
		Status: int(r.Status), StatusLabel: r.StatusLabel, Oracle: r.Oracle,
		Reserves: make([]store.BlendReserve, 0, len(r.Reserves)),
	}
	for _, v := range r.Reserves {
		res := store.BlendReserve{
			Asset: v.Asset, Decimals: int(v.Decimals), Supplied: v.Supplied, Borrowed: v.Borrowed,
			BSupplyRaw: v.BSupply, BRateRaw: v.BRate, DSupplyRaw: v.DSupply, DRateRaw: v.DRate,
			Enabled: v.Enabled, SupplyCap: v.SupplyCap, LedgerSeq: int64(v.LedgerSeq),
		}
		res.ReserveIndex = intPtr(v.Index)
		res.CFactor = intPtr(v.CFactor)
		res.LFactor = intPtr(v.LFactor)
		out.Reserves = append(out.Reserves, res)
	}
	return out
}

func intPtr(v *uint32) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

// formatOracleResolution is one line for a report. It states what the chain returned
// and classifies nothing: no field of it says SDEX, external feed or NAV.
func formatOracleResolution(o blend.OracleResolution) string {
	if o.Status != blend.OracleResolved {
		return fmt.Sprintf("resolve %s %s (%s)", o.Reserve, o.Status, o.Detail)
	}
	idx, dev := "?", "?"
	if o.OracleIndex != nil {
		idx = fmt.Sprint(*o.OracleIndex)
	}
	if o.MaxDev != nil {
		dev = fmt.Sprint(*o.MaxDev)
	}
	base := o.LeafBase
	if base == "" {
		base = "unreadable"
	}
	asked := o.LeafAsset
	if asked == "" {
		asked = "unreadable"
	}
	return fmt.Sprintf("resolve %s %s underlying=%s asked_as=%s index=%s max_dev=%s leaf_base=%s ledger=%d",
		o.Reserve, o.Status, o.Underlying, asked, idx, dev, base, o.LedgerSeq)
}

// formatReserveConfig prints the configuration a reserve returned, with an absent field
// shown as "absent" and never as zero: the contract not returning a field is not the
// same as it returning 0.
func formatReserveConfig(v blend.ReserveReading) string {
	u := func(p *uint32) string {
		if p == nil {
			return "absent"
		}
		return fmt.Sprint(*p)
	}
	enabled := "absent"
	if v.Enabled != nil {
		enabled = fmt.Sprint(*v.Enabled)
	}
	supplyCap := "absent"
	if v.SupplyCap != nil {
		supplyCap = v.SupplyCap.String()
	}
	return fmt.Sprintf("index=%s c_factor=%s l_factor=%s enabled=%s supply_cap=%s", u(v.Index), u(v.CFactor), u(v.LFactor), enabled, supplyCap)
}
