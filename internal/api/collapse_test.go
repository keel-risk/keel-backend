package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Keel-Official/keel-backend/internal/domain"
	"github.com/Keel-Official/keel-backend/internal/store"
)

// collapseExample is the contract's HistoryCollapseTimeline example, which is
// series A of testdata/fixtures/collapse-timeline.md. Its points are the input;
// its collapseRule and collapseEvents are what /history must return for them.
type collapseExample struct {
	Points []struct {
		LedgerSeq      uint32      `json:"ledgerSeq"`
		LedgerClosedAt time.Time   `json:"ledgerClosedAt"`
		Band           domain.Band `json:"band"`
	} `json:"points"`
	CollapseRule   any `json:"collapseRule"`
	CollapseEvents any `json:"collapseEvents"`
}

func loadCollapseExample(t *testing.T) (collapseExample, []store.Metric) {
	t.Helper()
	raw, err := os.ReadFile("../../docs/api/mocks/history-collapse-timeline.json")
	if err != nil {
		t.Fatal(err)
	}
	var ex collapseExample
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatal(err)
	}
	rows := make([]store.Metric, 0, len(ex.Points))
	for _, p := range ex.Points {
		m := riskFixture()
		m.Risk.LedgerSeq = p.LedgerSeq
		m.Risk.LedgerClosedAt = p.LedgerClosedAt
		m.Risk.Band = p.Band
		rows = append(rows, m)
	}
	return ex, rows
}

func collapseServer(t *testing.T, rows []store.Metric) http.Handler {
	t.Helper()
	return newTestServer(t, &fakeReader{
		pairs:   map[string][]store.Asset{"USTRY|" + testUSTRY.Issuer: {ustryPair(7)}},
		history: map[int][]store.Metric{7: rows},
	})
}

type collapseBody struct {
	CollapseRule   any `json:"collapseRule"`
	CollapseEvents any `json:"collapseEvents"`
}

// The four events of the contract's example, member for member. The example was
// written from the fixture before this code, and the fixture was verified by hand.
func TestHistoryCollapseEventsAreTheContractExample(t *testing.T) {
	ex, rows := loadCollapseExample(t)
	rec := get(t, collapseServer(t, rows), BasePath+"/asset/"+ustryID+"/history")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var got collapseBody
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.CollapseRule, ex.CollapseRule) {
		t.Errorf("collapseRule = %v, want %v", got.CollapseRule, ex.CollapseRule)
	}
	if !reflect.DeepEqual(got.CollapseEvents, ex.CollapseEvents) {
		g, _ := json.MarshalIndent(got.CollapseEvents, "", "  ")
		w, _ := json.MarshalIndent(ex.CollapseEvents, "", "  ")
		t.Errorf("collapseEvents differ from the contract example\n got: %s\nwant: %s", g, w)
	}
}

// A window returns the events whose extent overlaps it, computed over the WHOLE
// series (13-collapse-timeline.md section 9). A window inside E2 (A12 to A13)
// returns E2 with its entry bracket at A9 and A10, outside the window, and not as
// openAtStart; a window between E1's exit and its qualifying reading (the
// fixture's W2) returns nothing, although no reading inside it is CRITICAL.
func TestHistoryCollapseEventsAreComputedOverTheWholeSeries(t *testing.T) {
	_, rows := loadCollapseExample(t)
	h := collapseServer(t, rows)

	var inside struct {
		CollapseEvents []collapseEventJSON `json:"collapseEvents"`
	}
	decodeBody(t, get(t, h, BasePath+"/asset/"+ustryID+"/history?from=103060&to=103240&resolution=hour"), &inside)
	if len(inside.CollapseEvents) != 1 {
		t.Fatalf("got %d events, want E2 alone", len(inside.CollapseEvents))
	}
	e := inside.CollapseEvents[0]
	if e.OpenAtStart || e.Entry.AfterLedgerSeq == nil || *e.Entry.AfterLedgerSeq != 101440 || e.Entry.AtLedgerSeq != 101620 {
		t.Errorf("E2 entry = %+v, openAtStart %t; want after 101440, at 101620", e.Entry, e.OpenAtStart)
	}

	if got := member(t, get(t, h, BasePath+"/asset/"+ustryID+"/history?from=100900&to=101260&resolution=hour"), "collapseEvents"); got != "[]" {
		t.Errorf("W2 collapseEvents = %s, want []", got)
	}
}

// No events is an empty array, never null and never absent (contract 1.14.0).
func TestHistoryCollapseEventsEmptyIsAnArray(t *testing.T) {
	rec := get(t, collapseServer(t, nil), BasePath+"/asset/"+ustryID+"/history")
	if got := member(t, rec, "collapseEvents"); got != "[]" {
		t.Errorf("collapseEvents = %s, want []", got)
	}
	if got := member(t, rec, "collapseRule"); !strings.HasPrefix(got, "{") {
		t.Errorf("collapseRule = %s, want an object", got)
	}
}

// member returns one top level member of a JSON body, compacted.
func member(t *testing.T, rec *httptest.ResponseRecorder, name string) string {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, body[name]); err != nil {
		return "absent"
	}
	return buf.String()
}
