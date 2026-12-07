package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

// ustryTransition is the transition the contract's SignalTransition example is
// built from: local store metrics ids 2271 and 2279, USTRY LOW to CRITICAL on
// 29 November 2026. Its close times are moved to `at`, so the feed's seven day
// window holds it whenever the test runs.
func ustryTransition(at time.Time) store.Transition {
	return store.Transition{
		Asset:              ustryPair(7),
		DataSource:         domain.DataSourceHorizon,
		MethodologyVersion: domain.MethodologyVersion,
		Earlier: store.TransitionReading{LedgerSeq: 65739220, LedgerClosedAt: at.Add(-890 * time.Second),
			ComputedAt: at.Add(-881 * time.Second), Band: domain.BandLow},
		Later: store.TransitionReading{LedgerSeq: 65739398, LedgerClosedAt: at,
			ComputedAt: at.Add(6 * time.Second), Band: domain.BandCritical},
		Flags: []domain.Flag{domain.FlagManipulationCheap, domain.FlagThinDepth5Pct},
	}
}

func signalServer(t *testing.T, f *fakeReader) (*Server, http.Handler) {
	t.Helper()
	s, err := New(Config{Reader: f, Params: domain.DefaultParams(),
		AllowedOrigins: []string{testOrigin}, Logf: func(string, ...any) {}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s, s.Handler()
}

type feedDoc struct {
	Updated string `xml:"updated"`
	Entries []struct {
		ID      string `xml:"id"`
		Title   string `xml:"title"`
		Updated string `xml:"updated"`
		Content struct {
			Type string `xml:"type,attr"`
			Body string `xml:",chardata"`
		} `xml:"content"`
	} `xml:"entry"`
}

// An entry's content is the SignalEvent the stream sends, without emittedAt
// (contract 1.15.0, DEC-003 section 18.3 point 2). Its members must be exactly
// those of the contract's example, less emittedAt, and its id must be the tag URI
// of point 1.
func TestFeedEntryIsTheContractEventWithoutEmittedAt(t *testing.T) {
	at := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	nonPrimary := ustryTransition(at.Add(-time.Minute))
	nonPrimary.Asset.Quote = domain.Asset{Code: "XLM", Type: domain.AssetTypeNative}
	f := &fakeReader{transitions: []store.Transition{nonPrimary, ustryTransition(at)}}
	_, h := signalServer(t, f)

	rec := get(t, h, BasePath+"/feed.atom")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/atom+xml") {
		t.Errorf("Content-Type = %q", ct)
	}
	var doc feedDoc
	if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("not Atom: %v", err)
	}
	if len(doc.Entries) != 1 {
		t.Fatalf("entries = %d, want 1: only the primary pair is published", len(doc.Entries))
	}
	e := doc.Entries[0]
	wantID := "tag:api.keels.app,2026:USTRY:" + testUSTRY.Issuer + "/horizon/" + domain.MethodologyVersion + "/65739398/transition"
	if e.ID != wantID {
		t.Errorf("id = %q, want %q", e.ID, wantID)
	}
	if e.Title != "USTRY LOW to CRITICAL" || e.Content.Type != "application/json" {
		t.Errorf("title = %q, content type = %q", e.Title, e.Content.Type)
	}

	var got map[string]any
	dec := json.NewDecoder(strings.NewReader(e.Content.Body))
	dec.UseNumber()
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("content is not JSON: %v", err)
	}
	raw, err := os.ReadFile("../../docs/api/mocks/signal-transition.json")
	if err != nil {
		t.Fatal(err)
	}
	var mock map[string]any
	if err := json.Unmarshal(raw, &mock); err != nil {
		t.Fatal(err)
	}
	delete(mock, "emittedAt")
	if g, w := sortedKeys(got), sortedKeys(mock); strings.Join(g, ",") != strings.Join(w, ",") {
		t.Errorf("members differ from the contract example\n  got:  %v\n  want: %v", g, w)
	}
	if got["collapseEvent"] != nil {
		t.Errorf("collapseEvent = %v, want null on a transition", got["collapseEvent"])
	}
}

func TestFeedFiltersAndRefusals(t *testing.T) {
	at := time.Now().UTC().Add(-time.Hour)
	f := &fakeReader{
		transitions: []store.Transition{ustryTransition(at)},
		pairs:       map[string][]store.Asset{"USTRY|" + testUSTRY.Issuer: {ustryPair(7)}},
	}
	_, h := signalServer(t, f)

	cases := []struct {
		query   string
		status  int
		entries int
	}{
		{"?kind=transition", http.StatusOK, 1},
		{"?kind=collapse_entry,collapse_exit", http.StatusOK, 0},
		{"?asset=USTRY:" + testUSTRY.Issuer, http.StatusOK, 1},
		{"?kind=everything", http.StatusBadRequest, 0},
		{"?asset=AQUA:" + testUSTRY.Issuer, http.StatusNotFound, 0},
	}
	for _, c := range cases {
		rec := get(t, h, BasePath+"/feed.atom"+c.query)
		if rec.Code != c.status {
			t.Errorf("%s: status = %d, want %d: %s", c.query, rec.Code, c.status, rec.Body.String())
			continue
		}
		if c.status != http.StatusOK {
			continue
		}
		var doc feedDoc
		if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if len(doc.Entries) != c.entries {
			t.Errorf("%s: entries = %d, want %d", c.query, len(doc.Entries), c.entries)
		}
	}

	// Older than the seven day window: not in the feed.
	old := &fakeReader{transitions: []store.Transition{ustryTransition(time.Now().UTC().Add(-8 * 24 * time.Hour))}}
	_, h = signalServer(t, old)
	var doc feedDoc
	if err := xml.Unmarshal(get(t, h, BasePath+"/feed.atom").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 0 {
		t.Errorf("an eight day old transition is in the feed")
	}
}

// A client that reconnects with a Last-Event-ID the window does not hold is
// replayed the whole window (D3), with emittedAt stamped, before the live part
// of the stream begins.
func TestStreamResumesFromTheWindow(t *testing.T) {
	at := time.Now().UTC().Add(-time.Hour)
	f := &fakeReader{transitions: []store.Transition{ustryTransition(at)}}
	_, h := signalServer(t, f)
	srv := httptest.NewServer(h)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+BasePath+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Last-Event-ID", "tag:api.keels.app,2026:unknown")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("status = %d, Content-Type = %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	var block bytes.Buffer
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		if line == ": connected" {
			break
		}
		block.WriteString(line + "\n")
	}
	got := block.String()
	if !strings.Contains(got, "id: tag:api.keels.app,2026:USTRY:") || !strings.Contains(got, "event: transition\n") {
		t.Fatalf("no replayed event before the live stream:\n%s", got)
	}
	var data map[string]any
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "data: ") {
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &data); err != nil {
				t.Fatal(err)
			}
		}
	}
	if data["emittedAt"] == nil {
		t.Error("a streamed event carries no emittedAt")
	}
}

// At most five open streams per address and five hundred in total (D5).
func TestStreamCapsPerAddress(t *testing.T) {
	s, _ := signalServer(t, &fakeReader{})
	var subs []*subscriber
	for i := 0; i < signalStreamsPerIP; i++ {
		sub, ok := s.signals.subscribe("203.0.113.7", signalFilter{})
		if !ok {
			t.Fatalf("stream %d refused under the cap", i+1)
		}
		subs = append(subs, sub)
	}
	if _, ok := s.signals.subscribe("203.0.113.7", signalFilter{}); ok {
		t.Error("a sixth stream from one address was accepted")
	}
	if _, ok := s.signals.subscribe("203.0.113.8", signalFilter{}); !ok {
		t.Error("another address was refused")
	}
	s.signals.unsubscribe(subs[0])
	if _, ok := s.signals.subscribe("203.0.113.7", signalFilter{}); !ok {
		t.Error("a stream closed did not free its place")
	}
}

func TestClientIPPrefersCloudflare(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.1:5555"
	if got := clientIP(r); got != "10.0.0.1" {
		t.Errorf("no headers: %q", got)
	}
	r.Header.Set("X-Real-IP", "172.68.1.1")
	r.Header.Set("CF-Connecting-IP", "198.51.100.4")
	if got := clientIP(r); got != "198.51.100.4" {
		t.Errorf("behind Cloudflare: %q", got)
	}
}

// The hub's first poll remembers what already exists and emits nothing; a
// transition that appears afterwards goes to every matching stream, stamped with
// emittedAt, and to no stream whose filter excludes it (D4).
func TestHubEmitsOnlyWhatAppearsAfterItStarts(t *testing.T) {
	at := time.Now().UTC().Add(-2 * time.Hour)
	f := &fakeReader{transitions: []store.Transition{ustryTransition(at)}}
	s, _ := signalServer(t, f)
	hub := s.signals

	all := &subscriber{ip: "a", filter: signalFilter{kinds: map[string]bool{kindTransition: true}}, ch: make(chan signalEventJSON, 4)}
	collapses := &subscriber{ip: "b", filter: signalFilter{kinds: map[string]bool{kindCollapseEntry: true}}, ch: make(chan signalEventJSON, 4)}
	hub.subs[all] = struct{}{}
	hub.subs[collapses] = struct{}{}

	seen := map[string]time.Time{}
	hub.poll(seen, false)
	if len(all.ch) != 0 {
		t.Fatal("the seeding poll emitted an existing transition")
	}

	next := ustryTransition(at.Add(time.Hour))
	next.Later.LedgerSeq = 65740000
	f.transitions = append(f.transitions, next)
	hub.poll(seen, true)

	if len(all.ch) != 1 {
		t.Fatalf("matching stream got %d events, want 1", len(all.ch))
	}
	e := <-all.ch
	if e.EmittedAt == nil || !strings.HasSuffix(e.ID, "/65740000/transition") {
		t.Errorf("event = %s, emittedAt = %v", e.ID, e.EmittedAt)
	}
	if len(collapses.ch) != 0 {
		t.Error("a stream filtered to collapse entries received a transition")
	}

	hub.poll(seen, true)
	if len(all.ch) != 0 {
		t.Error("an event was emitted twice")
	}
}

// ustrySeries is one horizon series of USTRY, a reading every 15 minutes from
// start, 180 ledgers apart, each computed 6 seconds after its ledger closed, with
// the flags of a CRITICAL reading on the CRITICAL ones.
func ustrySeries(start time.Time, bands ...domain.Band) fakeSeries {
	s := fakeSeries{asset: ustryPair(7)}
	for _, b := range bands {
		s = s.with(start, b)
	}
	return s
}

// with appends one reading 15 minutes and 180 ledgers after the last, as the next
// scan round would store it.
func (s fakeSeries) with(start time.Time, b domain.Band) fakeSeries {
	i := len(s.readings)
	closed := start.Add(time.Duration(i) * 15 * time.Minute)
	r := store.SignalReading{TransitionReading: store.TransitionReading{LedgerSeq: 65739220 + uint32(i)*180,
		LedgerClosedAt: closed, ComputedAt: closed.Add(6 * time.Second), Band: b}, Flags: []domain.Flag{}}
	if b == domain.BandCritical {
		r.Flags = []domain.Flag{domain.FlagManipulationCheap}
	}
	s.readings = append(append([]store.SignalReading(nil), s.readings...), r)
	return s
}

func feedEvents(t *testing.T, h http.Handler, path string) ([]signalEventJSON, feedDoc) {
	t.Helper()
	rec := get(t, h, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", path, rec.Code, rec.Body.String())
	}
	var doc feedDoc
	if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("not Atom: %v", err)
	}
	out := make([]signalEventJSON, len(doc.Entries))
	for i, e := range doc.Entries {
		if err := json.Unmarshal([]byte(e.Content.Body), &out[i]); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	return out, doc
}

// expire makes the next feed request refresh the tracker instead of answering
// from the last poll interval, which a test cannot wait 15 seconds for.
func expire(s *Server) {
	s.collapses.mu.Lock()
	s.collapses.checkedAt = time.Time{}
	s.collapses.mu.Unlock()
}

// A collapse entry and exit carry the brackets /history sends for the same event,
// and the whole event as /history sends it (contract SignalEvent, DEC-030 4.5). The
// exit is announced at the reading at which it qualifies, so its entry is dated by
// that reading (13-collapse-timeline.md section 11.2).
func TestFeedPublishesCollapseEntryAndExitWithTheHistoryBrackets(t *testing.T) {
	start := time.Now().UTC().Add(-6 * time.Hour).Truncate(time.Second)
	series := ustrySeries(start, domain.BandLow, domain.BandCritical, domain.BandHigh,
		domain.BandLow, domain.BandLow, domain.BandLow, domain.BandLow, domain.BandLow)
	_, h := signalServer(t, &fakeReader{collapseSeries: []fakeSeries{series}})

	events := make([]domain.SeriesReading, len(series.readings))
	for i, r := range series.readings {
		events[i] = domain.SeriesReading{LedgerSeq: r.LedgerSeq, LedgerClosedAt: r.LedgerClosedAt, Band: r.Band}
	}
	want := domain.CollapseEvents(events, domain.DefaultCollapseRule)
	if len(want) != 1 || want[0].Exit == nil || want[0].ExitQualified == nil {
		t.Fatalf("the series must hold one closed event: %+v", want)
	}
	wantWire, _ := json.Marshal(collapseEvent(want[0]))

	got, doc := feedEvents(t, h, BasePath+"/feed.atom?kind=collapse_entry,collapse_exit")
	if len(got) != 2 || got[0].Kind != kindCollapseExit || got[1].Kind != kindCollapseEntry {
		t.Fatalf("events = %+v, want the exit then the entry, newest first", got)
	}
	exit, entry := got[0], got[1]
	r := series.readings

	bracket := func(name string, e signalEventJSON, after, at store.SignalReading, m domain.CollapseMarker) {
		t.Helper()
		if e.Earlier == nil || e.Earlier.LedgerSeq != after.LedgerSeq || e.Later.LedgerSeq != at.LedgerSeq {
			t.Errorf("%s = %+v to %+v, want %d to %d", name, e.Earlier, e.Later, after.LedgerSeq, at.LedgerSeq)
		}
		if m.After == nil || m.After.LedgerSeq != after.LedgerSeq || m.At.LedgerSeq != at.LedgerSeq {
			t.Errorf("%s does not match the /history marker %+v", name, m)
		}
		if !e.Later.ComputedAt.Equal(at.ComputedAt) || !e.Earlier.ComputedAt.Equal(after.ComputedAt) {
			t.Errorf("%s computedAt = %v, %v", name, e.Earlier.ComputedAt, e.Later.ComputedAt)
		}
		if body, _ := json.Marshal(e.CollapseEvent); string(body) != string(wantWire) {
			t.Errorf("%s collapseEvent = %s, want /history's %s", name, body, wantWire)
		}
	}
	bracket("entry", entry, r[0], r[1], want[0].Entry)
	bracket("exit", exit, r[1], r[2], *want[0].Exit)

	if len(entry.Flags) != 1 || len(exit.Flags) != 0 {
		t.Errorf("flags = %v and %v, want the `later` reading's", entry.Flags, exit.Flags)
	}
	wantID := "tag:api.keels.app,2026:USTRY:" + testUSTRY.Issuer + "/horizon/" + domain.MethodologyVersion + "/65739580/collapse_exit"
	if exit.ID != wantID {
		t.Errorf("exit id = %q, want %q", exit.ID, wantID)
	}
	qualified := r[len(r)-1]
	for _, q := range r {
		if q.LedgerSeq == want[0].ExitQualified.LedgerSeq {
			qualified = q
		}
	}
	if doc.Entries[0].Updated != qualified.ComputedAt.Format(time.RFC3339) || doc.Updated != doc.Entries[0].Updated {
		t.Errorf("exit updated = %q, feed %q, want the qualifying reading's %v", doc.Entries[0].Updated, doc.Updated, qualified.ComputedAt)
	}
	if doc.Entries[0].Title != "USTRY collapse exit qualified" || doc.Entries[1].Title != "USTRY collapse entered" {
		t.Errorf("titles = %q, %q", doc.Entries[0].Title, doc.Entries[1].Title)
	}
}

// A series that is CRITICAL from its first reading opens at the start: its entry
// has no reading before it, so `earlier` is null, and an event still open has no
// exit to announce.
func TestFeedCollapseEntryOpenAtStartHasNoEarlier(t *testing.T) {
	start := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	series := ustrySeries(start, domain.BandCritical, domain.BandCritical, domain.BandHigh)
	_, h := signalServer(t, &fakeReader{collapseSeries: []fakeSeries{series}})

	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	if len(got) != 1 || got[0].Kind != kindCollapseEntry {
		t.Fatalf("events = %+v, want one entry and no exit", got)
	}
	if got[0].Earlier != nil || got[0].Later.LedgerSeq != series.readings[0].LedgerSeq {
		t.Errorf("entry = %+v to %+v, want null to %d", got[0].Earlier, got[0].Later, series.readings[0].LedgerSeq)
	}
	if got[0].CollapseEvent == nil || !got[0].CollapseEvent.OpenAtStart || !got[0].CollapseEvent.Ongoing {
		t.Errorf("collapseEvent = %+v, want openAtStart and ongoing", got[0].CollapseEvent)
	}
}

// An event that became known before the window is not in the feed, and the kind
// filter keeps a transition out of a collapse-only request.
func TestFeedCollapseEventsHonourTheWindowAndTheKind(t *testing.T) {
	old := ustrySeries(time.Now().UTC().Add(-10*24*time.Hour), domain.BandLow, domain.BandCritical)
	_, h := signalServer(t, &fakeReader{
		collapseSeries: []fakeSeries{old},
		transitions:    []store.Transition{ustryTransition(time.Now().UTC().Add(-time.Hour))},
	})
	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	if len(got) != 1 || got[0].Kind != kindTransition {
		t.Fatalf("events = %+v, want the transition only: the entry is older than the window", got)
	}
	got, _ = feedEvents(t, h, BasePath+"/feed.atom?kind=collapse_entry")
	if len(got) != 0 {
		t.Errorf("events = %+v, want none", got)
	}
}

// The read is shared: two feed requests inside one poll interval read the store
// once.
func TestCollapseSeriesIsReadOncePerPollInterval(t *testing.T) {
	f := &fakeReader{collapseSeries: []fakeSeries{
		ustrySeries(time.Now().UTC().Add(-time.Hour), domain.BandLow, domain.BandCritical)}}
	_, h := signalServer(t, f)
	feedEvents(t, h, BasePath+"/feed.atom")
	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	if len(f.seriesAfter) != 1 || len(got) != 1 {
		t.Errorf("reads = %d, events = %d, want 1 and 1", len(f.seriesAfter), len(got))
	}
}

// THE POINT OF THE TRACKER. After the first read, a refresh asks only for readings
// past the last ledger it holds of each asset, and an event that the new readings
// open is published from the series it already held plus the tail.
func TestCollapseTrackerReadsOnlyTheTail(t *testing.T) {
	start := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
	series := ustrySeries(start, domain.BandLow, domain.BandLow)
	f := &fakeReader{collapseSeries: []fakeSeries{series}}
	s, h := signalServer(t, f)

	if got, _ := feedEvents(t, h, BasePath+"/feed.atom"); len(got) != 0 {
		t.Fatalf("events = %+v, want none before any CRITICAL reading", got)
	}
	if len(f.seriesAfter[0]) != 0 {
		t.Errorf("first read marks = %v, want none: the first read is whole", f.seriesAfter[0])
	}

	f.collapseSeries = []fakeSeries{series.with(start, domain.BandCritical)}
	expire(s)
	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	last := series.readings[len(series.readings)-1].LedgerSeq
	if mark := f.seriesAfter[1][ustryPair(7).ID]; mark != last {
		t.Errorf("second read asked after ledger %d, want %d, the last one held", mark, last)
	}
	if len(got) != 1 || got[0].Kind != kindCollapseEntry || got[0].Earlier == nil || got[0].Earlier.LedgerSeq != last {
		t.Fatalf("events = %+v, want one entry bracketed by the held reading %d", got, last)
	}
	if got[0].CollapseEvent.OpenAtStart {
		t.Error("the entry reads as open at the start: the held readings were not kept")
	}
}

// A refresh that finds nothing new recomputes nothing and asks for no bracket.
func TestCollapseTrackerIdleRefreshReadsNoBrackets(t *testing.T) {
	start := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	f := &fakeReader{collapseSeries: []fakeSeries{ustrySeries(start, domain.BandLow, domain.BandCritical)}}
	s, h := signalServer(t, f)
	feedEvents(t, h, BasePath+"/feed.atom")
	expire(s)
	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	if f.signalReads != 1 || len(got) != 1 {
		t.Errorf("bracket reads = %d, events = %d, want 1 and 1", f.signalReads, len(got))
	}
}

// Every collapseRebuildInterval the tracker reads every series whole again, so a
// reading the tail could not see is picked up.
func TestCollapseTrackerRebuildsWhole(t *testing.T) {
	start := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	f := &fakeReader{collapseSeries: []fakeSeries{ustrySeries(start, domain.BandLow, domain.BandHigh)}}
	s, h := signalServer(t, f)
	feedEvents(t, h, BasePath+"/feed.atom")

	s.collapses.mu.Lock()
	s.collapses.rebuiltAt = time.Now().Add(-collapseRebuildInterval)
	s.collapses.checkedAt = time.Time{}
	s.collapses.mu.Unlock()
	feedEvents(t, h, BasePath+"/feed.atom")
	if len(f.seriesAfter) != 2 || len(f.seriesAfter[1]) != 0 {
		t.Errorf("marks = %v, want a second, whole read", f.seriesAfter)
	}
}

// A refresh whose bracket read fails commits nothing: the feed fails, and the next
// refresh reads the same tail again rather than skipping past it.
func TestCollapseTrackerFailedRefreshCommitsNothing(t *testing.T) {
	start := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	series := ustrySeries(start, domain.BandLow)
	f := &fakeReader{collapseSeries: []fakeSeries{series}}
	s, h := signalServer(t, f)
	feedEvents(t, h, BasePath+"/feed.atom")

	f.collapseSeries = []fakeSeries{series.with(start, domain.BandCritical)}
	f.signalErr = errors.New("store down")
	expire(s)
	if rec := get(t, h, BasePath+"/feed.atom"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500 while the bracket read fails", rec.Code)
	}

	f.signalErr = nil
	expire(s)
	got, _ := feedEvents(t, h, BasePath+"/feed.atom")
	if mark := f.seriesAfter[2][ustryPair(7).ID]; mark != series.readings[0].LedgerSeq {
		t.Errorf("retry asked after ledger %d, want %d: the failed refresh moved the mark", mark, series.readings[0].LedgerSeq)
	}
	if len(got) != 1 || got[0].Kind != kindCollapseEntry {
		t.Errorf("events = %+v, want the entry once the store answers", got)
	}
}

// A scan round in which every monitored asset enters a collapse is one poll's
// burst, and a stream must take all of it without being dropped as a slow client.
func TestHubDeliversAWholeRoundWithoutDroppingTheStream(t *testing.T) {
	start := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
	f := &fakeReader{}
	s, _ := signalServer(t, f)
	hub := s.signals
	sub := &subscriber{ip: "a", filter: signalFilter{kinds: map[string]bool{kindCollapseEntry: true}}, ch: make(chan signalEventJSON, signalSubscriberBuf)}
	hub.subs[sub] = struct{}{}

	const assets = 85
	for i := 0; i < assets; i++ {
		ser := ustrySeries(start, domain.BandLow)
		ser.asset.ID = 1000 + i
		ser.asset.Base.Code = fmt.Sprintf("A%03d", i)
		f.collapseSeries = append(f.collapseSeries, ser)
	}
	seen := map[string]time.Time{}
	hub.poll(seen, false)

	for i := range f.collapseSeries {
		f.collapseSeries[i] = f.collapseSeries[i].with(start, domain.BandCritical)
	}
	expire(s)
	hub.poll(seen, true)

	if _, open := hub.subs[sub]; !open {
		t.Fatal("the stream was dropped as a slow client by one round's burst")
	}
	if len(sub.ch) != assets {
		t.Errorf("stream got %d entries, want %d", len(sub.ch), assets)
	}
}

// The exit of a collapse reaches a stream at the poll after the reading at which it
// qualifies (DEC-030: N clean readings spanning T) and not before, and only once. Its
// `later` is the first clean reading, so on production its delivery measured from that
// reading's close is about T: the delivery log's collapse_exit lines of 3 to 8 December
// 2026 sit at 3,600 to 4,500 s for this reason, and the 900 s target is for transitions.
func TestHubEmitsACollapseExitOnceAtTheReadingItQualifies(t *testing.T) {
	start := time.Now().UTC().Add(-6 * time.Hour).Truncate(time.Second)
	f := &fakeReader{collapseSeries: []fakeSeries{ustrySeries(start, domain.BandLow, domain.BandCritical)}}
	s, _ := signalServer(t, f)
	hub := s.signals
	sub := &subscriber{ip: "a", filter: signalFilter{kinds: map[string]bool{kindCollapseExit: true}}, ch: make(chan signalEventJSON, 8)}
	hub.subs[sub] = struct{}{}

	seen := map[string]time.Time{}
	hub.poll(seen, false)

	qualifiedAt := -1
	for i := 0; i < 8; i++ {
		f.collapseSeries[0] = f.collapseSeries[0].with(start, domain.BandLow)
		expire(s)
		hub.poll(seen, true)

		readings := f.collapseSeries[0].readings
		series := make([]domain.SeriesReading, len(readings))
		for j, r := range readings {
			series[j] = domain.SeriesReading{LedgerSeq: r.LedgerSeq, LedgerClosedAt: r.LedgerClosedAt, Band: r.Band}
		}
		events := domain.CollapseEvents(series, domain.DefaultCollapseRule)
		qualified := len(events) == 1 && events[0].ExitQualified != nil
		if qualified && qualifiedAt < 0 {
			qualifiedAt = i
		}

		switch {
		case !qualified && len(sub.ch) != 0:
			t.Fatalf("after %d clean reading(s) an exit was emitted before it qualified", i+1)
		case qualified && i == qualifiedAt && len(sub.ch) != 1:
			t.Fatalf("after %d clean reading(s) the exit qualified and %d exits were emitted, want 1", i+1, len(sub.ch))
		case qualified && i == qualifiedAt:
			e := <-sub.ch
			first := readings[2]
			if e.Later.LedgerSeq != first.LedgerSeq || e.EmittedAt == nil || !strings.HasSuffix(e.ID, "/collapse_exit") {
				t.Errorf("exit = %s, later %d, emittedAt %v, want later at the first clean reading %d", e.ID, e.Later.LedgerSeq, e.EmittedAt, first.LedgerSeq)
			}
		case qualified && len(sub.ch) != 0:
			t.Fatalf("after %d clean reading(s) the exit was emitted again", i+1)
		}
	}
	if qualifiedAt < domain.DefaultCollapseRule.MinCleanReadings-1 {
		t.Errorf("the exit qualified after %d clean reading(s), fewer than N = %d", qualifiedAt+1, domain.DefaultCollapseRule.MinCleanReadings)
	}
	if qualifiedAt < 0 {
		t.Fatal("eight clean readings two hours long never qualified an exit")
	}
}

// A stream filtered to one asset receives that asset's events and no other's, for the
// collapse kinds as for transitions (contract /stream, asset).
func TestHubFiltersTheStreamByAsset(t *testing.T) {
	start := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
	ustry := ustrySeries(start, domain.BandLow)
	aqua := ustrySeries(start, domain.BandLow)
	aqua.asset.ID = 8
	aqua.asset.Base.Code = "AQUA"
	f := &fakeReader{collapseSeries: []fakeSeries{ustry, aqua}}
	s, _ := signalServer(t, f)
	hub := s.signals

	only := &subscriber{ip: "a", filter: signalFilter{base: &domain.Asset{Code: "USTRY", Issuer: testUSTRY.Issuer},
		kinds: map[string]bool{kindCollapseEntry: true}}, ch: make(chan signalEventJSON, 4)}
	every := &subscriber{ip: "b", filter: signalFilter{kinds: map[string]bool{kindCollapseEntry: true}}, ch: make(chan signalEventJSON, 4)}
	hub.subs[only] = struct{}{}
	hub.subs[every] = struct{}{}

	seen := map[string]time.Time{}
	hub.poll(seen, false)
	for i := range f.collapseSeries {
		f.collapseSeries[i] = f.collapseSeries[i].with(start, domain.BandCritical)
	}
	expire(s)
	hub.poll(seen, true)

	if len(every.ch) != 2 {
		t.Fatalf("unfiltered stream got %d entries, want 2", len(every.ch))
	}
	if len(only.ch) != 1 {
		t.Fatalf("USTRY stream got %d entries, want 1", len(only.ch))
	}
	if e := <-only.ch; e.Asset.Code != "USTRY" {
		t.Errorf("USTRY stream received %s's entry", e.Asset.Code)
	}
}
