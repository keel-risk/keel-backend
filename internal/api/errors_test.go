package api

// Regression tests for error handling and rate limits on the public endpoints,
// SOW 2 Week 4. They hold every route to the contract's Error schema at once,
// so a new route or a new code that drifts from it fails here rather than in a
// client.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Keel-Official/keel-backend/internal/store"
)

// contractErrorCodes reads the enum of Error.error.code from the contract, so
// the test follows the contract rather than a copy of it.
func contractErrorCodes(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open("../../docs/api/keel-openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	codes := map[string]bool{}
	var inError, inEnum bool
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "    Error:":
			inError = true
		case inError && strings.TrimSpace(line) == "enum:":
			inEnum = true
		case inEnum && strings.HasPrefix(strings.TrimSpace(line), "- "):
			codes[strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))] = true
		case inEnum:
			if len(codes) == 0 {
				t.Fatal("the contract's Error enum is empty")
			}
			return codes
		}
	}
	t.Fatal("the contract's Error schema was not found")
	return nil
}

// codeInternal is the code of every 500. The contract gained it in 1.16.0; until
// then this test allowed it as a named exception, which is gone with the gap.
const codeInternal = "INTERNAL"

// checkErrorBody holds one response to the contract's Error schema: JSON, an
// `error` object and nothing else at the top, a code from the enum, a message,
// and no member beyond code, message and detail.
func checkErrorBody(t *testing.T, label string, rec *httptest.ResponseRecorder, codes map[string]bool) string {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s: Content-Type = %q, want JSON", label, ct)
		return ""
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &top); err != nil {
		t.Errorf("%s: not JSON: %v: %s", label, err, rec.Body.String())
		return ""
	}
	if len(top) != 1 || top["error"] == nil {
		t.Errorf("%s: top level members = %v, want only error", label, sortedKeysRaw(top))
		return ""
	}
	var e map[string]json.RawMessage
	if err := json.Unmarshal(top["error"], &e); err != nil {
		t.Errorf("%s: error is not an object: %s", label, top["error"])
		return ""
	}
	for k := range e {
		if k != "code" && k != "message" && k != "detail" {
			t.Errorf("%s: error carries %q, which the contract does not define", label, k)
		}
	}
	var code, message string
	_ = json.Unmarshal(e["code"], &code)
	_ = json.Unmarshal(e["message"], &message)
	if message == "" {
		t.Errorf("%s: no message", label)
	}
	if !codes[code] {
		t.Errorf("%s: code %q (HTTP %d) is not in the contract's enum %v", label, code, rec.Code, sortedSet(codes))
	}
	// INTERNAL and HTTP 500 go together, both ways (contract 1.16.0).
	if (code == codeInternal) != (rec.Code == http.StatusInternalServerError) {
		t.Errorf("%s: code %s with HTTP %d; INTERNAL is the code of a 500 and of nothing else", label, code, rec.Code)
	}
	return code
}

func sortedKeysRaw(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return sortedStrings(out)
}

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return sortedStrings(out)
}

func sortedStrings(s []string) []string {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
	return s
}

// Every refusal on every public route is the contract's Error, with the status
// and code its route documents.
func TestEveryRefusalIsTheContractError(t *testing.T) {
	codes := contractErrorCodes(t)
	ustry := "USTRY:" + testUSTRY.Issuer
	f := &fakeReader{pairs: map[string][]store.Asset{"USTRY|" + testUSTRY.Issuer: {ustryPair(7)}}}
	h := newTestServer(t, f)

	cases := []struct {
		path   string
		status int
		code   string
	}{
		{"/nope", http.StatusNotFound, codeAssetNotMonitored},
		{"/assets?band=PURPLE", http.StatusBadRequest, codeInvalidRange},
		{"/assets?limit=0", http.StatusBadRequest, codeInvalidRange},
		{"/assets?offset=-1", http.StatusBadRequest, codeInvalidRange},
		{"/asset/not-an-asset/depth", http.StatusBadRequest, codeInvalidAssetID},
		{"/asset/ZZZ:" + testUSTRY.Issuer + "/depth", http.StatusNotFound, codeAssetNotMonitored},
		{"/asset/not-an-asset/history", http.StatusBadRequest, codeInvalidAssetID},
		{"/asset/" + ustry + "/history?from=10", http.StatusBadRequest, codeInvalidRange},
		{"/asset/" + ustry + "/history?from=20&to=10", http.StatusBadRequest, codeInvalidRange},
		{"/asset/" + ustry + "/history?from=1&to=99999999", http.StatusBadRequest, codeInvalidRange},
		{"/asset/" + ustry + "/history?limit=0", http.StatusBadRequest, codeInvalidRange},
		{"/asset/" + ustry + "/history?resolution=week", http.StatusBadRequest, codeInvalidRange},
		{"/asset/" + ustry + "/history?source=guess", http.StatusBadRequest, codeInvalidRange},
		{"/feed.atom?kind=everything", http.StatusBadRequest, codeInvalidRange},
		{"/feed.atom?asset=not-an-asset", http.StatusBadRequest, codeInvalidAssetID},
		{"/feed.atom?asset=ZZZ:" + testUSTRY.Issuer, http.StatusNotFound, codeAssetNotMonitored},
		{"/stream?kind=everything", http.StatusBadRequest, codeInvalidRange},
		{"/stream?asset=not-an-asset", http.StatusBadRequest, codeInvalidAssetID},
		{"/stream?asset=ZZZ:" + testUSTRY.Issuer, http.StatusNotFound, codeAssetNotMonitored},
	}
	for _, c := range cases {
		rec := get(t, h, BasePath+c.path)
		if rec.Code != c.status {
			t.Errorf("%s: status = %d, want %d: %s", c.path, rec.Code, c.status, rec.Body.String())
			continue
		}
		if got := checkErrorBody(t, c.path, rec, codes); got != "" && got != c.code {
			t.Errorf("%s: code = %s, want %s", c.path, got, c.code)
		}
	}
}

// A storage failure on any route is a 500 in the Error shape, and its message
// never carries the failure, which goes to the log.
func TestEveryStorageFailureIsA500ThatLeaksNothing(t *testing.T) {
	codes := contractErrorCodes(t)
	secret := errors.New(`pq: relation "metrics" does not exist at 10.0.0.5:5432`)
	f := &fakeReader{err: secret}
	h := newTestServer(t, f)

	for _, path := range []string{
		"/assets",
		"/asset/USTRY:" + testUSTRY.Issuer + "/depth",
		"/asset/USTRY:" + testUSTRY.Issuer + "/history",
		"/feed.atom",
		"/feed.atom?asset=USTRY:" + testUSTRY.Issuer,
		"/stream?asset=USTRY:" + testUSTRY.Issuer,
	} {
		rec := get(t, h, BasePath+path)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d, want 500: %s", path, rec.Code, rec.Body.String())
			continue
		}
		if code := checkErrorBody(t, path, rec, codes); code != codeInternal {
			t.Errorf("%s: code = %s, want %s", path, code, codeInternal)
		}
		if body := rec.Body.String(); strings.Contains(body, "relation") || strings.Contains(body, "10.0.0.5") {
			t.Errorf("%s: the storage error reached the client: %s", path, body)
		}
	}
}

// The API changes nothing, so a method other than GET reaches no handler: it is
// answered as an unknown endpoint, in JSON, and never with an HTML page.
func TestNonGetMethodsReachNoHandler(t *testing.T) {
	codes := contractErrorCodes(t)
	h := newTestServer(t, &fakeReader{})
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		for _, path := range []string{"/health", "/assets", "/feed.atom", "/stream", "/exposures"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(m, BasePath+path, strings.NewReader("{}")))
			label := m + " " + path
			if rec.Code < 400 {
				t.Errorf("%s: status = %d, want a refusal", label, rec.Code)
				continue
			}
			checkErrorBody(t, label, rec, codes)
		}
	}
}

// A stream refused at the cap is a 429 in the contract's RateLimited form, with
// Retry-After, and never an event stream (D5). The total cap is checked here;
// the per-address cap is TestStreamCapsPerAddress.
func TestStreamAtTheTotalCapIsRateLimited(t *testing.T) {
	codes := contractErrorCodes(t)
	s, h := signalServer(t, &fakeReader{})
	var subs []*subscriber
	t.Cleanup(func() {
		for _, sub := range subs {
			s.signals.unsubscribe(sub)
		}
	})
	for i := 0; i < signalStreamsTotal; i++ {
		sub, ok := s.signals.subscribe(fmt.Sprintf("198.51.%d.%d", i/250, i%250), signalFilter{})
		if !ok {
			t.Fatalf("stream %d refused under the total cap", i+1)
		}
		subs = append(subs, sub)
	}

	req := httptest.NewRequest(http.MethodGet, BasePath+"/stream", nil)
	req.Header.Set("CF-Connecting-IP", "192.0.2.99")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("a 429 carries no Retry-After, which the contract's RateLimited response declares")
	}
	if code := checkErrorBody(t, "stream at the total cap", rec, codes); code != codeRateLimited {
		t.Errorf("code = %s, want %s", code, codeRateLimited)
	}
}

// The request limit lives in nginx (decision sheet of Deliverable 3, F1), so
// the 429 a client most often sees is written by nginx and not by this package.
// This reads the prepared config and holds its body to the contract the same way:
// the rate the contract states, a JSON body in the Error shape, and Retry-After.
// It proves the FILE, not the host: what /etc/nginx loads is Al's to keep in step.
func TestNginxRateLimitIsTheContractsRateLimited(t *testing.T) {
	codes := contractErrorCodes(t)
	raw, err := os.ReadFile("../../scripts/deploy/nginx-keel.conf")
	if err != nil {
		t.Fatal(err)
	}
	conf := string(raw)

	if !regexp.MustCompile(`limit_req_zone \S+ zone=keel_api:\S+ rate=60r/m;`).MatchString(conf) {
		t.Error("the limit is not 60 requests a minute, which the contract's RateLimited response states")
	}
	for _, want := range []string{"limit_req_status 429;", "error_page 429 = @keel_rate_limited;"} {
		if !strings.Contains(conf, want) {
			t.Errorf("nginx-keel.conf lacks %q", want)
		}
	}

	start := strings.Index(conf, "location @keel_rate_limited {")
	if start < 0 {
		t.Fatal("no @keel_rate_limited location")
	}
	block := conf[start : start+strings.Index(conf[start:], "\n    }")]
	if !strings.Contains(block, "default_type application/json;") {
		t.Error("the 429 body is not served as JSON")
	}
	if !regexp.MustCompile(`add_header Retry-After \d+ always;`).MatchString(block) {
		t.Error("the 429 carries no Retry-After")
	}
	m := regexp.MustCompile(`return 429 '([^']*)';`).FindStringSubmatch(block)
	if m == nil {
		t.Fatal("no `return 429` body")
	}
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/json")
	rec.WriteHeader(http.StatusTooManyRequests)
	_, _ = rec.Body.Write(bytes.TrimSpace([]byte(m[1])))
	if code := checkErrorBody(t, "nginx 429", rec, codes); code != codeRateLimited {
		t.Errorf("nginx 429 code = %s, want %s", code, codeRateLimited)
	}
}
