package laneshift

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// php3 runs an op of testdata/round3.php (real Illuminate code) and decodes its JSON reply.
func php3(t *testing.T, cmd map[string]any) map[string]any {
	t.Helper()
	vendor := laravelVendor(t)
	b, _ := json.Marshal(cmd)
	c := exec.Command("php", "-d", "display_errors=stderr", filepath.Join("testdata", "round3.php"), string(b))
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
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("php output not json: %q", out)
	}
	return m
}

const testPrevKey = "base64:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

// php3Raw is php3 for ops whose reply is any JSON value.
func php3Raw(t *testing.T, cmd map[string]any) any {
	t.Helper()
	vendor := laravelVendor(t)
	b, _ := json.Marshal(cmd)
	c := exec.Command("php", "-d", "display_errors=stderr", filepath.Join("testdata", "round3.php"), string(b))
	c.Env = append(os.Environ(), "LARAVEL_VENDOR="+vendor)
	out, err := c.Output()
	if err != nil {
		stderr := ""
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("php %v failed: %v\n%s", cmd["op"], err, stderr)
	}
	var v any
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("php output not json: %q", out)
	}
	return v
}
