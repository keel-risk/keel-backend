package domain

import "time"

// The collapse timeline of Deliverable 2 (SOW 2): DEC-030, transcribed in
// docs/methodology/13-collapse-timeline.md. Section numbers below are that file's.
//
// THE EXPECTED VALUES CAME FIRST. Both fixtures, testdata/fixtures/collapse-timeline.md
// and testdata/fixtures/collapse-timeline-ustry.md, were verified by hand by Al on
// 3 December 2026 before this file was written, and internal/conformance reads
// their tables directly. When this file and those tables disagree, this file is
// what changes.

// CollapseDefinition is the methodology file that defines a collapse event, sent
// as collapseRule.definition on /history.
const CollapseDefinition = "docs/methodology/13-collapse-timeline.md"

// CollapseRule holds the three constants of section 3. All three are chosen, not
// calibrated (DEC-030 points 4 and 6).
type CollapseRule struct {
	MinCleanReadings int           // N
	MinCleanSpan     time.Duration // T, across the clean readings only
	LongGap          time.Duration // G
}

// DefaultCollapseRule is N = 4, T = 1 hour, G = 1 hour.
var DefaultCollapseRule = CollapseRule{
	MinCleanReadings: 4,
	MinCleanSpan:     time.Hour,
	LongGap:          time.Hour,
}

// SeriesReading is the part of a stored reading the collapse rule reads: where
// it is and its band. Nothing else decides a collapse (section 2).
type SeriesReading struct {
	LedgerSeq      uint32
	LedgerClosedAt time.Time
	Band           Band
}

func (r SeriesReading) collapsed() bool { return r.Band == BandCritical }

// CollapseMarker is a bracket, never a date (section 6): the change happened
// after After and by At. After is nil only on the entry of an openAtStart event.
type CollapseMarker struct {
	After *SeriesReading
	At    SeriesReading
}

// CollapseEvent is one collapse of one series.
type CollapseEvent struct {
	OpenAtStart bool
	Ongoing     bool
	Entry       CollapseMarker
	// Exit and ExitQualified are nil exactly when Ongoing.
	Exit *CollapseMarker
	// ExitQualified is the reading at which the exit condition was first met,
	// which is when the Deliverable 3 feed announces the exit (section 9).
	ExitQualified *SeriesReading
	// LongestGap is the longest interval between consecutive readings inside the
	// event, nil when only one reading lies inside (DEC-003 17.3 point 2).
	LongestGap *time.Duration
	// LongGapInside is LongestGap > G. A long gap is noted, never an exit
	// (section 7).
	LongGapInside bool
	// ExtentEnd is the last ledger of the event's possible extent: the exit's
	// At, or the series' last reading when Ongoing (DEC-003 17.6 point 1, 17.7).
	ExtentEnd uint32
}

// ExtentStart is the first ledger of the event's possible extent: the entry's
// After, or its At under openAtStart (DEC-003 17.6 point 1).
func (e CollapseEvent) ExtentStart() uint32 {
	if e.Entry.After != nil {
		return e.Entry.After.LedgerSeq
	}
	return e.Entry.At.LedgerSeq
}

// Overlaps reports whether the event's possible extent overlaps the window from
// to to. Both bounds are inclusive, as /history's from and to are; neither fixture
// puts a bound on an extent edge, so the fixtures do not decide this.
func (e CollapseEvent) Overlaps(from, to uint32) bool {
	return e.ExtentStart() <= to && e.ExtentEnd >= from
}

// CollapseEvents returns the collapse events of one series, oldest entry first.
//
// The caller passes ONE series (section 1): the stored readings of one asset under
// one data source and one methodology version, ordered by ledger, and all of them,
// never a window or downsampled buckets (section 9). A function cannot check that
// its input is one series, so that is the caller's to keep.
//
// It is a pure function of its arguments.
//
// Rejected alternative: measuring T from the last collapsed reading. It closes
// events sooner, and DEC-030 4.1 item 1 chose the clean readings only, because the
// interval before the first clean reading holds no reading and proves nothing.
func CollapseEvents(series []SeriesReading, rule CollapseRule) []CollapseEvent {
	events := []CollapseEvent{}
	var (
		open      bool
		ev        CollapseEvent
		entryIdx  int // the entry's At
		lastCrit  int // the last collapsed reading of the open event
		runStart  = -1
		runLength int
	)
	for i, r := range series {
		if !open {
			if !r.collapsed() {
				continue
			}
			// Section 4: one collapsed reading opens an event.
			open, entryIdx, lastCrit, runStart, runLength = true, i, i, -1, 0
			ev = CollapseEvent{Entry: CollapseMarker{At: r}}
			if i == 0 {
				ev.OpenAtStart = true // section 8: no After
			} else {
				before := series[i-1]
				ev.Entry.After = &before
			}
			continue
		}

		if r.collapsed() {
			// Section 5.4: a collapsed reading ends the run; the event continues.
			lastCrit, runStart, runLength = i, -1, 0
			continue
		}

		switch {
		case runStart < 0:
			runStart, runLength = i, 1
		case r.LedgerClosedAt.Sub(series[i-1].LedgerClosedAt) > rule.LongGap:
			// Section 5.2: two consecutive clean readings more than G apart.
			// series[i-1] is clean, because the run is not empty.
			runStart, runLength = i, 1
		default:
			runLength++
		}

		// Section 5.3: at least N readings spanning at least T.
		if runLength >= rule.MinCleanReadings &&
			r.LedgerClosedAt.Sub(series[runStart].LedgerClosedAt) >= rule.MinCleanSpan {
			after, at, qualified := series[lastCrit], series[runStart], r
			ev.Exit = &CollapseMarker{After: &after, At: at}
			ev.ExitQualified = &qualified
			ev.ExtentEnd = at.LedgerSeq
			ev.LongestGap, ev.LongGapInside = longestGap(series[entryIdx:runStart+1], rule)
			events = append(events, ev)
			open = false
		}
	}

	if open {
		// Section 8: not closed by the last reading of the series.
		last := series[len(series)-1]
		ev.Ongoing = true
		ev.ExtentEnd = last.LedgerSeq
		ev.LongestGap, ev.LongGapInside = longestGap(series[entryIdx:], rule)
		events = append(events, ev)
	}
	return events
}

// longestGap is section 7 over the readings inside one event, which run from the
// entry's At to the exit's At, or to the series' last reading. The entry bracket
// is outside them.
func longestGap(inside []SeriesReading, rule CollapseRule) (*time.Duration, bool) {
	if len(inside) < 2 {
		return nil, false
	}
	var longest time.Duration
	for i := 1; i < len(inside); i++ {
		if d := inside[i].LedgerClosedAt.Sub(inside[i-1].LedgerClosedAt); d > longest {
			longest = d
		}
	}
	return &longest, longest > rule.LongGap
}
