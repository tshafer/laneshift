package main

// Feature 28 demo, Go side of the Rust lane's media.rs: same routes and JSON shapes under /lane/go/...
// Uploads, signed local URLs, S3 presign and Broadcast::event + a Pusher-protocol receiver (HTTP API + WebSocket).
// The receiver is a stand-in for Reverb, used only while no real broadcast app is configured.

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	neturl "net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

const mediaMaxFiles = 40

type media struct {
	*round3
	pub, signed *laneshift.Disk
	bc          *laneshift.Broadcast // sender: the configured Reverb/Pusher, or this lane's own receiver
	builtin     bool
	hub         hub
}

type hub struct {
	mu   sync.Mutex
	subs map[*wsSub]bool
	log  []map[string]any
}

type wsSub struct {
	id       string
	channels map[string]string // channel -> presence channel_data ("" if none)
	out      chan wsMsg
	done     chan struct{}
}

type wsMsg struct {
	op byte
	p  []byte
}

func newMedia(r *round3, port string) *media {
	appURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}
	dc, ok := r.cfg.Disks["public"]
	if !ok {
		root := "."
		if c := os.Getenv("LANESHIFT_CONFIG"); c != "" {
			root = filepath.Dir(filepath.Dir(filepath.Dir(c))) // <app>/storage/laneshift/config.json -> <app>
		}
		dc = laneshift.DiskConfig{Driver: "local", Root: filepath.Join(root, "storage/app/public"), Visibility: "public"}
	}
	// Own disk table: the exported config may define real app disks that this demo must never touch.
	pc, sc := dc, dc
	pc.URL, sc.URL = appURL+"/storage", appURL+"/lane/go/signed"
	st := laneshift.NewStorage(&laneshift.Config{App: r.cfg.App, Disks: map[string]laneshift.DiskConfig{"public": pc, "signed": sc}})
	m := &media{round3: r, builtin: r.bcMode == "loopback", hub: hub{subs: map[*wsSub]bool{}}}
	m.pub, _ = st.Disk("public")
	m.signed, _ = st.Disk("signed")
	if m.builtin {
		// Secret = hex(hmac_sha256(raw APP_KEY, "laneshift-demo-broadcast")), shared with the php and rust lanes; own app id.
		sec := demoBroadcastSecret(r.cfg.App.Key)
		lc := *r.cfg
		lc.Broadcast = laneshift.BroadcastConfig{Driver: "reverb", AppID: "laneshift-demo-go", Key: "laneshift-key", Secret: sec,
			Host: "127.0.0.1", Port: laneshift.FlexString(port), Scheme: "http"}
		m.bc, _ = laneshift.NewBroadcast(&lc)
	} else {
		m.bc = r.bc
	}
	return m
}

func (m *media) routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /lane/go/upload", m.upload)
	mux.HandleFunc("GET /lane/go/uploads", m.uploads)
	mux.HandleFunc("POST /lane/go/uploads/delete", m.deleteUpload)
	mux.HandleFunc("GET /lane/go/signed/{path...}", m.signedFile)
	mux.HandleFunc("GET /lane/go/s3/presign", m.s3Presign)
	mux.HandleFunc("POST /lane/go/broadcast", m.send)
	mux.HandleFunc("POST /lane/go/broadcast/auth", m.auth)
	mux.HandleFunc("GET /lane/go/broadcast/log", m.logJSON)
	mux.HandleFunc("GET /lane/go/broadcast/ws", m.ws)
	if m.builtin {
		mux.HandleFunc("POST /apps/laneshift-demo-go/events", m.receive) // lane-local, never routed through the proxy
	}
}

// session gates like Rust's lab::session_user: 401 without a login, 419 without a valid CSRF token.
func (m *media) session(w http.ResponseWriter, req *http.Request) (int64, bool) {
	c := m.h.Ctx(req)
	id, ok := c.UserID()
	if !ok {
		writeJSON(w, 401, map[string]any{"lane": "go", "error": "log in first (demo@example.com / password), then reload"})
		return 0, false
	}
	if !c.CSRFOK() {
		writeJSON(w, 419, map[string]any{"lane": "go", "error": "CSRF token mismatch"})
		return 0, false
	}
	return id, true
}

func isImagePath(p string) bool {
	for _, e := range []string{"png", "jpg", "gif", "webp"} {
		if strings.HasSuffix(p, "."+e) {
			return true
		}
	}
	return false
}

func imageExt(b []byte) string {
	switch http.DetectContentType(b) {
	case "image/png":
		return "png"
	case "image/jpeg":
		return "jpg"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	}
	return ""
}

func (m *media) upload(w http.ResponseWriter, req *http.Request) {
	if _, ok := m.session(w, req); !ok {
		return
	}
	ctx := req.Context()
	req.Body = http.MaxBytesReader(w, req.Body, 3<<20)
	f, h, err := req.FormFile("file")
	if err != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "send an image in the multipart field `file`"})
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		writeJSON(w, 400, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	ext := imageExt(data)
	if ext == "" {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "the file is not a png, jpeg, gif or webp image (checked by content, not by name)"})
		return
	}
	if l, _ := m.pub.List(ctx, "uploads"); len(l) >= mediaMaxFiles {
		writeJSON(w, 409, map[string]any{"lane": "go", "error": fmt.Sprintf("demo storage is full (%d files): delete some", mediaMaxFiles)})
		return
	}
	nb := make([]byte, 20)
	rand.Read(nb)
	p := "uploads/" + hex.EncodeToString(nb) + "." + ext // name and extension come from the content, never the client
	if err := m.pub.Put(ctx, p, data, &laneshift.PutOptions{ContentType: mime.TypeByExtension("." + ext)}); err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	pubURL, _ := m.pub.URL(p)
	signed60, _ := m.signed.TemporaryURL(ctx, p, time.Now().Add(60*time.Second))
	writeJSON(w, 200, map[string]any{
		"lane": "go", "stored_as": p, "original_name": h.Filename, "bytes": len(data), "disk": "public",
		"url": pubURL, "signed_url_60s": signed60, "php_view": "/demo/rust-storage/file/" + p,
		"note": "name and extension were chosen from the content; the client's file name is only echoed back",
	})
}

func (m *media) uploads(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	ttl, err := strconv.Atoi(req.URL.Query().Get("ttl"))
	if err != nil {
		ttl = 60
	}
	ttl = min(max(ttl, 1), 3600)
	paths, _ := m.pub.List(ctx, "uploads")
	sort.Strings(paths)
	files := []map[string]any{}
	for _, p := range paths {
		size, _ := m.pub.Size(ctx, p)
		su, _ := m.signed.TemporaryURL(ctx, p, time.Now().Add(time.Duration(ttl)*time.Second))
		files = append(files, map[string]any{"path": p, "bytes": size, "image": isImagePath(p), "php_view": "/demo/rust-storage/file/" + p, "signed_url": su})
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "disk": "public", "ttl": ttl, "files": files})
}

func (m *media) deleteUpload(w http.ResponseWriter, req *http.Request) {
	if _, ok := m.session(w, req); !ok {
		return
	}
	// normalize first so `uploads/../x` cannot pass the prefix check; only direct children of uploads/
	p, err := laneshift.NormalizePath(req.URL.Query().Get("path"))
	if err != nil || !strings.HasPrefix(p, "uploads/") || strings.Contains(p[len("uploads/"):], "/") {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "only files directly in uploads/ can be deleted here"})
		return
	}
	if err := m.pub.Delete(req.Context(), p); err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "deleted": p})
}

// signedFile is what a signed local URL points at: 403 for a bad signature, 410 for an expired one.
func (m *media) signedFile(w http.ResponseWriter, req *http.Request) {
	if err := m.signed.VerifySigned(req.URL.RequestURI()); err != nil {
		code, why := 403, "invalid"
		if err == laneshift.ErrExpired {
			code, why = 410, "expired"
		}
		writeJSON(w, code, map[string]any{"lane": "go", "error": why + " signature", "checked": req.URL.RequestURI()})
		return
	}
	p, err := laneshift.NormalizePath(req.PathValue("path"))
	if err != nil {
		writeJSON(w, 404, map[string]any{"lane": "go", "error": "no such file"})
		return
	}
	b, err := m.signed.Get(req.Context(), p)
	if err != nil {
		writeJSON(w, 404, map[string]any{"lane": "go", "error": "no such file"})
		return
	}
	ext := strings.ToLower(path.Ext(p))
	if ext == ".jpeg" {
		ext = ".jpg"
	}
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		ct = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Served-By", "go")
	w.Write(b)
}

// s3Presign: a presigned S3 GET with throwaway credentials; nothing is sent to AWS.
func (m *media) s3Presign(w http.ResponseWriter, req *http.Request) {
	st := laneshift.NewStorage(&laneshift.Config{Disks: map[string]laneshift.DiskConfig{"s3": {
		Driver: "s3", Bucket: "laneshift-demo", Region: "eu-west-1", Key: "AKIAIOSFODNN7EXAMPLE", Secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"}}})
	d, err := st.Disk("s3")
	p := req.URL.Query().Get("path")
	var u string
	if err == nil {
		u, err = d.TemporaryURL(req.Context(), p, time.Now().Truncate(time.Second).Add(300*time.Second))
	}
	if err != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	qs := map[string]string{}
	if _, raw, ok := strings.Cut(u, "?"); ok {
		for _, kv := range strings.Split(raw, "&") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				qs[k] = v
			}
		}
	}
	pu, _ := d.URL(p)
	writeJSON(w, 200, map[string]any{"lane": "go", "url": u, "query": qs, "public_url": pu,
		"note": "throwaway example credentials; the signature is valid SigV4 for them, no request is made to AWS"})
}

// ------------------------------------------------------------------ broadcasting

func (m *media) receiverName() string {
	if m.builtin {
		return "built-in Pusher-protocol receiver (Reverb is not configured)"
	}
	return "the Reverb/Pusher server from the broadcast config"
}

func (m *media) send(w http.ResponseWriter, req *http.Request) {
	uid, ok := m.session(w, req)
	if !ok {
		return
	}
	var in struct {
		Channel  string `json:"channel"`
		Event    string `json:"event"`
		Message  string `json:"message"`
		SocketID string `json:"socket_id"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<16)).Decode(&in) != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "send {channel, event, message, socket_id}"})
		return
	}
	if !strings.HasPrefix(laneshift.NormalizeChannelName(in.Channel), "demo.") {
		writeJSON(w, 403, map[string]any{"lane": "go", "error": "the demo only broadcasts on demo.* channels"})
		return
	}
	data := map[string]any{"message": in.Message, "from": "go", "user_id": uid}
	bc := m.bc.Config()
	p, rq, body, err := m.bc.EventRequest([]string{in.Channel}, in.Event, data, in.SocketID, time.Now())
	if err != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	signedPart, sig, _ := strings.Cut(rq, "&auth_signature=")
	q, _ := neturl.ParseQuery(rq)
	url := fmt.Sprintf("%s://%s:%s%s?%s", bc.Scheme, bc.Host, bc.Port, p, rq)
	request := map[string]any{"method": "POST", "url": url, "body": string(body), "body_md5": q.Get("body_md5"),
		"string_to_sign": "POST\n" + p + "\n" + signedPart, "auth_signature": sig}
	t0 := time.Now()
	resp, err := m.post(req, url, body)
	ms := float64(time.Since(t0).Microseconds()) / 1000
	if err != nil {
		writeJSON(w, 502, map[string]any{"lane": "go", "error": err.Error(), "request": request, "receiver": m.receiverName()})
		return
	}
	var delivery any
	if m.builtin {
		m.hub.mu.Lock()
		if n := len(m.hub.log); n > 0 {
			delivery = m.hub.log[n-1]
		}
		m.hub.mu.Unlock()
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "receiver": m.receiverName(), "request": request, "response": resp, "ms": ms, "delivery": delivery})
}

// post sends exactly the request the page displays, so the signature shown is the one the receiver checked.
func (m *media) post(req *http.Request, url string, body []byte) (any, error) {
	r, err := http.NewRequestWithContext(req.Context(), "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	resp, err := m.bc.HTTP.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("broadcast: %d %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		v = string(b)
	}
	return v, nil
}

// auth is what /broadcasting/auth does in Laravel: needs the shared PHP session.
func (m *media) auth(w http.ResponseWriter, req *http.Request) {
	// The storage page's own channels (private-orders.N, presence-room.X) keep their original handler and contract.
	if req.Header.Get("X-Laneshift-Demo") != "" {
		m.round3.post(m.round3.authHandler)(w, req)
		return
	}
	uid, ok := m.session(w, req)
	if !ok {
		return
	}
	req.Body = http.MaxBytesReader(w, req.Body, 1<<16)
	if req.ParseForm() != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "send socket_id and channel_name"})
		return
	}
	ch, sid := req.PostForm.Get("channel_name"), req.PostForm.Get("socket_id")
	var name string
	m.db.QueryRowContext(req.Context(), `SELECT name FROM users WHERE id = ?`, uid).Scan(&name)
	if !strings.HasPrefix(ch, "private-demo.") && !strings.HasPrefix(ch, "presence-demo.") {
		writeJSON(w, 403, map[string]any{"lane": "go", "error": "only private-demo.* and presence-demo.* channels are authorized here"})
		return
	}
	a, err := m.bc.Auth(ch, sid, &laneshift.ChannelUser{ID: itoa(uid), Info: map[string]any{"name": name}})
	if err != nil {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	writeJSON(w, 200, a)
}

func (m *media) logJSON(w http.ResponseWriter, req *http.Request) {
	m.hub.mu.Lock()
	defer m.hub.mu.Unlock()
	writeJSON(w, 200, map[string]any{"lane": "go", "requests": append([]map[string]any{}, m.hub.log...), "sockets": len(m.hub.subs)})
}

func (m *media) pushLog(e map[string]any) { // caller holds hub.mu
	m.hub.log = append(m.hub.log, e)
	if len(m.hub.log) > 20 {
		m.hub.log = m.hub.log[len(m.hub.log)-20:]
	}
}

// receive is the Pusher HTTP API (POST /apps/{id}/events): verify the signature like Reverb, fan out to sockets.
func (m *media) receive(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(http.MaxBytesReader(w, req.Body, 1<<20))
	cfg := m.bc.Config()
	err := laneshift.VerifyEventRequest(req, body, cfg.Key, cfg.Secret, time.Now())
	entry := map[string]any{"at": time.Now().Format(time.RFC3339), "path": req.URL.Path, "signature_ok": err == nil, "bytes": len(body)}
	m.hub.mu.Lock()
	defer m.hub.mu.Unlock()
	if err != nil {
		entry["error"] = err.Error()
		m.pushLog(entry)
		http.Error(w, err.Error(), 401)
		return
	}
	var ev struct {
		Name     string   `json:"name"`
		Data     any      `json:"data"`
		Channel  string   `json:"channel"`
		Channels []string `json:"channels"`
		SocketID string   `json:"socket_id"`
	}
	json.Unmarshal(body, &ev)
	chans := ev.Channels
	if ev.Channel != "" {
		chans = []string{ev.Channel}
	}
	delivered := 0
	for s := range m.hub.subs {
		if s.id == ev.SocketID {
			continue
		}
		for _, c := range chans {
			if _, in := s.channels[c]; !in {
				continue
			}
			b, _ := json.Marshal(map[string]any{"event": ev.Name, "channel": c, "data": ev.Data})
			select {
			case s.out <- wsMsg{1, b}:
				delivered++
			default:
			}
		}
	}
	entry["event"], entry["channels"], entry["delivered_to_sockets"] = ev.Name, chans, delivered
	m.pushLog(entry)
	writeJSON(w, 200, map[string]any{})
}

// verifyAuth checks a Pusher client's subscribe auth: key:hmac_sha256(secret, socket_id:channel[:channel_data]).
func (m *media) verifyAuth(ch, sid, auth, cd string) bool {
	cfg := m.bc.Config()
	toSign := sid + ":" + ch
	if strings.HasPrefix(ch, "presence-") {
		if cd == "" {
			return false
		}
		toSign += ":" + cd
	}
	h := hmac.New(sha256.New, []byte(cfg.Secret))
	h.Write([]byte(toSign))
	return hmac.Equal([]byte(auth), []byte(cfg.Key+":"+hex.EncodeToString(h.Sum(nil))))
}

// ws speaks the Pusher client protocol: connection_established, subscribe (auth for private/presence), ping.
func (m *media) ws(w http.ResponseWriter, req *http.Request) {
	if !strings.EqualFold(req.Header.Get("Upgrade"), "websocket") || req.Header.Get("Sec-WebSocket-Key") == "" {
		writeJSON(w, 426, map[string]any{"lane": "go", "error": "WebSocket upgrade required"})
		return
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer conn.Close()
	sum := sha1.Sum([]byte(req.Header.Get("Sec-WebSocket-Key") + wsGUID))
	fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\nX-Served-By: go\r\n\r\n",
		base64.StdEncoding.EncodeToString(sum[:]))
	if rw.Flush() != nil {
		return
	}
	rnd := func() int {
		b := make([]byte, 4)
		rand.Read(b)
		return int(uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2]))%900000 + 100000
	}
	s := &wsSub{id: fmt.Sprintf("%d.%d", rnd(), rnd()), channels: map[string]string{}, out: make(chan wsMsg, 64), done: make(chan struct{})}
	m.hub.mu.Lock()
	m.hub.subs[s] = true
	m.hub.mu.Unlock()
	defer func() {
		close(s.done)
		m.hub.mu.Lock()
		delete(m.hub.subs, s)
		m.hub.mu.Unlock()
	}()
	go func() { // single writer: frames come from the receiver and from this loop
		for {
			select {
			case x := <-s.out:
				if wsWrite(conn, x.op, x.p) != nil {
					conn.Close()
					return
				}
			case <-s.done:
				return
			}
		}
	}()
	jb := func(v any) wsMsg { b, _ := json.Marshal(v); return wsMsg{1, b} }
	str := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	s.out <- jb(map[string]any{"event": "pusher:connection_established", "data": str(map[string]any{"socket_id": s.id, "activity_timeout": 30})})
	for {
		conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		op, p, err := wsRead(rw.Reader)
		if err != nil || op == 8 {
			return
		}
		if op == 9 {
			s.out <- wsMsg{10, p}
			continue
		}
		if op != 1 {
			continue
		}
		var msg struct {
			Event string `json:"event"`
			Data  struct {
				Channel     string `json:"channel"`
				Auth        string `json:"auth"`
				ChannelData string `json:"channel_data"`
			} `json:"data"`
		}
		json.Unmarshal(p, &msg)
		ch := msg.Data.Channel
		switch msg.Event {
		case "pusher:ping":
			s.out <- jb(map[string]any{"event": "pusher:pong", "data": "{}"})
		case "pusher:subscribe":
			if laneshift.IsGuardedChannel(ch) && !m.verifyAuth(ch, s.id, msg.Data.Auth, msg.Data.ChannelData) {
				s.out <- jb(map[string]any{"event": "pusher:error", "data": str(map[string]any{"code": 4009, "message": "Connection is unauthorized for " + ch})})
				continue
			}
			m.hub.mu.Lock()
			s.channels[ch] = msg.Data.ChannelData
			data := "{}"
			if strings.HasPrefix(ch, "presence-") {
				ids, hash := []any{}, map[string]any{}
				for o := range m.hub.subs {
					var u struct {
						ID   any `json:"user_id"`
						Info any `json:"user_info"`
					}
					if cd, in := o.channels[ch]; in && json.Unmarshal([]byte(cd), &u) == nil {
						ids, hash[fmt.Sprint(u.ID)] = append(ids, u.ID), u.Info
					}
				}
				data = str(map[string]any{"presence": map[string]any{"count": len(ids), "ids": ids, "hash": hash}})
			}
			m.hub.mu.Unlock()
			s.out <- jb(map[string]any{"event": "pusher_internal:subscription_succeeded", "channel": ch, "data": data})
		case "pusher:unsubscribe":
			m.hub.mu.Lock()
			delete(s.channels, ch)
			m.hub.mu.Unlock()
		}
	}
}

func demoBroadcastSecret(appKey string) string {
	raw := []byte(appKey)
	if b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(appKey, "base64:")); err == nil && strings.HasPrefix(appKey, "base64:") {
		raw = b
	}
	if len(raw) == 0 { // no usable APP_KEY: random per boot
		raw = make([]byte, 32)
		rand.Read(raw)
	}
	m := hmac.New(sha256.New, raw)
	m.Write([]byte("laneshift-demo-broadcast"))
	return hex.EncodeToString(m.Sum(nil))
}
