package laneshift

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	_ "modernc.org/sqlite"
)

var (
	testRedisURL string
	testRDB      *redis.Client
)

func TestMain(m *testing.M) {
	code := func() int {
		bin, err := exec.LookPath("redis-server")
		if err != nil {
			fmt.Fprintln(os.Stderr, "redis-server not found; Redis tests need it")
			return 1
		}
		l, _ := net.Listen("tcp", "127.0.0.1:0")
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		dir, _ := os.MkdirTemp("", "laneshift-redis")
		defer os.RemoveAll(dir)
		cmd := exec.Command(bin, "--port", fmt.Sprint(port), "--bind", "127.0.0.1", "--save", "", "--appendonly", "no", "--dir", dir)
		if err := cmd.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer func() { cmd.Process.Kill(); cmd.Wait() }()
		testRedisURL = fmt.Sprintf("redis://127.0.0.1:%d/0", port)
		testRDB = redis.NewClient(&redis.Options{Addr: fmt.Sprintf("127.0.0.1:%d", port)})
		for i := 0; i < 100; i++ {
			if testRDB.Ping(context.Background()).Err() == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		return m.Run()
	}()
	os.Exit(code)
}

func flush(t *testing.T) {
	t.Helper()
	if err := testRDB.FlushAll(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
}

func testSQLite(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	for _, s := range []string{
		`CREATE TABLE sessions (id varchar primary key, user_id integer null, ip_address varchar null, user_agent text null, payload text not null, last_activity integer not null)`,
		`CREATE TABLE failed_jobs (id integer primary key autoincrement, uuid varchar not null unique, connection text not null, queue text not null, payload text not null, exception text not null, failed_at datetime not null default current_timestamp)`,
	} {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return db, path
}

// ---- PHP / real Laravel fixture ----

func laravelVendor(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php not installed")
	}
	v := os.Getenv("LARAVEL_VENDOR")
	if v == "" {
		v = filepath.Join("testdata", "vendor")
	}
	if _, err := os.Stat(filepath.Join(v, "autoload.php")); err != nil {
		t.Skipf("no Laravel vendor dir at %s (run `composer install` in go/testdata or set LARAVEL_VENDOR)", v)
	}
	return v
}

// php runs a fixture op against real Illuminate code and decodes its JSON reply.
func php(t *testing.T, cmd map[string]any) map[string]any {
	t.Helper()
	vendor := laravelVendor(t)
	b, _ := json.Marshal(cmd)
	c := exec.Command("php", "-d", "display_errors=stderr", filepath.Join("testdata", "laravel.php"), string(b))
	c.Env = append(os.Environ(), "LARAVEL_VENDOR="+vendor)
	out, err := c.Output()
	if err != nil {
		stderr := ""
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("php %v failed: %v\n%s\n%s", cmd["op"], err, stderr, out)
	}
	var m map[string]any
	if len(out) > 0 {
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatalf("php output not json: %q", out)
		}
	}
	return m
}

const testAppKey = "base64:Xr0K3o4kJ0b1c2d3e4f5g6h7i8j9k0l1m2n3o4p5q6s="

func redisZ(score float64, member string) redis.Z { return redis.Z{Score: score, Member: member} }
