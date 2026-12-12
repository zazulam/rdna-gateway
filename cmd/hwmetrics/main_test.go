package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazulam/rdna-gateway/internal/hw"
)

func TestWriteReplacesTextfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "hw.prom")
	d := hw.NewDevice("gpu0", "gpu")
	for _, w := range []float64{20, 180} {
		d.PowerW = w
		var b strings.Builder
		hw.Render(&b, []*hw.Device{d})
		if err := write(path, []byte(b.String())); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), `hw_power_watts{device="gpu0",kind="gpu"} 180`) {
		t.Fatalf("%v %s", err, b)
	}
	// No temp files left for node_exporter to trip over.
	if left, _ := filepath.Glob(filepath.Join(dir, "sub", ".hw-*")); len(left) != 0 {
		t.Fatalf("leftover %v", left)
	}
}

func TestInventoryServerNeedsOneIP(t *testing.T) {
	for _, bad := range []string{":9111", "0.0.0.0:9111", "[::]:9111", "localhost:9111", "100.64.0.20"} {
		if _, err := inventoryServer(bad, []string{"/models"}); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	if _, err := inventoryServer("100.64.0.20:9111", nil); err == nil {
		t.Error("no folders should be refused")
	}
	if _, err := inventoryServer("100.64.0.20:9111", []string{"/models"}); err != nil {
		t.Error(err)
	}
}

func TestControlAPIFlags(t *testing.T) {
	dir := t.TempDir()
	short := filepath.Join(dir, "short")
	os.WriteFile(short, []byte("too-short\n"), 0o600)
	good := filepath.Join(dir, "token")
	os.WriteFile(good, []byte("abcdefghijklmnopqrstuvwxyz0123\n"), 0o600)
	if _, err := controlAPI(short, "", []string{dir}, "", ""); err == nil {
		t.Error("a short token was accepted")
	}
	if _, err := controlAPI(filepath.Join(dir, "missing"), "", []string{dir}, "", ""); err == nil {
		t.Error("a missing token file was accepted")
	}
	if _, err := controlAPI(good, filepath.Join(dir, "nope"), nil, "", ""); err == nil {
		t.Error("a missing download folder was accepted")
	}
	c, err := controlAPI(good, "", []string{dir}, "", "systemctl --user restart llama-worker")
	if err != nil || c.Manager.Dir != dir || strings.Join(c.Restart, "|") != "systemctl|--user|restart|llama-worker" || c.Token != "abcdefghijklmnopqrstuvwxyz0123" {
		t.Fatalf("%+v %v", c, err)
	}
}
