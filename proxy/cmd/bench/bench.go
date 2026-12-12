package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Everything in the results file is measured here; nothing is a constant.

type Latency struct {
	Min  float64 `json:"min"`
	Mean float64 `json:"mean"`
	P50  float64 `json:"p50"`
	P95  float64 `json:"p95"`
	P99  float64 `json:"p99"`
	Max  float64 `json:"max"`
}

type Result struct {
	Lane          string  `json:"lane"`
	Via           string  `json:"via"` // proxy | direct
	URL           string  `json:"url"`
	Concurrency   int     `json:"concurrency"`
	Requests      int     `json:"requests"` // successful, measured window
	Errors        int     `json:"errors"`   // transport errors + non-2xx
	DurationS     float64 `json:"duration_s"`
	RPS           float64 `json:"rps"`
	BytesPerResp  int64   `json:"bytes_per_response"`
	LatencyMS     Latency `json:"latency_ms"`
	ServedBy      string  `json:"served_by"` // X-Laneshift-Lane the proxy reported (proxy runs)
	ProbeStatus   int     `json:"probe_status"`
	PHPServer     string  `json:"php_server,omitempty"` // X-Laneshift-Php-Server of the probe: which PHP server answered (demo/run.sh sets it)
	FirstErrorMsg string  `json:"first_error,omitempty"`
}

type Machine struct {
	OS        string            `json:"os"`
	Arch      string            `json:"arch"`
	Kernel    string            `json:"kernel,omitempty"`
	CPU       string            `json:"cpu,omitempty"`
	LogicalCP int               `json:"logical_cpus"`
	MemBytes  int64             `json:"memory_bytes,omitempty"`
	GoVersion string            `json:"go_version"`
	Tools     map[string]string `json:"toolchains,omitempty"`
}

type Methodology struct {
	Description string   `json:"description"`
	Endpoint    string   `json:"endpoint"`
	LoadModel   string   `json:"load_model"`
	WarmupS     float64  `json:"warmup_s"`
	DurationS   float64  `json:"duration_s"`
	Concurrency []int    `json:"concurrency"`
	Percentiles string   `json:"percentiles"`
	Caveats     []string `json:"caveats"`
	Notes       string   `json:"notes,omitempty"`
}

type Report struct {
	Schema      int         `json:"schema"`
	Tool        string      `json:"tool"`
	GeneratedAt string      `json:"generated_at"`
	Commit      string      `json:"commit,omitempty"`
	Machine     Machine     `json:"machine"`
	Methodology Methodology `json:"methodology"`
	Results     []Result    `json:"results"`
}

// percentile is nearest-rank on an ascending slice.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	return sorted[rank-1]
}

func summarize(ms []float64) Latency {
	if len(ms) == 0 {
		return Latency{}
	}
	sort.Float64s(ms)
	var sum float64
	for _, v := range ms {
		sum += v
	}
	r := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	return Latency{Min: r(ms[0]), Mean: r(sum / float64(len(ms))), P50: r(percentile(ms, 50)), P95: r(percentile(ms, 95)),
		P99: r(percentile(ms, 99)), Max: r(ms[len(ms)-1])}
}

type probe struct {
	status int
	bytes  int64
	lane   string
	server string
	err    error
}

func doProbe(client *http.Client, url string) probe {
	resp, err := client.Get(url)
	if err != nil {
		return probe{err: err}
	}
	defer resp.Body.Close()
	n, _ := io.Copy(io.Discard, resp.Body)
	return probe{status: resp.StatusCode, bytes: n, lane: resp.Header.Get("X-Laneshift-Lane"), server: resp.Header.Get("X-Laneshift-Php-Server")}
}

type cell struct {
	Lane, Via, URL string
	Concurrency    int
}

// runCell drives `conc` closed-loop keep-alive workers at url: warmup (discarded)
// then a measured window. Latency covers send to last body byte.
func runCell(ctx context.Context, c cell, warmup, dur time.Duration, wantLane string) (Result, error) {
	tr := &http.Transport{MaxIdleConns: c.Concurrency * 2, MaxIdleConnsPerHost: c.Concurrency * 2, DisableCompression: true,
		IdleConnTimeout: 30 * time.Second}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 30 * time.Second}

	res := Result{Lane: c.Lane, Via: c.Via, URL: c.URL, Concurrency: c.Concurrency}
	p := doProbe(client, c.URL)
	res.ProbeStatus, res.ServedBy, res.PHPServer = p.status, p.lane, p.server
	if p.err != nil {
		return res, fmt.Errorf("%s via %s: probe failed: %w", c.Lane, c.Via, p.err)
	}
	if p.status < 200 || p.status > 299 {
		return res, fmt.Errorf("%s via %s: probe got HTTP %d from %s", c.Lane, c.Via, p.status, c.URL)
	}
	if c.Via == "proxy" && p.lane != wantLane { // refuse to publish numbers for the wrong lane
		return res, fmt.Errorf("%s via proxy: answered by lane %q, expected %q (check the route map)", c.Lane, p.lane, wantLane)
	}
	res.BytesPerResp = p.bytes

	type out struct {
		lat    []float64
		errs   int
		first  string
		endsAt time.Time
	}
	phase := func(d time.Duration, record bool) (lat []float64, errs int, first string, elapsed time.Duration) {
		start := time.Now()
		stop := start.Add(d)
		outs := make([]out, c.Concurrency)
		var wg sync.WaitGroup
		for w := 0; w < c.Concurrency; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				o := &outs[w]
				for time.Now().Before(stop) && ctx.Err() == nil {
					t0 := time.Now()
					resp, err := client.Get(c.URL)
					if err == nil {
						_, err = io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						if err == nil && (resp.StatusCode < 200 || resp.StatusCode > 299) {
							err = fmt.Errorf("HTTP %d", resp.StatusCode)
						}
					}
					if err != nil {
						o.errs++
						if o.first == "" {
							o.first = err.Error()
						}
						continue
					}
					if record {
						o.lat = append(o.lat, float64(time.Since(t0).Nanoseconds())/1e6)
					}
				}
				o.endsAt = time.Now()
			}(w)
		}
		wg.Wait()
		var last time.Time
		for _, o := range outs {
			lat = append(lat, o.lat...)
			errs += o.errs
			if first == "" {
				first = o.first
			}
			if o.endsAt.After(last) {
				last = o.endsAt
			}
		}
		return lat, errs, first, last.Sub(start)
	}
	if warmup > 0 {
		phase(warmup, false)
	}
	lat, errs, first, elapsed := phase(dur, true)
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	res.Requests, res.Errors, res.FirstErrorMsg = len(lat), errs, first
	res.DurationS = math.Round(elapsed.Seconds()*1000) / 1000
	if res.Requests == 0 {
		return res, fmt.Errorf("%s via %s c=%d: no successful requests (first error: %s)", c.Lane, c.Via, c.Concurrency, first)
	}
	res.RPS = math.Round(float64(res.Requests)/elapsed.Seconds()*10) / 10
	res.LatencyMS = summarize(lat)
	return res, nil
}

func sh(name string, args ...string) string {
	b, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func collectMachine() Machine {
	m := Machine{OS: runtime.GOOS, Arch: runtime.GOARCH, LogicalCP: runtime.NumCPU(), GoVersion: runtime.Version(), Tools: map[string]string{}}
	m.Kernel = sh("uname", "-sr")
	switch runtime.GOOS {
	case "darwin":
		m.CPU = sh("sysctl", "-n", "machdep.cpu.brand_string")
		m.MemBytes, _ = strconv.ParseInt(sh("sysctl", "-n", "hw.memsize"), 10, 64)
	case "linux":
		if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "model name" {
					m.CPU = strings.TrimSpace(v)
					break
				}
			}
		}
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(l, "MemTotal:") {
					f := strings.Fields(l)
					if len(f) >= 2 {
						kb, _ := strconv.ParseInt(f[1], 10, 64)
						m.MemBytes = kb * 1024
					}
				}
			}
		}
	}
	for tool, args := range map[string][]string{"php": {"-v"}, "rustc": {"--version"}, "go": {"version"}} {
		if v := firstLine(sh(tool, args...)); v != "" {
			m.Tools[tool] = v
		}
	}
	return m
}

func writeJSONAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
