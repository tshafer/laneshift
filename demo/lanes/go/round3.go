package main

// Round 3 on the Go lane: storage (feature 28), broadcasting (feature 28) and cache tags (feature 22).
// Everything the page shows comes from these handlers; nothing is canned.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	laneshift "github.com/tshafer/laneshift/go"
)

type round3 struct {
	*app
	post     func(http.HandlerFunc) http.HandlerFunc // round2.demoPost: requires X-Laneshift-Demo
	st       *laneshift.Storage
	bc       *laneshift.Broadcast
	bcMode   string // "configured" (a real Reverb/Pusher) or "loopback" (this lane receives its own events)
	rc       *laneshift.ResponseCache
	root     string
	loopMu   sync.Mutex
	received []map[string]any
	cfg      *laneshift.Config
}

const (
	diskPublic  = "demo-public"
	diskPrivate = "demo-private"
)

func newRound3(a *app, cfg *laneshift.Config, rc *laneshift.ResponseCache, post func(http.HandlerFunc) http.HandlerFunc, port string) (*round3, error) {
	root := os.Getenv("DEMO_GO_STORAGE")
	if root == "" {
		root = filepath.Join(os.TempDir(), "laneshift-demo-go-storage")
	}
	// Disks come from the exported config when the app defines them; otherwise the demo's own local ones.
	if cfg.Disks == nil {
		cfg.Disks = map[string]laneshift.DiskConfig{}
	}
	if _, ok := cfg.Disks[diskPublic]; !ok {
		cfg.Disks[diskPublic] = laneshift.DiskConfig{Driver: "local", Root: filepath.Join(root, "public"), URL: "/lane/go/files", Visibility: "public"}
	}
	if _, ok := cfg.Disks[diskPrivate]; !ok {
		cfg.Disks[diskPrivate] = laneshift.DiskConfig{Driver: "local", Root: filepath.Join(root, "private"), URL: "/lane/go/private", Visibility: "private"}
	}
	r := &round3{app: a, post: post, st: laneshift.NewStorage(cfg), rc: rc, root: root, cfg: cfg}

	// Broadcasting: a configured Reverb/Pusher if there is one, else this lane plays Reverb for itself
	// (it verifies the signature like Reverb would) so the page can show the full round trip honestly.
	bc, err := laneshift.NewBroadcast(cfg)
	if err == nil {
		r.bc, r.bcMode = bc, "configured"
		return r, nil
	}
	secret := make([]byte, 16)
	rand.Read(secret)
	lc := *cfg
	lc.Broadcast = laneshift.BroadcastConfig{Driver: "pusher", AppID: "demo", Key: "demo-key", Secret: hex.EncodeToString(secret),
		Host: "127.0.0.1", Port: laneshift.FlexString(port), Scheme: "http"}
	r.bc, err = laneshift.NewBroadcast(&lc)
	r.bcMode = "loopback"
	return r, err
}

func (r *round3) disk(req *http.Request) (*laneshift.Disk, string, error) {
	name := req.URL.Query().Get("disk")
	if name == "" {
		name = diskPublic
	}
	d, err := r.st.Disk(name)
	return d, name, err
}

func fail(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"lane": "go", "error": err.Error()})
}

func (r *round3) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /lane/go/round3", r.info)

	// storage
	mux.HandleFunc("GET /lane/go/storage/list", r.list)
	mux.HandleFunc("POST /lane/go/storage/upload", r.post(r.upload))
	mux.HandleFunc("POST /lane/go/storage/delete", r.post(r.remove))
	mux.HandleFunc("GET /lane/go/storage/s3", r.s3sample)
	for _, name := range []string{diskPublic, diskPrivate} {
		d, err := r.st.Disk(name)
		if err != nil {
			continue
		}
		// Disk.ServeHTTP is Laravel's `serve` local disk: public disks open, private ones need a valid signature.
		prefix := strings.TrimRight(r.cfg.Disks[name].URL, "/") + "/"
		mux.Handle("GET "+prefix, servedBy(d))
	}

	// broadcasting
	mux.HandleFunc("POST /lane/go/broadcast/event", r.post(r.event))
	mux.HandleFunc("GET /lane/go/broadcast/received", r.receivedJSON)
	mux.Handle("POST /lane/go/broadcast/auth", r.post(r.authHandler))
	if r.bcMode == "loopback" {
		mux.HandleFunc("POST /apps/{app}/events", r.loopback) // never routed through the proxy: lane-local only
	}

	// cache tags
	mux.HandleFunc("GET /lane/go/tagged", r.tagged)
	mux.HandleFunc("POST /lane/go/tagged/forget", r.post(r.forget))
}

func servedBy(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Served-By", "go")
		h.ServeHTTP(w, req)
	})
}

func (r *round3) info(w http.ResponseWriter, req *http.Request) {
	bc := r.bc.Config()
	disks := map[string]any{}
	for name, d := range r.cfg.Disks {
		disks[name] = map[string]any{"driver": d.Driver, "root": d.Root, "url": d.URL, "visibility": d.Visibility, "bucket": d.Bucket}
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "disks": disks, "storage_root": r.root,
		"broadcast": map[string]any{"mode": r.bcMode, "driver": bc.Driver, "app_id": bc.AppID, "key": bc.Key,
			"host": bc.Host, "port": bc.Port, "scheme": bc.Scheme}})
}

type fileInfo struct {
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	URL          string `json:"url,omitempty"`
	TemporaryURL string `json:"temporary_url"`
}

func (r *round3) list(w http.ResponseWriter, req *http.Request) {
	d, name, err := r.disk(req)
	if err != nil {
		fail(w, 400, err)
		return
	}
	paths, err := d.List(req.Context(), "uploads")
	if err != nil {
		fail(w, 500, err)
		return
	}
	sort.Strings(paths)
	out := []fileInfo{}
	for _, p := range paths {
		fi := fileInfo{Path: p}
		fi.Size, _ = d.Size(req.Context(), p)
		if d.Config.Visibility == "public" {
			fi.URL, _ = d.URL(p)
		}
		fi.TemporaryURL, _ = d.TemporaryURL(req.Context(), p, time.Now().Add(5*time.Minute))
		out = append(out, fi)
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "disk": name, "visibility": d.Config.Visibility, "files": out})
}

func (r *round3) upload(w http.ResponseWriter, req *http.Request) {
	d, name, err := r.disk(req)
	if err != nil {
		fail(w, 400, err)
		return
	}
	p, err := laneshift.Upload{Disk: d, Dir: "uploads", MaxSize: 20 << 20}.FromMultipart(req.Context(), req, "file")
	switch {
	case errors.Is(err, http.ErrMissingFile):
		fail(w, 422, errors.New("choose a file (multipart field \"file\")"))
		return
	case errors.Is(err, laneshift.ErrTooLarge):
		fail(w, 413, err)
		return
	case err != nil:
		fail(w, 500, err)
		return
	}
	size, _ := d.Size(req.Context(), p)
	tmp, _ := d.TemporaryURL(req.Context(), p, time.Now().Add(5*time.Minute))
	out := map[string]any{"lane": "go", "disk": name, "stored_path": p, "size": size, "temporary_url": tmp}
	if d.Config.Visibility == "public" {
		out["url"], _ = d.URL(p)
	}
	writeJSON(w, 201, out)
}

func (r *round3) remove(w http.ResponseWriter, req *http.Request) {
	d, name, err := r.disk(req)
	if err != nil {
		fail(w, 400, err)
		return
	}
	var in struct{ Path string }
	json.NewDecoder(req.Body).Decode(&in)
	if err := d.Delete(req.Context(), in.Path); err != nil {
		fail(w, 500, err)
		return
	}
	ok, _ := d.Exists(req.Context(), in.Path)
	writeJSON(w, 200, map[string]any{"lane": "go", "disk": name, "deleted": in.Path, "exists_after": ok})
}

// s3sample presigns a GET for the configured s3 disk, or for a clearly labelled sample one: presigning is
// pure computation (SigV4 over a clock and a secret), so no S3 is contacted either way.
func (r *round3) s3sample(w http.ResponseWriter, req *http.Request) {
	sample := true
	name := ""
	for n, d := range r.cfg.Disks {
		if d.Driver == "s3" {
			name, sample = n, false
			break
		}
	}
	st, key := r.st, "reports/2026/summary.pdf"
	if sample {
		name = "sample-s3"
		st = laneshift.NewStorage(&laneshift.Config{App: r.cfg.App, Disks: map[string]laneshift.DiskConfig{name: {
			Driver: "s3", Bucket: "demo-bucket", Region: "us-east-1", Key: "AKIDEXAMPLE", Secret: "sample-secret-not-real"}}})
	}
	d, err := st.Disk(name)
	if err != nil {
		fail(w, 500, err)
		return
	}
	u, err := d.TemporaryURL(req.Context(), key, time.Now().Add(15*time.Minute))
	if err != nil {
		fail(w, 500, err)
		return
	}
	pu, _ := url.Parse(u)
	params := map[string]string{}
	for k, v := range pu.Query() {
		params[k] = v[0]
	}
	if sig := params["X-Amz-Signature"]; len(sig) > 12 {
		params["X-Amz-Signature"] = sig[:12] + "…"
	}
	note := "uses the s3 disk from your config"
	if sample {
		note = "SAMPLE credentials (AKIDEXAMPLE): no s3 disk is configured, so this shows the shape only; the URL will not work against a real bucket"
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "disk": name, "note": note, "temporary_url": u, "host": pu.Host, "path": pu.Path, "params": params})
}

func (r *round3) event(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Channel  string `json:"channel"`
		Event    string `json:"event"`
		Data     any    `json:"data"`
		SocketID string `json:"socket_id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || in.Channel == "" || in.Event == "" {
		fail(w, 422, errors.New("send {channel, event, data}"))
		return
	}
	err := r.bc.Event(req.Context(), []string{in.Channel}, in.Event, in.Data, in.SocketID)
	if err != nil {
		fail(w, 502, err)
		return
	}
	bc := r.bc.Config()
	writeJSON(w, 200, map[string]any{"lane": "go", "sent": true, "mode": r.bcMode, "to": bc.Scheme + "://" + bc.Host + ":" + string(bc.Port) + "/apps/" + string(bc.AppID) + "/events",
		"channel": in.Channel, "event": in.Event})
}

// loopback is the Reverb stand-in: it checks the signature exactly as Reverb/Pusher do and keeps what arrived.
func (r *round3) loopback(w http.ResponseWriter, req *http.Request) {
	body := make([]byte, 0, 1024)
	buf := make([]byte, 4096)
	for {
		n, err := req.Body.Read(buf)
		body = append(body, buf[:n]...)
		if err != nil || len(body) > 1<<20 {
			break
		}
	}
	bc := r.bc.Config()
	if err := laneshift.VerifyEventRequest(req, body, bc.Key, bc.Secret, time.Now()); err != nil {
		http.Error(w, err.Error(), 401)
		return
	}
	var m map[string]any
	json.Unmarshal(body, &m)
	m["received_at"] = time.Now().Format(time.RFC3339)
	m["signature_verified"] = true
	r.loopMu.Lock()
	r.received = append([]map[string]any{m}, r.received...)
	if len(r.received) > 10 {
		r.received = r.received[:10]
	}
	r.loopMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("{}"))
}

func (r *round3) receivedJSON(w http.ResponseWriter, req *http.Request) {
	r.loopMu.Lock()
	defer r.loopMu.Unlock()
	writeJSON(w, 200, map[string]any{"lane": "go", "mode": r.bcMode, "received": append([]map[string]any{}, r.received...)})
}

// authHandler is Broadcast::auth behind laravel's /broadcasting/auth contract: private channels need a
// logged-in shop user (read from the shared Laravel session); the presence member is that user.
func (r *round3) authHandler(w http.ResponseWriter, req *http.Request) {
	r.bc.AuthHandler(func(rq *http.Request, channel string) (*laneshift.ChannelUser, bool) {
		s := laneshift.FromContext(rq.Context())
		if s == nil {
			return nil, false
		}
		id, ok := s.UserIDInt()
		if !ok {
			return nil, false
		}
		return &laneshift.ChannelUser{ID: itoa(id), Info: map[string]any{"name": "shop user " + itoa(id)}}, true
	}).ServeHTTP(&laneHeader{w}, req)
}

type laneHeader struct{ http.ResponseWriter }

func (l *laneHeader) WriteHeader(c int) {
	l.Header().Set("X-Served-By", "go")
	l.ResponseWriter.WriteHeader(c)
}
func (l *laneHeader) Write(b []byte) (int, error) {
	if l.Header().Get("X-Served-By") == "" {
		l.Header().Set("X-Served-By", "go")
	}
	return l.ResponseWriter.Write(b)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// tagged is a cacheable response: with `cache: {ttl}` on its route the proxy stores it and indexes it under the tag.
func (r *round3) tagged(w http.ResponseWriter, req *http.Request) {
	laneshift.SetCacheTags(w.Header(), "demo-tagged")
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, 200, map[string]any{"lane": "go", "generated_at": time.Now().Format("15:04:05.000"), "tags": []string{"demo-tagged"}})
}

func (r *round3) forget(w http.ResponseWriter, req *http.Request) {
	n, err := r.rc.ForgetTag(req.Context(), "demo-tagged")
	if err != nil {
		fail(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "tag": "demo-tagged", "forgot_entries": n, "tag_key": r.rc.TagKey("demo-tagged")})
}
