package api

// GET /feed.atom and GET /stream: band transitions, contract 1.15.0.
//
// WHAT IS PUBLISHED is DEC-031 and docs/methodology/13-collapse-timeline.md
// section 11: every change of band between consecutive readings of one horizon
// series, none suppressed, and every collapse entry and exit of DEC-030, computed
// by the same domain.CollapseEvents that /history runs over the same whole series,
// so the feed and the timeline give the same brackets (section 11.2, DEC-030
// point 9). The collapse kinds shipped after the transitions, once the marker code
// existed (decision sheet of Deliverable 3, section E).
//
// THE API STILL ONLY READS. The stream's hub polls the store and remembers what it
// has emitted in memory; it writes nothing. So `emittedAt` exists in the event and
// in a client's log of it, and nowhere else (DEC-031 section 4 item 1).

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

// The numbers the contract states (decision sheet sections C3, D2, D4 and D5).
const (
	signalWindow        = 7 * 24 * time.Hour
	signalFeedMax       = 200
	signalPollInterval  = 15 * time.Second
	signalHeartbeat     = 30 * time.Second
	signalStreamsPerIP  = 5
	signalStreamsTotal  = 500
	signalSubscriberBuf = 64
	// signalPollLookback is how far back each poll looks for transitions it has
	// not emitted yet. A reading can be stored long after its ledger closed, which
	// is exactly what the 6,381 s maximum of the D3 sheet's section L was, so the
	// lookback is a day rather than one poll interval: a late reading is emitted
	// late, and its delivery time says so, instead of being skipped.
	signalPollLookback = 24 * time.Hour
)

const (
	kindTransition    = "transition"
	kindCollapseEntry = "collapse_entry"
	kindCollapseExit  = "collapse_exit"
)

// ---------------------------------------------------------------- wire

type signalReadingJSON struct {
	LedgerSeq      uint32      `json:"ledgerSeq"`
	LedgerClosedAt time.Time   `json:"ledgerClosedAt"`
	ComputedAt     time.Time   `json:"computedAt"`
	Band           domain.Band `json:"band"`
}

type signalEventJSON struct {
	ID                 string             `json:"id"`
	Kind               string             `json:"kind"`
	Asset              assetJSON          `json:"asset"`
	DataSource         domain.DataSource  `json:"dataSource"`
	MethodologyVersion string             `json:"methodologyVersion"`
	Earlier            *signalReadingJSON `json:"earlier"`
	Later              signalReadingJSON  `json:"later"`
	Flags              []domain.Flag      `json:"flags"`
	// CollapseEvent is null on a transition. A typed nil rather than an omitted
	// field, because the contract requires the member.
	CollapseEvent *collapseEventJSON `json:"collapseEvent"`
	EmittedAt     *time.Time         `json:"emittedAt,omitempty"`

	// closedAt orders events and knownAt dates a feed entry; neither is on the
	// wire. Both are the reading at which the event became known: `later` for a
	// transition and an entry, the qualifying reading for an exit, which comes at
	// least minCleanSpan after `later` (contract, SignalEvent).
	closedAt time.Time
	knownAt  time.Time
}

// signalID is the contract's stable id (DEC-003 section 18.3 point 1): built from
// the series key, the ledger and the kind, so it survives a restart and a restore.
func signalID(base domain.Asset, source domain.DataSource, version string, ledger uint32, kind string) string {
	return fmt.Sprintf("tag:api.keels.app,2026:%s/%s/%s/%d/%s", base.String(), source, version, ledger, kind)
}

func signalReading(r store.TransitionReading) signalReadingJSON {
	return signalReadingJSON{
		LedgerSeq:      r.LedgerSeq,
		LedgerClosedAt: r.LedgerClosedAt.UTC(),
		ComputedAt:     r.ComputedAt.UTC(),
		Band:           r.Band,
	}
}

func transitionEvent(t store.Transition) signalEventJSON {
	earlier := signalReading(t.Earlier)
	return signalEventJSON{
		ID:                 signalID(t.Asset.Base, t.DataSource, t.MethodologyVersion, t.Later.LedgerSeq, kindTransition),
		Kind:               kindTransition,
		Asset:              asset(t.Asset.Base),
		DataSource:         t.DataSource,
		MethodologyVersion: t.MethodologyVersion,
		Earlier:            &earlier,
		Later:              signalReading(t.Later),
		Flags:              flagsOrEmpty(t.Flags),
		closedAt:           t.Later.LedgerClosedAt,
		knownAt:            t.Later.ComputedAt,
	}
}

// collapseSignals turns one whole series into its collapse_entry and collapse_exit
// events. An entry is announced at the reading that opens the event and an exit at
// the reading at which it qualifies; each carries its marker's `after` and `at` as
// `earlier` and `later` (13-collapse-timeline.md section 11.2). An entry that is
// openAtStart has no reading before it, so its `earlier` is null.
func collapseSignals(series store.SignalSeries) []signalEventJSON {
	readings := make([]domain.SeriesReading, len(series.Readings))
	byLedger := make(map[uint32]store.SignalReading, len(series.Readings))
	for i, r := range series.Readings {
		readings[i] = domain.SeriesReading{LedgerSeq: r.LedgerSeq, LedgerClosedAt: r.LedgerClosedAt, Band: r.Band}
		byLedger[r.LedgerSeq] = r
	}

	event := func(kind string, m domain.CollapseMarker, known store.SignalReading, wire collapseEventJSON) signalEventJSON {
		at := byLedger[m.At.LedgerSeq]
		out := signalEventJSON{
			ID:                 signalID(series.Asset.Base, series.DataSource, series.MethodologyVersion, at.LedgerSeq, kind),
			Kind:               kind,
			Asset:              asset(series.Asset.Base),
			DataSource:         series.DataSource,
			MethodologyVersion: series.MethodologyVersion,
			Later:              signalReading(at.TransitionReading),
			Flags:              flagsOrEmpty(at.Flags),
			CollapseEvent:      &wire,
			closedAt:           known.LedgerClosedAt,
			knownAt:            known.ComputedAt,
		}
		if m.After != nil {
			earlier := signalReading(byLedger[m.After.LedgerSeq].TransitionReading)
			out.Earlier = &earlier
		}
		return out
	}

	var out []signalEventJSON
	for _, e := range domain.CollapseEvents(readings, domain.DefaultCollapseRule) {
		wire := collapseEvent(e)
		out = append(out, event(kindCollapseEntry, e.Entry, byLedger[e.Entry.At.LedgerSeq], wire))
		if e.Exit != nil && e.ExitQualified != nil {
			out = append(out, event(kindCollapseExit, *e.Exit, byLedger[e.ExitQualified.LedgerSeq], wire))
		}
	}
	return out
}

// ---------------------------------------------------------------- filters

type signalFilter struct {
	base  *domain.Asset // nil means every asset
	kinds map[string]bool
}

func (f signalFilter) match(e signalEventJSON) bool {
	if !f.kinds[e.Kind] {
		return false
	}
	if f.base == nil {
		return true
	}
	return e.Asset.Code == f.base.Code && issuerOf(e.Asset) == f.base.Issuer
}

func issuerOf(a assetJSON) string {
	if a.Issuer == nil {
		return ""
	}
	return *a.Issuer
}

// parseSignalFilter reads ?asset= and ?kind=. An asset Keel does not monitor is
// 404 ASSET_NOT_MONITORED rather than an empty feed, and an unknown kind is 400
// INVALID_RANGE, as an unknown `source` is on /history.
func (s *Server) parseSignalFilter(ctx context.Context, r *http.Request) (signalFilter, *apiError) {
	f := signalFilter{kinds: map[string]bool{kindTransition: true, kindCollapseEntry: true, kindCollapseExit: true}}

	if raw := strings.TrimSpace(r.URL.Query().Get("kind")); raw != "" {
		f.kinds = map[string]bool{}
		for _, k := range strings.Split(raw, ",") {
			k = strings.TrimSpace(k)
			switch k {
			case kindTransition, kindCollapseEntry, kindCollapseExit:
				f.kinds[k] = true
			default:
				return f, &apiError{http.StatusBadRequest, codeInvalidRange,
					"kind must be transition, collapse_entry or collapse_exit, comma separated.", nil}
			}
		}
	}

	raw := r.URL.Query().Get("asset")
	if raw == "" {
		return f, nil
	}
	code, issuer, err := parseAssetID(raw)
	if err != nil {
		return f, &apiError{http.StatusBadRequest, codeInvalidAssetID, err.Error(), nil}
	}
	pairs, err := s.cfg.Reader.PairsForAsset(ctx, code, issuer)
	if err != nil {
		s.cfg.Logf("api: signals pairs for %s: %v", code, err)
		return f, &apiError{http.StatusInternalServerError, "INTERNAL",
			"The request could not be served. The failure has been logged.", nil}
	}
	if len(pairs) == 0 {
		return f, &apiError{http.StatusNotFound, codeAssetNotMonitored,
			"This asset is not part of the demonstration set. See GET " + BasePath +
				"/assets for the list of monitored assets.", nil}
	}
	base := pairs[0].Base
	f.base = &base
	return f, nil
}

// ---------------------------------------------------------------- reading events

// signalEvents returns the published events that became known at or after since
// (closedAt above), oldest first. Only the primary pair of each asset is published, because
// the event id is keyed by the asset and not by the pair: two quotes of one asset
// would otherwise produce two events with one id. Every monitored pair is quoted
// in USDC today, so nothing is lost by it.
func (s *Server) signalEvents(ctx context.Context, since time.Time) ([]signalEventJSON, error) {
	rows, err := s.cfg.Reader.Transitions(ctx, since, domain.MethodologyVersion)
	if err != nil {
		return nil, err
	}
	collapses, err := s.collapseEvents(ctx)
	if err != nil {
		return nil, err
	}
	primary := domain.GlobalQuote()
	out := make([]signalEventJSON, 0, len(rows))
	for _, t := range rows {
		if !t.Asset.Quote.Equal(primary) {
			continue
		}
		out = append(out, transitionEvent(t))
	}
	for _, e := range collapses {
		if !e.closedAt.Before(since) {
			out = append(out, e)
		}
	}
	sortEvents(out)
	return out, nil
}

// collapseCache keeps the collapse events of one whole-series read.
//
// WHY A CACHE HERE AND NOWHERE ELSE IN THIS PACKAGE. Every other route reads rows
// bounded by a request. This one reads the whole series of every asset that was
// ever CRITICAL, which grows by a reading per asset per scan, and it is read by
// every feed request and by every poll of the stream. Kept for signalPollInterval,
// the store sees at most one such read per interval whatever the traffic, and the
// delivery clock grows by at most that interval, which the poll already adds
// (DEC-031 4.2).
//
// Rejected alternative: reading only the series whose newest reading changed. It
// reads less, and it needs per-asset state that has to agree with the store's,
// which is the kind of state this read-only package has avoided so far.
type collapseCache struct {
	mu     sync.Mutex
	at     time.Time
	events []signalEventJSON
}

// collapseEvents returns every collapse_entry and collapse_exit of the primary
// pairs, from the cache when it is younger than signalPollInterval. The events
// are copied out, because the stream stamps emittedAt on its own copies.
func (s *Server) collapseEvents(ctx context.Context) ([]signalEventJSON, error) {
	c := &s.collapses
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.events == nil || time.Since(c.at) >= signalPollInterval {
		series, err := s.cfg.Reader.CollapseSeries(ctx, domain.MethodologyVersion)
		if err != nil {
			return nil, err
		}
		primary := domain.GlobalQuote()
		events := []signalEventJSON{}
		for _, ser := range series {
			if ser.Asset.Quote.Equal(primary) {
				events = append(events, collapseSignals(ser)...)
			}
		}
		c.events, c.at = events, time.Now()
	}
	return append([]signalEventJSON(nil), c.events...), nil
}

// sortEvents orders oldest first by the later reading's close time, then by id, so
// that two calls over the same rows give the same order (rule 2).
func sortEvents(events []signalEventJSON) {
	sort.SliceStable(events, func(i, j int) bool {
		if !events[i].closedAt.Equal(events[j].closedAt) {
			return events[i].closedAt.Before(events[j].closedAt)
		}
		return events[i].ID < events[j].ID
	})
}

// ---------------------------------------------------------------- the feed

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
}

type atomCategory struct {
	Term string `xml:"term,attr"`
}

type atomContent struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

type atomEntry struct {
	ID       string       `xml:"id"`
	Title    string       `xml:"title"`
	Updated  string       `xml:"updated"`
	Link     atomLink     `xml:"link"`
	Category atomCategory `xml:"category"`
	Content  atomContent  `xml:"content"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Link    atomLink    `xml:"link"`
	Author  atomAuthor  `xml:"author"`
	Entries []atomEntry `xml:"entry"`
}

func (s *Server) handleSignalFeed(w http.ResponseWriter, r *http.Request) {
	filter, apiErr := s.parseSignalFilter(r.Context(), r)
	if apiErr != nil {
		s.writeAPIError(w, apiErr)
		return
	}
	now := time.Now().UTC()
	events, err := s.signalEvents(r.Context(), now.Add(-signalWindow))
	if err != nil {
		s.fail(w, "feed: transitions", err)
		return
	}

	// Newest first, the newest 200 of the window.
	var kept []signalEventJSON
	for i := len(events) - 1; i >= 0 && len(kept) < signalFeedMax; i-- {
		if filter.match(events[i]) {
			kept = append(kept, events[i])
		}
	}

	feed := atomFeed{
		ID:     "tag:api.keels.app,2026:feed",
		Title:  "Keel band transitions and collapse events",
		Link:   atomLink{Rel: "self", Href: "https://api.keels.app" + BasePath + "/feed.atom"},
		Author: atomAuthor{Name: "Keel"},
		// Atom requires a feed `updated`. With no entry it is the time of the
		// request, which is when the feed was last known to hold nothing.
		Updated: now.Format(time.RFC3339),
	}
	for i, e := range kept {
		body, err := json.Marshal(e)
		if err != nil {
			s.fail(w, "feed: encode", err)
			return
		}
		updated := e.knownAt.Format(time.RFC3339)
		if i == 0 {
			feed.Updated = updated
		}
		feed.Entries = append(feed.Entries, atomEntry{
			ID:       e.ID,
			Title:    signalTitle(e),
			Updated:  updated,
			Link:     atomLink{Rel: "related", Href: "https://api.keels.app" + BasePath + "/asset/" + assetIDOf(e.Asset) + "/history"},
			Category: atomCategory{Term: e.Kind},
			Content:  atomContent{Type: "application/json", Body: string(body)},
		})
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		s.fail(w, "feed: encode", err)
		return
	}
	w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(out)
}

func signalTitle(e signalEventJSON) string {
	switch e.Kind {
	case kindCollapseEntry:
		return e.Asset.Code + " collapse entered"
	case kindCollapseExit:
		return e.Asset.Code + " collapse exit qualified"
	}
	return fmt.Sprintf("%s %s to %s", e.Asset.Code, bandOf(e.Earlier), e.Later.Band)
}

func bandOf(r *signalReadingJSON) domain.Band {
	if r == nil {
		return ""
	}
	return r.Band
}

func assetIDOf(a assetJSON) string {
	if a.Issuer == nil {
		return a.Code
	}
	return a.Code + ":" + *a.Issuer
}

// ---------------------------------------------------------------- the stream

type subscriber struct {
	ip     string
	filter signalFilter
	ch     chan signalEventJSON
}

// signalHub is the one poller of decision sheet D4: it reads the store every
// signalPollInterval and fans new events out to every open stream, so the query
// load does not grow with the number of listeners. It runs only while at least
// one stream is open.
type signalHub struct {
	srv *Server

	mu      sync.Mutex
	subs    map[*subscriber]struct{}
	perIP   map[string]int
	running bool
}

func newSignalHub(srv *Server) *signalHub {
	return &signalHub{srv: srv, subs: map[*subscriber]struct{}{}, perIP: map[string]int{}}
}

// subscribe registers a stream, or refuses it past either cap (D5).
func (h *signalHub) subscribe(ip string, f signalFilter) (*subscriber, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.subs) >= signalStreamsTotal || h.perIP[ip] >= signalStreamsPerIP {
		return nil, false
	}
	sub := &subscriber{ip: ip, filter: f, ch: make(chan signalEventJSON, signalSubscriberBuf)}
	h.subs[sub] = struct{}{}
	h.perIP[ip]++
	if !h.running {
		h.running = true
		go h.run()
	}
	return sub, true
}

func (h *signalHub) unsubscribe(sub *subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[sub]; !ok {
		return
	}
	delete(h.subs, sub)
	h.perIP[sub.ip]--
	if h.perIP[sub.ip] <= 0 {
		delete(h.perIP, sub.ip)
	}
}

// run polls until no stream is left. What it has already emitted is remembered by
// id, seeded with everything in the lookback when it starts, so a hub that starts
// emits only what appears after it started; a client that wants the past asks for
// it with Last-Event-ID.
func (h *signalHub) run() {
	seen := map[string]time.Time{}
	h.poll(seen, false)

	ticker := time.NewTicker(signalPollInterval)
	defer ticker.Stop()
	for range ticker.C {
		h.mu.Lock()
		if len(h.subs) == 0 {
			h.running = false
			h.mu.Unlock()
			return
		}
		h.mu.Unlock()
		h.poll(seen, true)
	}
}

func (h *signalHub) poll(seen map[string]time.Time, emit bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := time.Now().UTC()
	events, err := h.srv.signalEvents(ctx, now.Add(-signalPollLookback))
	if err != nil {
		h.srv.cfg.Logf("api: stream poll: %v", err)
		return
	}
	var fresh []signalEventJSON
	for _, e := range events {
		if _, ok := seen[e.ID]; ok {
			continue
		}
		seen[e.ID] = e.closedAt
		fresh = append(fresh, e)
	}
	// Forget what has left the lookback, so the map does not grow forever.
	for id, closed := range seen {
		if closed.Before(now.Add(-2 * signalPollLookback)) {
			delete(seen, id)
		}
	}
	if !emit || len(fresh) == 0 {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range fresh {
		stamped := e
		at := time.Now().UTC()
		stamped.EmittedAt = &at
		for sub := range h.subs {
			if !sub.filter.match(stamped) {
				continue
			}
			select {
			case sub.ch <- stamped:
			default:
				// A client this far behind is dropped rather than allowed to hold
				// events in memory without bound. It reconnects with
				// Last-Event-ID and is replayed from the window.
				close(sub.ch)
				delete(h.subs, sub)
				h.perIP[sub.ip]--
				if h.perIP[sub.ip] <= 0 {
					delete(h.perIP, sub.ip)
				}
			}
		}
	}
}

// clientIP is the address the per-IP cap counts. Behind Cloudflare, nginx's
// X-Real-IP is Cloudflare's edge, which would put many readers under one cap, so
// CF-Connecting-IP is read first. Both headers can be forged by a client that
// reaches the origin directly; the cap is a guard against accidents, not a
// security boundary.
func clientIP(r *http.Request) string {
	for _, h := range []string{"CF-Connecting-IP", "X-Real-IP"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			return v
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) handleSignalStream(w http.ResponseWriter, r *http.Request) {
	filter, apiErr := s.parseSignalFilter(r.Context(), r)
	if apiErr != nil {
		s.writeAPIError(w, apiErr)
		return
	}
	sub, ok := s.signals.subscribe(clientIP(r), filter)
	if !ok {
		w.Header().Set("Retry-After", "60")
		s.writeError(w, http.StatusTooManyRequests, codeRateLimited,
			fmt.Sprintf("Too many open streams: at most %d per address and %d in total.",
				signalStreamsPerIP, signalStreamsTotal), nil)
		return
	}
	defer s.signals.unsubscribe(sub)

	// The server's WriteTimeout bounds an ordinary response at 60 seconds and would
	// cut a stream; this response alone has no write deadline.
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	write := func(e signalEventJSON) error {
		body, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", e.ID, e.Kind, body); err != nil {
			return err
		}
		return rc.Flush()
	}

	// Resume (D3): what the client missed, from the window, before the live events.
	if last := strings.TrimSpace(r.Header.Get("Last-Event-ID")); last != "" {
		events, err := s.signalEvents(r.Context(), time.Now().UTC().Add(-signalWindow))
		if err != nil {
			s.cfg.Logf("api: stream resume: %v", err)
		}
		start := 0
		for i, e := range events {
			if e.ID == last {
				start = i + 1
				break
			}
		}
		for _, e := range events[start:] {
			if !filter.match(e) {
				continue
			}
			at := time.Now().UTC()
			e.EmittedAt = &at
			if write(e) != nil {
				return
			}
		}
	}
	_, _ = fmt.Fprint(w, ": connected\n\n")
	_ = rc.Flush()

	heartbeat := time.NewTicker(signalHeartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case e, open := <-sub.ch:
			if !open {
				return
			}
			if write(e) != nil {
				return
			}
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			if rc.Flush() != nil {
				return
			}
		}
	}
}
