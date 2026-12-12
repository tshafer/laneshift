package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPercentileNearestRank(t *testing.T) {
	v := make([]float64, 100)
	for i := range v {
		v[i] = float64(i + 1)
	}
	for p, want := range map[float64]float64{50: 50, 95: 95, 99: 99, 100: 100, 1: 1} {
		if got := percentile(v, p); got != want {
			t.Errorf("p%v = %v, want %v", p, got, want)
		}
	}
	if percentile([]float64{7}, 99) != 7 || percentile(nil, 50) != 0 {
		t.Error("edge cases")
	}
	l := summarize([]float64{4, 1, 3, 2})
	if l.Min != 1 || l.Max != 4 || l.Mean != 2.5 || l.P50 != 2 {
		t.Errorf("%+v", l)
	}
}

// A fake "proxy" that stamps the answering lane and sleeps a known time, so the
// harness can be checked against ground truth.
func fakeProxy(delay time.Duration, lane string, status int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.Header().Set("X-Laneshift-Lane", lane)
		w.WriteHeader(status)
		fmt.Fprint(w, `{"products":[1,2,3]}`)
	}))
}

func TestRunCellMeasuresKnownLatency(t *testing.T) {
	s := fakeProxy(20*time.Millisecond, "rust", 200)
	defer s.Close()
	r, err := runCell(context.Background(), cell{Lane: "rust", Via: "proxy", URL: s.URL, Concurrency: 4}, 100*time.Millisecond, time.Second, "rust")
	if err != nil {
		t.Fatal(err)
	}
	// 4 workers x ~20ms => at most ~200 rps, and no request can be faster than the sleep
	if r.LatencyMS.Min < 19 || r.LatencyMS.P50 < 19 || r.LatencyMS.P99 > 200 || r.RPS < 80 || r.RPS > 205 || r.Errors != 0 ||
		r.BytesPerResp != 20 || r.ServedBy != "rust" || r.Requests < 80 {
		t.Errorf("%+v", r)
	}
	if r.LatencyMS.P50 > r.LatencyMS.P95 || r.LatencyMS.P95 > r.LatencyMS.P99 || r.LatencyMS.P99 > r.LatencyMS.Max {
		t.Errorf("percentiles not monotonic: %+v", r.LatencyMS)
	}
}

func TestRunCellRejectsWrongLaneAndBadStatus(t *testing.T) {
	s := fakeProxy(0, "php", 200) // route map sends it to php, we asked for rust
	defer s.Close()
	if _, err := runCell(context.Background(), cell{Lane: "rust", Via: "proxy", URL: s.URL, Concurrency: 1}, 0, 50*time.Millisecond, "rust"); err == nil {
		t.Error("answer from the wrong lane must fail the run")
	}
	bad := fakeProxy(0, "rust", 500)
	defer bad.Close()
	if _, err := runCell(context.Background(), cell{Lane: "rust", Via: "proxy", URL: bad.URL, Concurrency: 1}, 0, 50*time.Millisecond, "rust"); err == nil {
		t.Error("HTTP 500 must fail the run")
	}
	if _, err := runCell(context.Background(), cell{Lane: "rust", Via: "proxy", URL: "http://127.0.0.1:1/", Concurrency: 1}, 0, 50*time.Millisecond, "rust"); err == nil {
		t.Error("unreachable target must fail the run")
	}
}

func TestResultsFileShape(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "results.json")
	os.MkdirAll(filepath.Dir(path), 0o755)
	rep := Report{Schema: 1, Tool: "laneshift-bench", Machine: collectMachine(), Results: []Result{{Lane: "go", Via: "proxy", RPS: 1}}}
	if err := writeJSONAtomic(path, rep); err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	m := back["machine"].(map[string]any)
	if m["os"] == "" || m["logical_cpus"].(float64) < 1 || m["go_version"] == "" {
		t.Errorf("machine info incomplete: %v", m)
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Error("temp file left behind")
	}
}
