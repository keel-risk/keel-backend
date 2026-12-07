// Command delivery-replay demonstrates, transition by transition, that the API delivers
// recorded band transitions within DEC-031's 900 seconds, for SOW 2 Deliverable 3:
// "every band transition observed during the sprint delivered within the 900-second
// staleness target, or ... delivery demonstrated with transitions replayed from recorded
// history".
//
//	go run ./scripts/delivery-replay -in transitions.csv -out DIR
//
// WHAT IS REAL AND WHAT IS REPLAYED. Delivery is emittedAt − ledgerClosedAt of the later
// reading (DEC-031 point 4). It has two parts: how long the scanner took to store the
// reading (computedAt − ledgerClosedAt), and how long the API took to emit it once stored.
// The first part is taken from history: each transition is stored, in replay, exactly
// that long after its (shifted) ledger close. The second part is the real thing: the
// server is internal/api as `keel serve` runs it, with its hub, its 15 second poll, its
// SSE handler and its emittedAt stamp, on a loopback port, read by a real SSE client.
// Only the store is replaced, by an in-memory Reader that returns a transition once its
// storage time has passed, as store.Transitions would once the row exists.
//
// WHY THE TIMES ARE SHIFTED. The hub reads a 24 hour lookback from now, so a reading of
// 21 November cannot be emitted today as it was. Every transition is moved to the present
// by one offset applied to both its readings, so the gap between them and the storage
// delay are kept exactly; only the calendar moves. Transitions are spaced -spacing apart
// in their recorded order, so a poll emits a handful as in production and not the whole
// sprint in one burst, which would overflow the stream's 64 event buffer and test
// something production never sees.
//
// THE INPUT is the export in scripts/delivery-replay/README.md: the transitions
// store.Transitions returns, one CSV row each. Nothing here recomputes a transition.
//
// Writes, under -out: replay.csv (one row per transition), summary.json and REPORT.md.
// Exits 1 if any transition was not delivered within 900 s, so a failing run cannot be
// mistaken for evidence.
package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Keel-Official/keel-backend/internal/api"
	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

const target = 900 * time.Second

// secs writes a duration as seconds with three decimals, in integer arithmetic: the
// repository forbids float types everywhere (internal/domain/arch_test.go), and a
// millisecond is finer than anything this measures.
func secs(d time.Duration) string {
	sign := ""
	if d < 0 {
		sign, d = "-", -d
	}
	ms := d.Milliseconds()
	return fmt.Sprintf("%s%d.%03d", sign, ms/1000, ms%1000)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "delivery-replay:", err)
		os.Exit(2)
	}
}

// ---------------------------------------------------------------- input

// columns is the export's header, in order.
var columns = []string{
	"code", "issuer", "type", "quote_code", "quote_issuer", "quote_type", "methodology_version",
	"earlier_ledger", "earlier_closed", "earlier_computed", "earlier_band",
	"later_ledger", "later_closed", "later_computed", "later_band", "flags",
}

func readTransitions(path string) ([]store.Transition, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: header: %w", path, err)
	}
	if strings.Join(head, ",") != strings.Join(columns, ",") {
		return nil, fmt.Errorf("%s: header is %v, want %v", path, head, columns)
	}
	var out []store.Transition
	for line := 2; ; line++ {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		t, err := parseRow(rec)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		out = append(out, t)
	}
}

func parseRow(rec []string) (store.Transition, error) {
	var t store.Transition
	var err error
	ts := func(s string) time.Time {
		if err != nil {
			return time.Time{}
		}
		var v time.Time
		v, err = time.Parse(time.RFC3339Nano, s)
		return v.UTC()
	}
	seq := func(s string) uint32 {
		if err != nil {
			return 0
		}
		var v uint32
		_, err = fmt.Sscanf(s, "%d", &v)
		return v
	}
	t.Asset.Base = domain.Asset{Code: rec[0], Issuer: rec[1], Type: domain.AssetType(rec[2])}
	t.Asset.Quote = domain.Asset{Code: rec[3], Issuer: rec[4], Type: domain.AssetType(rec[5])}
	t.Asset.Active = true
	t.MethodologyVersion = rec[6]
	t.DataSource = domain.DataSourceHorizon
	t.Earlier = store.TransitionReading{LedgerSeq: seq(rec[7]), LedgerClosedAt: ts(rec[8]), ComputedAt: ts(rec[9]), Band: domain.Band(rec[10])}
	t.Later = store.TransitionReading{LedgerSeq: seq(rec[11]), LedgerClosedAt: ts(rec[12]), ComputedAt: ts(rec[13]), Band: domain.Band(rec[14])}
	if rec[15] != "" {
		for _, f := range strings.Split(rec[15], ";") {
			t.Flags = append(t.Flags, domain.Flag(f))
		}
	}
	return t, err
}

// ---------------------------------------------------------------- the store

// item is one transition as replayed: shifted to the present, and stored at storedAt.
type item struct {
	orig     store.Transition
	shifted  store.Transition
	storedAt time.Time
	id       string
}

// replayReader is the store as the API sees it during the replay. Only the read the
// stream makes is implemented; the embedded nil Reader makes any
// other call panic, which would mean the replay exercised a path it does not claim to.
type replayReader struct {
	api.Reader
	items []*item
	// latency is how long each Transitions read takes. Production's took 10 to 13 s on
	// 3 December 2026 (GET /v1/feed.atom, which runs the same query), and the hub emits
	// what a poll found only when its read returns, so an instant in-memory read would
	// understate delivery by that much. The rows a read returns are the ones stored when
	// it began, as in a database snapshot.
	latency time.Duration
}

// Transitions answers as store.Transitions does: every stored transition whose later
// reading closed at or after since, oldest first. A transition is stored once its
// storage time has passed, and not before.
func (r *replayReader) Transitions(ctx context.Context, since time.Time, _ string) ([]store.Transition, error) {
	now := time.Now()
	if r.latency > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(r.latency):
		}
	}
	var out []store.Transition
	for _, it := range r.items {
		if !it.storedAt.After(now) && !it.shifted.Later.LedgerClosedAt.Before(since) {
			out = append(out, it.shifted)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Later.LedgerClosedAt.Before(out[j].Later.LedgerClosedAt)
	})
	return out, nil
}

// HorizonSeriesAfter answers that no series holds a reading, so the replay
// publishes transitions only: the collapse kinds are computed from the series in
// the store, and the transitions this replay measures do not need them.
func (r *replayReader) HorizonSeriesAfter(context.Context, string, map[int]uint32) ([]store.SeriesTail, error) {
	return nil, nil
}

// SignalReadings is never reached, because no series holds a reading.
func (r *replayReader) SignalReadings(context.Context, string, []store.SeriesKey) (map[store.SeriesKey]store.SignalReading, error) {
	return map[store.SeriesKey]store.SignalReading{}, nil
}

// ---------------------------------------------------------------- the client

type received struct {
	emittedAt  time.Time
	receivedAt time.Time
}

func listen(ctx context.Context, url string, connected chan<- struct{}, got func(id string, r received)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("stream answered %d", resp.StatusCode)
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var data []string
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == ": connected":
			close(connected)
		case strings.HasPrefix(line, "data: "):
			data = append(data, strings.TrimPrefix(line, "data: "))
		case line == "" && len(data) > 0:
			var ev struct {
				ID        string    `json:"id"`
				EmittedAt time.Time `json:"emittedAt"`
			}
			if err := json.Unmarshal([]byte(strings.Join(data, "\n")), &ev); err != nil {
				return fmt.Errorf("event: %w", err)
			}
			got(ev.ID, received{emittedAt: ev.EmittedAt, receivedAt: time.Now()})
			data = nil
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return sc.Err()
}

// ---------------------------------------------------------------- run

func run() error {
	in := flag.String("in", "", "the transitions export (CSV), see README.md")
	out := flag.String("out", "", "output directory")
	spacing := flag.Duration("spacing", 2*time.Second, "time between consecutive replayed ledger closes")
	maxWait := flag.Duration("max-wait", 20*time.Minute, "how long after the last transition is stored to wait for it")
	from := flag.String("from", "", "RFC 3339; replay only transitions whose recorded later reading closed at or after this")
	until := flag.String("until", "", "RFC 3339; and before this, such as the moment the live delivery log connected")
	latency := flag.Duration("store-latency", 0, "how long each store read takes; set it to production's (see README)")
	flag.Parse()
	if *in == "" || *out == "" {
		flag.Usage()
		return errors.New("-in and -out are required")
	}
	all, err := readTransitions(*in)
	if err != nil {
		return err
	}

	// Only the primary pair of each asset is published (internal/api, signalEvents), so
	// a row of another pair is set aside and counted, never silently missing.
	window := func(s string) (time.Time, error) {
		if s == "" {
			return time.Time{}, nil
		}
		return time.Parse(time.RFC3339, s)
	}
	lo, err := window(*from)
	if err != nil {
		return fmt.Errorf("-from: %w", err)
	}
	hi, err := window(*until)
	if err != nil {
		return fmt.Errorf("-until: %w", err)
	}
	primary := domain.GlobalQuote()
	var rows []store.Transition
	var otherPair int
	for _, t := range all {
		closed := t.Later.LedgerClosedAt
		if closed.Before(lo) || (!hi.IsZero() && !closed.Before(hi)) {
			continue
		}
		if t.Asset.Quote.Equal(primary) {
			rows = append(rows, t)
		} else {
			otherPair++
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Later.LedgerClosedAt.Before(rows[j].Later.LedgerClosedAt) })
	if len(rows) == 0 {
		return errors.New("no transition of a primary pair in the input")
	}

	// The whole schedule is built before the stream opens, so the hub never reads it while
	// it is written. The first close is 20 s out: the hub's first poll, at the stream's
	// opening, seeds what already exists, which is nothing, as a fresh `keel serve` would.
	reader := &replayReader{latency: *latency}
	start := time.Now().UTC()
	t0 := start.Add(20 * time.Second).Truncate(time.Second)
	var lastStored time.Time
	for i, t := range rows {
		closed := t0.Add(time.Duration(i) * *spacing)
		shift := closed.Sub(t.Later.LedgerClosedAt)
		s := t
		s.Earlier.LedgerClosedAt = t.Earlier.LedgerClosedAt.Add(shift)
		s.Earlier.ComputedAt = t.Earlier.ComputedAt.Add(shift)
		s.Later.LedgerClosedAt = closed
		s.Later.ComputedAt = t.Later.ComputedAt.Add(shift)
		stored := s.Later.ComputedAt
		if stored.Before(closed) {
			stored = closed
		}
		if stored.After(lastStored) {
			lastStored = stored
		}
		reader.items = append(reader.items, &item{orig: t, shifted: s, storedAt: stored,
			id: fmt.Sprintf("tag:api.keels.app,2026:%s/%s/%s/%d/transition", t.Asset.Base.String(), s.DataSource, s.MethodologyVersion, s.Later.LedgerSeq)})
	}
	srv, err := api.New(api.Config{Reader: reader, Params: domain.DefaultParams(),
		AllowedOrigins: []string{}, Logf: func(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...) }})
	if err != nil {
		return err
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	var mu sync.Mutex
	got := map[string]received{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	connected := make(chan struct{})
	listenErr := make(chan error, 1)
	go func() {
		listenErr <- listen(ctx, ts.URL+api.BasePath+"/stream?kind=transition", connected, func(id string, r received) {
			mu.Lock()
			got[id] = r
			mu.Unlock()
		})
	}()
	select {
	case <-connected:
	case err := <-listenErr:
		return fmt.Errorf("stream: %v", err)
	case <-time.After(10 * time.Second):
		return errors.New("stream: no `: connected` within 10 s")
	}

	deadline := lastStored.Add(*maxWait)
	fmt.Fprintf(os.Stderr, "replaying %d transition(s) (%d of another pair set aside), first close %s, last stored %s, waiting until %s at most\n",
		len(rows), otherPair, t0.Format(time.RFC3339), lastStored.Format(time.RFC3339), deadline.Format(time.RFC3339))

	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n >= len(reader.items) || time.Now().After(deadline) {
			break
		}
		select {
		case err := <-listenErr:
			return fmt.Errorf("stream ended early: %v", err)
		case <-time.After(2 * time.Second):
		}
	}
	cancel()
	finished := time.Now().UTC()

	return report(*out, *in, reader.items, got, otherPair, *spacing, *maxWait, *latency, start, finished)
}

// ---------------------------------------------------------------- report

func report(dir, in string, items []*item, got map[string]received, otherPair int,
	spacing, maxWait, latencyUsed time.Duration, start, finished time.Time) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, "replay.csv"))
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"asset", "earlier_band", "later_band", "later_ledger", "recorded_closed", "recorded_computed",
		"storage_delay_s", "replay_closed", "replay_emitted", "delivery_s", "within_900s", "id"})

	var within, late, missing int
	var deliveries []time.Duration
	var over []string
	for _, it := range items {
		storage := it.orig.Later.ComputedAt.Sub(it.orig.Later.LedgerClosedAt)
		r, ok := got[it.id]
		emitted, delivery, in900 := "", "", "false"
		if ok {
			d := r.emittedAt.Sub(it.shifted.Later.LedgerClosedAt)
			deliveries = append(deliveries, d)
			emitted = r.emittedAt.Format(time.RFC3339Nano)
			delivery = secs(d)
			if d <= target {
				within++
				in900 = "true"
			} else {
				late++
				over = append(over, fmt.Sprintf("%s %s s", it.id, secs(d)))
			}
		} else {
			missing++
			over = append(over, it.id+" not emitted within the wait")
		}
		_ = w.Write([]string{it.orig.Asset.Base.String(), string(it.orig.Earlier.Band), string(it.orig.Later.Band),
			fmt.Sprint(it.orig.Later.LedgerSeq), it.orig.Later.LedgerClosedAt.Format(time.RFC3339Nano),
			it.orig.Later.ComputedAt.Format(time.RFC3339Nano), secs(storage),
			it.shifted.Later.LedgerClosedAt.Format(time.RFC3339), emitted, delivery, in900, it.id})
	}
	w.Flush()
	if err := f.Close(); err != nil {
		return err
	}
	if err := w.Error(); err != nil {
		return err
	}

	sort.Slice(deliveries, func(i, j int) bool { return deliveries[i] < deliveries[j] })
	// pct is the nearest-rank percentile, p in whole percent, as a string of seconds.
	pct := func(p int) any {
		if len(deliveries) == 0 {
			return nil
		}
		return secs(deliveries[p*(len(deliveries)-1)/100])
	}
	commit, _ := exec.Command("git", "rev-parse", "HEAD").Output()
	sum := map[string]any{
		"input":                 in,
		"transitions":           len(items),
		"otherPairSetAside":     otherPair,
		"deliveredWithin900s":   within,
		"deliveredLate":         late,
		"notEmittedWithinWait":  missing,
		"medianDeliverySeconds": pct(50),
		"p95DeliverySeconds":    pct(95),
		"maxDeliverySeconds":    pct(100),
		"overTarget":            over,
		"spacing":               spacing.String(),
		"maxWait":               maxWait.String(),
		"storeLatency":          latencyUsed.String(),
		"startedAt":             start.Format(time.RFC3339),
		"finishedAt":            finished.Format(time.RFC3339),
		"repositoryHead":        strings.TrimSpace(string(commit)),
		"recordedFrom":          items[0].orig.Later.LedgerClosedAt.Format(time.RFC3339),
		"recordedTo":            items[len(items)-1].orig.Later.LedgerClosedAt.Format(time.RFC3339),
	}
	body, _ := json.MarshalIndent(sum, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), append(body, '\n'), 0o644); err != nil {
		return err
	}

	result := "PASS"
	if late+missing > 0 {
		result = "FAIL"
	}
	md := fmt.Sprintf(`# Delivery replay: %s

Recorded transitions whose later reading closed from %s to %s, replayed through the
API server of commit %s, %s to %s.

| | |
|---|---|
| Transitions replayed | %d |
| Of another pair, set aside (not published) | %d |
| Delivered within 900 s | %d |
| Delivered late | %d |
| Not emitted within the wait (%s) | %d |
| Store read latency simulated | %s |
| Median / 95th percentile / maximum delivery | %v / %v / %v s |

Delivery is emittedAt minus the later reading's ledgerClosedAt, both shifted by one
offset per transition. Its scanner part is each transition's recorded
computedAt minus ledgerClosedAt; its API part is measured. replay.csv has every row.
`, result, sum["recordedFrom"], sum["recordedTo"], sum["repositoryHead"], sum["startedAt"], sum["finishedAt"],
		len(items), otherPair, within, late, maxWait, missing, latencyUsed, sum["medianDeliverySeconds"], sum["p95DeliverySeconds"], sum["maxDeliverySeconds"])
	if len(over) > 0 {
		md += "\n## Over the target\n\n"
		for _, o := range over {
			md += "- " + o + "\n"
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "REPORT.md"), []byte(md), 0o644); err != nil {
		return err
	}
	fmt.Print(md)
	if result == "FAIL" {
		os.Exit(1)
	}
	return nil
}
