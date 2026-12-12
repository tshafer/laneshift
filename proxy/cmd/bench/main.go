// laneshift-bench: runs the same endpoint implemented in PHP, Rust and Go through
// the laneshift proxy (and optionally straight at each lane), and writes real
// measurements to docs/bench/results.json. It needs the demo stack running
// (demo/run.sh) or any proxy + lanes serving the endpoint.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func parseInts(s string) ([]int, error) {
	var out []int
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("bad concurrency %q", p)
		}
		out = append(out, n)
	}
	return out, nil
}

func main() {
	base := flag.String("base", "http://127.0.0.1:8080", "laneshift-proxy base URL")
	cfgPath := flag.String("config", "", "exported route map (config.json); with --direct, lane URLs are read from it")
	php := flag.String("php", "http://127.0.0.1:8000", "PHP lane URL for --direct (an explicit --php beats config php.url)")
	tmpl := flag.String("path", "/lane/{lane}/products", "endpoint path; {lane} becomes php, rust or go")
	lanesF := flag.String("lanes", "php,rust,go", "lanes to measure, in this order")
	concF := flag.String("concurrency", "1,16,64", "comma-separated closed-loop worker counts")
	dur := flag.Duration("duration", 10*time.Second, "measured window per cell")
	warm := flag.Duration("warmup", 2*time.Second, "warmup per cell (discarded)")
	direct := flag.Bool("direct", false, "also measure each lane directly (no proxy) to isolate proxy overhead")
	out := flag.String("out", "docs/bench/results.json", "output file")
	notes := flag.String("notes", "", "free-text note stored in methodology.notes (e.g. how PHP was served)")
	flag.Parse()

	conc, err := parseInts(*concF)
	if err != nil {
		fatal(err)
	}
	lanes := strings.Split(*lanesF, ",")
	laneURL := map[string]string{"php": *php}
	if *cfgPath != "" {
		b, err := os.ReadFile(*cfgPath)
		if err != nil {
			fatal(err)
		}
		var c struct {
			Lanes map[string]struct{ URL string } `json:"lanes"`
			PHP   struct{ URL string }            `json:"php"`
		}
		if err := json.Unmarshal(b, &c); err != nil {
			fatal(fmt.Errorf("%s: %w", *cfgPath, err))
		}
		for n, l := range c.Lanes {
			laneURL[n] = l.URL
		}
		phpSet := false
		flag.Visit(func(f *flag.Flag) { phpSet = phpSet || f.Name == "php" })
		if c.PHP.URL != "" && !phpSet { // an explicit --php beats the exported default
			laneURL["php"] = c.PHP.URL
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	rep := Report{Schema: 1, Tool: "laneshift-bench", GeneratedAt: time.Now().UTC().Format(time.RFC3339), Machine: collectMachine(),
		Commit: sh("git", "rev-parse", "--short", "HEAD")}
	rep.Methodology = Methodology{
		Description: "The same endpoint implemented in each lane, requested through laneshift-proxy (and, when 'direct' rows are present, straight at the lane). " +
			"Every proxied row is verified against the X-Laneshift-Lane response header, so a row is only recorded for the lane that really answered.",
		Endpoint:    *tmpl,
		LoadModel:   "closed loop: N workers each send the next request as soon as the previous response body is fully read, over keep-alive connections",
		WarmupS:     warm.Seconds(),
		DurationS:   dur.Seconds(),
		Concurrency: conc,
		Percentiles: "nearest-rank over every successful request in the measured window; latency = request sent to last body byte",
		Caveats: []string{
			"Load generator, proxy, PHP, Rust, Go, Redis and the database run on one machine and compete for CPU.",
			"Closed-loop load understates tail latency under overload (coordinated omission); compare lanes, do not read these as capacity limits.",
			"Numbers depend on how PHP is served (see notes); `artisan serve` is not PHP-FPM/Octane.",
			"Errors (transport failures and non-2xx) are counted and excluded from latency percentiles.",
		},
		Notes: *notes,
	}

	var cells []cell
	for _, c := range conc {
		for _, l := range lanes {
			path := strings.ReplaceAll(*tmpl, "{lane}", l)
			cells = append(cells, cell{Lane: l, Via: "proxy", URL: strings.TrimRight(*base, "/") + path, Concurrency: c})
			if *direct {
				u, ok := laneURL[l]
				if !ok {
					fatal(fmt.Errorf("--direct needs a URL for lane %q (use --config)", l))
				}
				cells = append(cells, cell{Lane: l, Via: "direct", URL: strings.TrimRight(u, "/") + path, Concurrency: c})
			}
		}
	}
	for i, c := range cells {
		fmt.Fprintf(os.Stderr, "[%d/%d] %-5s via %-6s c=%-3d %s\n", i+1, len(cells), c.Lane, c.Via, c.Concurrency, c.URL)
		r, err := runCell(ctx, c, *warm, *dur, c.Lane)
		if err != nil {
			fatal(err)
		}
		fmt.Fprintf(os.Stderr, "        %9.1f req/s  p50 %.2fms  p95 %.2fms  p99 %.2fms  errors %d\n", r.RPS, r.LatencyMS.P50, r.LatencyMS.P95, r.LatencyMS.P99, r.Errors)
		rep.Results = append(rep.Results, r)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fatal(err)
	}
	if err := writeJSONAtomic(*out, rep); err != nil {
		fatal(err)
	}
	fmt.Fprintln(os.Stderr, "wrote", *out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "laneshift-bench:", err)
	os.Exit(1)
}
