package api

// The collapse_entry and collapse_exit events of GET /feed.atom and GET /stream.
//
// They are computed by the same domain.CollapseEvents that /history runs, over the
// same whole series, so the feed and the timeline give the same brackets
// (docs/methodology/13-collapse-timeline.md section 11.2, DEC-030 point 9).
//
// WHY THIS FILE KEEPS STATE. The first version (PR #17) read every whole series
// from the store on every feed request and every stream poll. On production on
// 3 December 2026 every one of the 85 monitored assets had a CRITICAL reading, so
// that read was the whole metrics table, about 1.1 GB, every 15 seconds while a
// stream was open, and it was reverted (PR #23). The tracker below keeps each
// series in memory and asks the store only for readings past the last one it
// holds. Between two scan rounds that is nothing; after one it is a reading per
// asset. The rule still runs over the whole series. Only the read is incremental.
//
// It is the per-asset state the first version's comment rejected, and it is
// accepted now for a measured reason rather than a preference. It stays honest by
// being rebuilt from the store every collapseRebuildInterval, so a reading stored
// out of ledger order, which the scanner never writes today, is picked up within
// that interval rather than never. The API still writes nothing.

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

// collapseRebuildInterval is how often the tracker drops what it holds and reads
// every series again. An index-only read of every series; see HorizonSeriesAfter.
const collapseRebuildInterval = 6 * time.Hour

type trackedSeries struct {
	asset    store.Asset
	readings []domain.SeriesReading
	events   []signalEventJSON
}

// collapseTracker holds every primary pair's horizon series and its published
// collapse events. One per Server; the feed and the stream share it, so the store
// sees at most one read per signalPollInterval whatever the traffic.
type collapseTracker struct {
	mu sync.Mutex
	// marks is the last ledger read for every asset, primary pair or not, so an
	// asset whose events are not published is not read whole on every refresh.
	marks  map[int]uint32
	series map[int]*trackedSeries
	// brackets caches the stored readings events name. A stored reading never
	// changes, so an entry is only ever dropped, at a rebuild, never refreshed.
	brackets  map[store.SeriesKey]store.SignalReading
	events    []signalEventJSON
	checkedAt time.Time
	rebuiltAt time.Time
}

// collapseEvents returns every collapse_entry and collapse_exit of the primary
// pairs, refreshing from the store when the last refresh is older than
// signalPollInterval. The events are copied out, because the stream stamps
// emittedAt on its own copies.
func (s *Server) collapseEvents(ctx context.Context) ([]signalEventJSON, error) {
	t := &s.collapses
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.series != nil && time.Since(t.checkedAt) < signalPollInterval {
		return append([]signalEventJSON(nil), t.events...), nil
	}
	if err := t.refresh(ctx, s.cfg.Reader); err != nil {
		return nil, err
	}
	return append([]signalEventJSON(nil), t.events...), nil
}

// refresh reads what the tracker has not seen and recomputes the events of every
// series that grew. Nothing is committed until every read has succeeded, so a
// failed refresh leaves the last good state in place and the next one retries.
func (t *collapseTracker) refresh(ctx context.Context, r Reader) error {
	now := time.Now()
	rebuild := t.series == nil || now.Sub(t.rebuiltAt) >= collapseRebuildInterval

	marks := map[int]uint32{}
	if !rebuild {
		for id, seq := range t.marks {
			marks[id] = seq
		}
	}
	tails, err := r.HorizonSeriesAfter(ctx, domain.MethodologyVersion, marks)
	if err != nil {
		return err
	}

	// The next state, built beside the current one.
	series := map[int]*trackedSeries{}
	if !rebuild {
		for id, ts := range t.series {
			series[id] = ts
		}
	}
	primary := domain.GlobalQuote()
	changed := map[int]*trackedSeries{}
	for _, tail := range tails {
		if n := len(tail.Readings); n > 0 {
			marks[tail.Asset.ID] = tail.Readings[n-1].LedgerSeq
		}
		// Only the primary pair is published: the event id is keyed by the asset
		// and not the pair (see signalEvents).
		if !tail.Asset.Quote.Equal(primary) {
			continue
		}
		next := &trackedSeries{asset: tail.Asset}
		if prev, ok := series[tail.Asset.ID]; ok {
			next.readings = append(append(make([]domain.SeriesReading, 0, len(prev.readings)+len(tail.Readings)), prev.readings...), tail.Readings...)
		} else {
			next.readings = tail.Readings
		}
		series[tail.Asset.ID] = next
		changed[tail.Asset.ID] = next
	}

	// The rule over each grown series, and the bracket readings its events name.
	computed := map[int][]domain.CollapseEvent{}
	brackets := t.brackets
	if rebuild || brackets == nil {
		brackets = map[store.SeriesKey]store.SignalReading{}
	}
	var missing []store.SeriesKey
	for _, id := range sortedIDs(changed) {
		events := domain.CollapseEvents(changed[id].readings, domain.DefaultCollapseRule)
		computed[id] = events
		for _, e := range events {
			for _, seq := range bracketLedgers(e) {
				k := store.SeriesKey{AssetID: id, LedgerSeq: seq}
				if _, ok := brackets[k]; !ok {
					if old, ok := t.brackets[k]; ok {
						brackets[k] = old
						continue
					}
					missing = append(missing, k)
				}
			}
		}
	}
	if len(missing) > 0 {
		got, err := r.SignalReadings(ctx, domain.MethodologyVersion, missing)
		if err != nil {
			return err
		}
		for _, k := range missing {
			reading, ok := got[k]
			if !ok {
				return fmt.Errorf("api: collapse events: asset %d ledger %d is in the series and not in the store", k.AssetID, k.LedgerSeq)
			}
			brackets[k] = reading
		}
	}
	for _, id := range sortedIDs(changed) {
		changed[id].events = collapseSignals(changed[id].asset, computed[id], brackets)
	}

	// Commit.
	t.marks, t.series, t.brackets = marks, series, brackets
	all := []signalEventJSON{}
	for _, id := range sortedIDs(series) {
		all = append(all, series[id].events...)
	}
	t.events = all
	t.checkedAt = now
	if rebuild {
		t.rebuiltAt = now
	}
	return nil
}

func sortedIDs(m map[int]*trackedSeries) []int {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

// bracketLedgers are the readings an event's published entry and exit name: each
// marker's after and at, and the reading at which the exit qualifies.
func bracketLedgers(e domain.CollapseEvent) []uint32 {
	out := []uint32{e.Entry.At.LedgerSeq}
	if e.Entry.After != nil {
		out = append(out, e.Entry.After.LedgerSeq)
	}
	if e.Exit != nil && e.ExitQualified != nil {
		out = append(out, e.Exit.At.LedgerSeq, e.ExitQualified.LedgerSeq)
		if e.Exit.After != nil {
			out = append(out, e.Exit.After.LedgerSeq)
		}
	}
	return out
}

// collapseSignals turns one series' events into collapse_entry and collapse_exit
// events. An entry is announced at the reading that opens the event and an exit at
// the reading at which it qualifies; each carries its marker's `after` and `at` as
// `earlier` and `later` (13-collapse-timeline.md section 11.2). An entry that is
// openAtStart has no reading before it, so its `earlier` is null.
func collapseSignals(a store.Asset, events []domain.CollapseEvent, brackets map[store.SeriesKey]store.SignalReading) []signalEventJSON {
	reading := func(seq uint32) store.SignalReading {
		return brackets[store.SeriesKey{AssetID: a.ID, LedgerSeq: seq}]
	}
	event := func(kind string, m domain.CollapseMarker, known store.SignalReading, wire collapseEventJSON) signalEventJSON {
		at := reading(m.At.LedgerSeq)
		out := signalEventJSON{
			ID:                 signalID(a.Base, domain.DataSourceHorizon, domain.MethodologyVersion, at.LedgerSeq, kind),
			Kind:               kind,
			Asset:              asset(a.Base),
			DataSource:         domain.DataSourceHorizon,
			MethodologyVersion: domain.MethodologyVersion,
			Later:              signalReading(at.TransitionReading),
			Flags:              flagsOrEmpty(at.Flags),
			CollapseEvent:      &wire,
			closedAt:           known.LedgerClosedAt,
			knownAt:            known.ComputedAt,
		}
		if m.After != nil {
			earlier := signalReading(reading(m.After.LedgerSeq).TransitionReading)
			out.Earlier = &earlier
		}
		return out
	}

	var out []signalEventJSON
	for _, e := range events {
		wire := collapseEvent(e)
		out = append(out, event(kindCollapseEntry, e.Entry, reading(e.Entry.At.LedgerSeq), wire))
		if e.Exit != nil && e.ExitQualified != nil {
			out = append(out, event(kindCollapseExit, *e.Exit, reading(e.ExitQualified.LedgerSeq), wire))
		}
	}
	return out
}
