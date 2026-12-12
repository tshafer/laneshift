package laneshift

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func r3fixture(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "round3", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

type localFixture struct {
	AppKey    string `json:"app_key"`
	Normalize []struct {
		In    string `json:"in"`
		Out   string `json:"out"`
		Error string `json:"error"`
	} `json:"normalize"`
	Cases []struct {
		Disk         string `json:"disk"`
		Path         string `json:"path"`
		Expires      int64  `json:"expires"`
		TemporaryURL string `json:"temporary_url"`
		URL          string `json:"url"`
	} `json:"cases"`
}

func localCfg(t *testing.T, key string) *Config {
	root := t.TempDir()
	return &Config{App: AppConfig{Key: key}, Disks: map[string]DiskConfig{
		"priv": {Driver: "local", Root: filepath.Join(root, "priv"), Serve: true, Visibility: "private"},
		"pub":  {Driver: "local", Root: filepath.Join(root, "pub"), URL: "http://localhost:8080/files", Visibility: "public", Serve: true},
		"bare": {Driver: "local", Root: filepath.Join(root, "bare")},
	}}
}

// Path normalisation, url() and temporaryUrl() against what real Laravel + Flysystem produced.
func TestStorageLocalMatchesLaravel(t *testing.T) {
	var fx localFixture
	r3fixture(t, "local.json", &fx)
	for _, c := range fx.Normalize {
		got, err := NormalizePath(c.In)
		switch c.Error {
		case "":
			if err != nil || got != c.Out {
				t.Errorf("NormalizePath(%q) = %q, %v; Flysystem says %q", c.In, got, err, c.Out)
			}
		case "PathTraversalDetected":
			if !errors.Is(err, ErrPathTraversal) {
				t.Errorf("NormalizePath(%q) = %q, %v; Flysystem throws PathTraversalDetected", c.In, got, err)
			}
		case "CorruptedPathDetected":
			if !errors.Is(err, ErrCorruptedPath) {
				t.Errorf("NormalizePath(%q) = %q, %v; Flysystem throws CorruptedPathDetected", c.In, got, err)
			}
		default:
			t.Fatalf("unknown fixture error %s", c.Error)
		}
	}
	st := NewStorage(localCfg(t, fx.AppKey))
	st.BaseURL = "http://localhost:8080"
	for _, c := range fx.Cases {
		d, err := st.Disk(c.Disk)
		if err != nil {
			t.Fatal(err)
		}
		if u, err := d.URL(c.Path); err != nil || u != c.URL {
			t.Errorf("%s url(%q) = %q, %v; Laravel %q", c.Disk, c.Path, u, err, c.URL)
		}
		if c.TemporaryURL == "" {
			continue
		}
		got, err := d.TemporaryURL(context.Background(), c.Path, time.Unix(c.Expires, 0))
		if err != nil || got != c.TemporaryURL {
			t.Errorf("%s temporaryUrl(%q)\n got  %q (%v)\n want %q", c.Disk, c.Path, got, err, c.TemporaryURL)
		}
		// and the other direction: Go accepts what Laravel signed
		st.Now = func() time.Time { return time.Unix(c.Expires-60, 0) }
		if err := d.VerifySigned(strings.TrimPrefix(c.TemporaryURL, "http://localhost:8080")); err != nil {
			t.Errorf("%s: Go rejects Laravel's signed URL for %q: %v", c.Disk, c.Path, err)
		}
		st.Now = time.Now
	}
}

func TestVerifySignedRejects(t *testing.T) {
	var fx localFixture
	r3fixture(t, "local.json", &fx)
	st := NewStorage(localCfg(t, fx.AppKey))
	d, _ := st.Disk("priv")
	st.Now = func() time.Time { return time.Unix(1000, 0) }
	u, _ := d.TemporaryURL(context.Background(), "a/b.txt", time.Unix(2000, 0))
	if err := d.VerifySigned(u); err != nil {
		t.Fatal(err)
	}
	if err := d.VerifySigned(strings.Replace(u, "a/b.txt", "a/c.txt", 1)); !errors.Is(err, ErrSignature) {
		t.Errorf("tampered path: %v", err)
	}
	if err := d.VerifySigned(strings.Replace(u, "expires=2000", "expires=9999", 1)); !errors.Is(err, ErrSignature) {
		t.Errorf("tampered expires: %v", err)
	}
	st.Now = func() time.Time { return time.Unix(2000, 0) }
	if err := d.VerifySigned(u); !errors.Is(err, ErrExpired) {
		t.Errorf("expired: %v", err)
	}
	// APP_PREVIOUS_KEYS still verify, new links use the current key
	st.cfg.App.PreviousKeys = []string{fx.AppKey}
	st.cfg.App.Key = "base64:" + strings.Repeat("QUFB", 11) + "QQ=="
	st.Now = func() time.Time { return time.Unix(1000, 0) }
	if err := d.VerifySigned(u); err != nil {
		t.Errorf("previous key: %v", err)
	}
}

func TestLocalDiskOps(t *testing.T) {
	ctx := context.Background()
	st := NewStorage(localCfg(t, "base64:"+strings.Repeat("QUFB", 11)+"QQ=="))
	d, _ := st.Disk("bare")
	if err := d.Put(ctx, "/docs//a/./b.txt", []byte("hello"), nil); err != nil {
		t.Fatal(err)
	}
	d.Put(ctx, "docs/z.txt", []byte("zz"), nil)
	if ok, _ := d.Exists(ctx, "docs/a/b.txt"); !ok {
		t.Error("exists")
	}
	if b, err := d.Get(ctx, "docs/a/b.txt"); err != nil || string(b) != "hello" {
		t.Errorf("get %q %v", b, err)
	}
	if n, err := d.Size(ctx, "docs/a/b.txt"); err != nil || n != 5 {
		t.Errorf("size %d %v", n, err)
	}
	if l, _ := d.List(ctx, "docs"); strings.Join(l, ",") != "docs/z.txt" {
		t.Errorf("list %v (files only, like Storage::files)", l)
	}
	if _, err := d.Get(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
	if _, err := d.Get(ctx, "../etc/passwd"); !errors.Is(err, ErrPathTraversal) {
		t.Errorf("traversal: %v", err)
	}
	if err := d.Put(ctx, "a/../../x", nil, nil); !errors.Is(err, ErrPathTraversal) {
		t.Errorf("traversal put: %v", err)
	}
	if err := d.Delete(ctx, "docs/a/b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(ctx, "docs/a/b.txt"); err != nil {
		t.Errorf("deleting a missing file must not fail: %v", err)
	}
	if ok, _ := d.Exists(ctx, "docs/a/b.txt"); ok {
		t.Error("still exists")
	}
	// a symlink or ".." cannot leave the root
	if _, err := st.Disk("nope"); err == nil {
		t.Error("unknown disk")
	}
}
