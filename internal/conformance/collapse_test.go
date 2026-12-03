package conformance

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
)

// The collapse timeline conformance test (DEC-030 point 10, section 5).
//
// THE TEST READS THE FIXTURES' OWN TABLES. Both files were verified by hand by Al
// on 3 December 2026, and every number this test compares against is parsed out
// of them at run time: the readings, the expected events, the extents and the
// windows. Nothing is transcribed into Go. A transcription is a second copy of
// the expected values written by the same hand as the code, which is the one
// thing testdata/fixtures/ exists to rule out, and parsing removes the copy.
//
// Rejected alternative: the pattern of expected.go, constants typed in from the
// fixture. It is readable, and it would put about 120 numbers between Al's
// verification and the test that only Claude had checked.
//
// A label such as A12 or U25 names a reading; its letters name its series. A cell
// that names a reading AND a ledger is checked against the input table, so a
// table that contradicts itself fails here rather than passing quietly.

type collapseFixture struct {
	path string
	// windowSeries are the series every window is sent against. The designed
	// fixture tests its windows against series A, B and C of its first asset and
	// says so; series D is a second asset and no window is tested against it.
	windowSeries []string
}

var collapseFixtures = []collapseFixture{
	{path: "../../testdata/fixtures/collapse-timeline.md", windowSeries: []string{"A", "B", "C"}},
	{path: "../../testdata/fixtures/collapse-timeline-ustry.md", windowSeries: []string{"U"}},
}

func TestCollapseTimelineFixtures(t *testing.T) {
	for _, fx := range collapseFixtures {
		t.Run(fx.path[strings.LastIndex(fx.path, "/")+1:], func(t *testing.T) {
			doc := parseCollapseFixture(t, fx.path)

			// Events, series by series, in the order the fixture lists them.
			computed := map[string][]domain.CollapseEvent{}
			for _, s := range doc.seriesOrder {
				computed[s] = domain.CollapseEvents(doc.series[s], domain.DefaultCollapseRule)
			}
			ids := map[string]string{} // series + entry At label -> event id
			for _, s := range doc.seriesOrder {
				want := doc.eventsOf(s)
				got := computed[s]
				if len(got) != len(want) {
					t.Errorf("series %s: %d events, want %d (%s)", s, len(got), len(want), eventIDs(want))
					continue
				}
				for i, w := range want {
					compareEvent(t, doc, w, got[i])
					ids[s+"/"+w.entryAt] = w.id
				}
			}
			if len(doc.events) == 0 {
				t.Fatal("no expected events were parsed")
			}

			// Extents.
			for _, x := range doc.extents {
				w := doc.event(t, x.id)
				got := findEvent(computed[w.series], doc, w.entryAt)
				if got == nil {
					continue // reported above
				}
				if got.ExtentStart() != doc.ledgerOf(t, x.from) || got.ExtentEnd != doc.ledgerOf(t, x.to) {
					t.Errorf("%s extent = %d to %d, want %s to %s", x.id, got.ExtentStart(), got.ExtentEnd, x.from, x.to)
				}
			}
			// Every extent the fixture lists is compared. The designed fixture lists
			// none for E10: series D was added after its extent table and is tested
			// against no window.
			if len(doc.extents) == 0 {
				t.Fatal("no extents were parsed")
			}

			// Windows: the union over the window series.
			if len(doc.windows) == 0 {
				t.Fatal("no windows were parsed")
			}
			for _, win := range doc.windows {
				var returned []string
				for _, s := range fx.windowSeries {
					for _, e := range computed[s] {
						if e.Overlaps(win.from, win.to) {
							returned = append(returned, ids[s+"/"+doc.labelAt(s, e.Entry.At.LedgerSeq)])
						}
					}
				}
				slices.Sort(returned)
				if strings.Join(returned, ",") != strings.Join(win.want, ",") {
					t.Errorf("%s (%d to %d) returned [%s], want [%s]", win.id, win.from, win.to,
						strings.Join(returned, ","), strings.Join(win.want, ","))
				}
			}
		})
	}
}

func compareEvent(t *testing.T, doc *collapseDoc, w expectedEvent, got domain.CollapseEvent) {
	t.Helper()
	label := func(r *domain.SeriesReading) string {
		if r == nil {
			return "absent"
		}
		return doc.labelAt(w.series, r.LedgerSeq)
	}
	var exitAfter, exitAt *domain.SeriesReading
	if got.Exit != nil {
		exitAfter, exitAt = got.Exit.After, &got.Exit.At
	}
	gap := "null"
	if got.LongestGap != nil {
		gap = strconv.FormatInt(int64(*got.LongestGap/time.Second), 10)
	}
	fields := []struct{ name, got, want string }{
		{"openAtStart", strconv.FormatBool(got.OpenAtStart), w.openAtStart},
		{"entry after", label(got.Entry.After), w.entryAfter},
		{"entry at", label(&got.Entry.At), w.entryAt},
		{"exit after", label(exitAfter), w.exitAfter},
		{"exit at", label(exitAt), w.exitAt},
		{"ongoing", strconv.FormatBool(got.Ongoing), w.ongoing},
		{"qualifies at", label(got.ExitQualified), w.qualifiesAt},
		{"longestGap", gap, w.longestGap},
		{"longGap", strconv.FormatBool(got.LongGapInside), w.longGap},
	}
	for _, f := range fields {
		if f.got != f.want {
			t.Errorf("%s %s = %s, want %s", w.id, f.name, f.got, f.want)
		}
	}
}

func findEvent(events []domain.CollapseEvent, doc *collapseDoc, entryAt string) *domain.CollapseEvent {
	for i := range events {
		if events[i].Entry.At.LedgerSeq == doc.readings[entryAt].LedgerSeq {
			return &events[i]
		}
	}
	return nil
}

func eventIDs(es []expectedEvent) string {
	ids := make([]string, len(es))
	for i, e := range es {
		ids[i] = e.id
	}
	return strings.Join(ids, ",")
}

// ---------------------------------------------------------------- the parser

type expectedEvent struct {
	id, series                                          string
	openAtStart, entryAfter, entryAt, exitAfter, exitAt string
	ongoing, qualifiesAt, longestGap, longGap           string
}

type expectedExtent struct{ id, from, to string }

type expectedWindow struct {
	id       string
	from, to uint32
	want     []string
}

type collapseDoc struct {
	readings    map[string]domain.SeriesReading // label -> reading
	series      map[string][]domain.SeriesReading
	seriesOrder []string
	labels      map[string]string // series/ledger -> label
	events      []expectedEvent
	extents     []expectedExtent
	windows     []expectedWindow
}

func (d *collapseDoc) eventsOf(series string) []expectedEvent {
	var out []expectedEvent
	for _, e := range d.events {
		if e.series == series {
			out = append(out, e)
		}
	}
	return out
}

func (d *collapseDoc) event(t *testing.T, id string) expectedEvent {
	t.Helper()
	for _, e := range d.events {
		if e.id == id {
			return e
		}
	}
	t.Fatalf("event %s is named but not in the expected events table", id)
	return expectedEvent{}
}

func (d *collapseDoc) labelAt(series string, ledger uint32) string {
	if l, ok := d.labels[fmt.Sprintf("%s/%d", series, ledger)]; ok {
		return l
	}
	return fmt.Sprintf("ledger %d", ledger)
}

func (d *collapseDoc) ledgerOf(t *testing.T, label string) uint32 {
	t.Helper()
	r, ok := d.readings[label]
	if !ok {
		t.Fatalf("reading %s is named but not in an input table", label)
	}
	return r.LedgerSeq
}

func parseCollapseFixture(t *testing.T, path string) *collapseDoc {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	doc := &collapseDoc{
		readings: map[string]domain.SeriesReading{},
		series:   map[string][]domain.SeriesReading{},
		labels:   map[string]string{},
	}
	for _, tbl := range markdownTables(string(body)) {
		col := func(names ...string) int {
			for i, h := range tbl.header {
				for _, n := range names {
					if h == n {
						return i
					}
				}
			}
			return -1
		}
		switch {
		case col("Reading") == 0 && col("Band") > 0:
			ledger, tm, band := col("Ledger"), col("Time", "Time (UTC)"), col("Band")
			for _, row := range tbl.rows {
				doc.addReading(t, row[0], row[ledger], row[tm], row[band])
			}
		case col("Event") == 0 && col("openAtStart") > 0:
			for _, row := range tbl.rows {
				doc.addEvent(t, tbl, row)
			}
		case col("Event") == 0 && len(tbl.header) == 3:
			for _, row := range tbl.rows {
				doc.extents = append(doc.extents, expectedExtent{
					id: row[0], from: doc.cellLabel(t, row[1]), to: doc.cellLabel(t, row[2]),
				})
			}
		case col("Window") == 0:
			for _, row := range tbl.rows {
				w := expectedWindow{id: row[0], from: firstUint(t, row[1]), to: firstUint(t, row[2])}
				if row[3] != "none" {
					for _, id := range strings.Split(row[3], ",") {
						w.want = append(w.want, strings.TrimSpace(id))
					}
					slices.Sort(w.want)
				}
				doc.windows = append(doc.windows, w)
			}
		}
	}
	return doc
}

func (d *collapseDoc) addReading(t *testing.T, label, ledger, at, band string) {
	t.Helper()
	seq, err := strconv.ParseUint(ledger, 10, 32)
	if err != nil {
		t.Fatalf("%s: ledger %q: %v", label, ledger, err)
	}
	closed, err := time.Parse(time.RFC3339, at)
	if err != nil {
		// The designed fixture's synthetic day gives only the time of day. The
		// date is arbitrary and the same for every reading of the file.
		closed, err = time.Parse("2006-01-02 15:04", "2026-01-01 "+at)
		if err != nil {
			t.Fatalf("%s: time %q: %v", label, at, err)
		}
	}
	r := domain.SeriesReading{LedgerSeq: uint32(seq), LedgerClosedAt: closed, Band: domain.Band(band)}
	s := seriesOf(label)
	if _, ok := d.series[s]; !ok {
		d.seriesOrder = append(d.seriesOrder, s)
	}
	d.readings[label] = r
	d.series[s] = append(d.series[s], r)
	d.labels[fmt.Sprintf("%s/%d", s, r.LedgerSeq)] = label
}

func (d *collapseDoc) addEvent(t *testing.T, tbl markdownTable, row []string) {
	t.Helper()
	cell := func(name string) string {
		for i, h := range tbl.header {
			if h == name {
				return row[i]
			}
		}
		t.Fatalf("expected events table has no %q column", name)
		return ""
	}
	e := expectedEvent{
		id:          row[0],
		openAtStart: cell("openAtStart"),
		entryAfter:  d.cellLabel(t, cell("Entry after")),
		entryAt:     d.cellLabel(t, cell("Entry at")),
		exitAfter:   d.cellLabel(t, cell("Exit after")),
		exitAt:      d.cellLabel(t, cell("Exit at")),
		ongoing:     cell("ongoing"),
		qualifiesAt: d.cellLabel(t, cell("Qualifies at")),
		longestGap:  cell("longestGap (s)"),
		longGap:     cell("longGap"),
	}
	e.series = seriesOf(e.entryAt)
	d.events = append(d.events, e)
}

// cellLabel reads a cell such as "A9 101440 02:00", "U24 65739220" or "absent"
// and returns the reading label. When the cell also names a ledger, it must be
// that reading's ledger in the input table.
func (d *collapseDoc) cellLabel(t *testing.T, cell string) string {
	t.Helper()
	f := strings.Fields(cell)
	if len(f) == 0 || f[0] == "absent" {
		return "absent"
	}
	label := strings.TrimRight(f[0], ",")
	r, ok := d.readings[label]
	if !ok {
		t.Fatalf("cell %q names %s, which is in no input table above it", cell, label)
	}
	if len(f) > 1 {
		if seq, err := strconv.ParseUint(strings.TrimRight(f[1], ","), 10, 32); err == nil && uint32(seq) != r.LedgerSeq {
			t.Fatalf("cell %q gives %s ledger %d, the input table gives %d", cell, label, seq, r.LedgerSeq)
		}
	}
	return label
}

func seriesOf(label string) string {
	return strings.TrimRight(label, "0123456789")
}

func firstUint(t *testing.T, cell string) uint32 {
	t.Helper()
	f := strings.Fields(cell)
	if len(f) == 0 {
		t.Fatalf("empty window bound")
	}
	v, err := strconv.ParseUint(f[0], 10, 32)
	if err != nil {
		t.Fatalf("window bound %q: %v", cell, err)
	}
	return uint32(v)
}

type markdownTable struct {
	header []string
	rows   [][]string
}

// markdownTables returns every pipe table in a document: a header line, a
// separator line of dashes, and the rows up to the first line that is not a row.
func markdownTables(doc string) []markdownTable {
	lines := strings.Split(doc, "\n")
	var out []markdownTable
	for i := 0; i+1 < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "|") || !strings.HasPrefix(lines[i+1], "|---") {
			continue
		}
		tbl := markdownTable{header: splitRow(lines[i])}
		j := i + 2
		for ; j < len(lines) && strings.HasPrefix(lines[j], "|"); j++ {
			tbl.rows = append(tbl.rows, splitRow(lines[j]))
		}
		out = append(out, tbl)
		i = j
	}
	return out
}

func splitRow(line string) []string {
	cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}
