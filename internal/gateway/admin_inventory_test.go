package gateway

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazulam/rdna-gateway/internal/inventory"
)

func TestInventory(t *testing.T) {
	here, there := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(here, "a.gguf"), make([]byte, 10), 0o644)
	os.WriteFile(filepath.Join(here, "spare.gguf"), make([]byte, 5), 0o644)
	os.WriteFile(filepath.Join(there, "b.gguf"), make([]byte, 7), 0o644)
	remote := httptest.NewServer(inventory.Handler([]string{there}))
	defer remote.Close()
	gone := httptest.NewServer(nil)
	gone.Close()

	_, base, _, _ := adminGateway(t, func(c *Config) {
		c.Inventory = []InventorySource{
			{Device: "desktop", Dirs: []string{here}, Workers: []string{"a"}},
			{Device: "sff", URL: remote.URL + "/models", Workers: []string{"b"}},
			{Device: "jetson", URL: gone.URL + "/models"},
		}
	})
	if code, _ := adminCall(t, base, "GET", "/admin/api/inventory", ""); code != http.StatusUnauthorized {
		t.Fatalf("no token: %d", code)
	}
	code, body := adminCall(t, base, "GET", "/admin/api/inventory", testToken)
	if code != 200 {
		t.Fatalf("%d %v", code, body)
	}
	devs := body["devices"].([]any)
	dev := func(i int) map[string]any { return devs[i].(map[string]any) }
	model := func(i, j int) map[string]any { return dev(i)["models"].([]any)[j].(map[string]any) }

	if dev(0)["bytes"].(float64) != 15 || model(0, 0)["name"] != "a.gguf" || model(0, 0)["loaded_by"].([]any)[0] != "a" ||
		model(0, 1)["loaded_by"] != nil {
		t.Fatalf("desktop: %v", dev(0))
	}
	if model(1, 0)["name"] != "b.gguf" || model(1, 0)["loaded_by"].([]any)[0] != "b" {
		t.Fatalf("sff: %v", dev(1))
	}
	if dev(2)["error"] == nil || len(dev(2)["models"].([]any)) != 0 {
		t.Fatalf("jetson: %v", dev(2))
	}
}

func TestInventoryConfig(t *testing.T) {
	adm := &AdminConfig{TokenFile: "x", token: testToken}
	w := []WorkerConfig{{Name: "a", URL: "http://x"}}
	for i, c := range []struct {
		cfg Config
		ok  bool
	}{
		{Config{Workers: w, Inventory: []InventorySource{{Device: "d", Dirs: []string{"/m"}}}}, false},
		{Config{Admin: adm, Workers: w, Inventory: []InventorySource{{Device: "d"}}}, false},
		{Config{Admin: adm, Workers: w, Inventory: []InventorySource{{Device: "d", Dirs: []string{"/m"}, URL: "http://y"}}}, false},
		{Config{Admin: adm, Workers: w, Inventory: []InventorySource{{Device: "d", URL: "http://y", Workers: []string{"nope"}}}}, false},
		{Config{Admin: adm, Workers: w, Inventory: []InventorySource{{Device: "d", URL: "http://y", Workers: []string{"a"}}}}, true},
	} {
		if err := c.cfg.normalize(); (err == nil) != c.ok {
			t.Errorf("case %d: %v", i, err)
		}
	}
}
