package gateway

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zazulam/rdna-gateway/internal/modelmgr"
)

const hubRev = "89abcdef0123456789abcdef0123456789abcdef"

// miniHub is a Hugging Face stand-in with one repository and one file.
func miniHub(t *testing.T) *httptest.Server {
	data := bytes.Repeat([]byte("m"), 1000)
	sum := sha256.Sum256(data)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/models":
			json.NewEncoder(rw).Encode([]map[string]any{{"id": "acme/tiny-GGUF", "downloads": 5}})
		case "/api/models/acme/tiny-GGUF/revision/main":
			json.NewEncoder(rw).Encode(map[string]string{"sha": hubRev})
		case "/api/models/acme/tiny-GGUF/tree/" + hubRev:
			json.NewEncoder(rw).Encode([]map[string]any{{"type": "file", "path": "tiny-Q4.gguf", "size": len(data),
				"lfs": map[string]any{"oid": hex.EncodeToString(sum[:]), "size": len(data)}}})
		case "/acme/tiny-GGUF/resolve/" + hubRev + "/tiny-Q4.gguf":
			rw.Write(data)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func adminJSON(t *testing.T, base, method, path, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, base+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// A device's hwmetrics control API, reached through the gateway: search,
// list, download, then a preset for the downloaded file.
func TestDeviceDownloadAndPresetThroughTheGateway(t *testing.T) {
	hub := miniHub(t)
	dir := t.TempDir()
	presets := filepath.Join(t.TempDir(), "presets.ini")
	os.WriteFile(presets, []byte("[*]\nngl = 999\n"), 0o644)
	const agentToken = "agent-token-agent-token-0001"
	agent := httptest.NewServer(&modelmgr.Control{Token: agentToken, PresetsFile: presets,
		Manager: &modelmgr.Manager{Dir: dir, HF: &modelmgr.HF{Base: hub.URL, Client: modelmgr.HTTPClient(true)}}})
	t.Cleanup(agent.Close)

	f := newFakeRouter(t, "gpt", "gpt")
	g, base, _ := routerGateway(t, f)
	g.cfg.Inventory = []InventorySource{{Device: "sff", URL: agent.URL + "/models", Workers: []string{"r"}, controlToken: agentToken}}
	if err := g.setupModelControl(); err != nil {
		t.Fatal(err)
	}
	g.hf.Base = hub.URL
	g.hf.Client = modelmgr.HTTPClient(true)

	if code, body := adminJSON(t, base, "GET", "/admin/api/hf/search?q=tiny", ""); code != 200 || fmt.Sprint(body["repos"]) == "[]" {
		t.Fatalf("search: %d %v", code, body)
	}
	code, list := adminJSON(t, base, "GET", "/admin/api/hf/files?repo=acme/tiny-GGUF", "")
	if code != 200 || list["revision"] != hubRev {
		t.Fatalf("files: %d %v", code, list)
	}
	req := fmt.Sprintf(`{"repo":"acme/tiny-GGUF","revision":%q,"files":["tiny-Q4.gguf"]}`, hubRev)
	if code, body := adminJSON(t, base, "POST", "/admin/api/devices/sff/downloads", req); code != http.StatusAccepted {
		t.Fatalf("download: %d %v", code, body)
	}
	waitFor(t, func() bool {
		_, body := adminJSON(t, base, "GET", "/admin/api/devices", "")
		d := body["devices"].([]any)[0].(map[string]any)
		dl := d["downloads"].([]any)
		return len(dl) == 1 && dl[0].(map[string]any)["state"] == "done"
	})
	if _, err := os.Stat(filepath.Join(dir, "tiny-Q4.gguf")); err != nil {
		t.Fatal(err)
	}
	_, body := adminJSON(t, base, "GET", "/admin/api/devices", "")
	d := body["devices"].([]any)[0].(map[string]any)
	if info := d["info"].(map[string]any); info["dir"] != nil && info["dir"] != "" {
		t.Fatalf("the page was told the host's path: %v", info)
	}

	p := `{"id":"tiny","alias":"tiny:1b","file":"tiny-Q4.gguf","ctx_size":8192,"source":"acme/tiny-GGUF@89abcdef0123"}`
	if code, body := adminJSON(t, base, "POST", "/admin/api/devices/sff/presets", p); code != http.StatusCreated {
		t.Fatalf("preset: %d %v", code, body)
	}
	b, _ := os.ReadFile(presets)
	if !strings.Contains(string(b), "[tiny]\nalias = tiny:1b\nmodel = "+filepath.Join(dir, "tiny-Q4.gguf")+"\nctx-size = 8192\n") {
		t.Fatalf("presets:\n%s", b)
	}

	// Only the listed actions pass, and only with the admin token.
	for _, a := range []string{"restart", "info", "downloads/x/../../restart", "presets/a/b/remove"} {
		if code, _ := adminJSON(t, base, "POST", "/admin/api/devices/sff/"+a, ""); code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d", a, code)
		}
	}
	if code, _ := adminCall(t, base, "POST", "/admin/api/devices/sff/downloads", ""); code != http.StatusUnauthorized {
		t.Fatalf("no token: %d", code)
	}
	if code, _ := adminJSON(t, base, "POST", "/admin/api/devices/nope/downloads", req); code != http.StatusNotFound {
		t.Fatalf("unknown device: %d", code)
	}
}

// Restart: pause, run the device's restart command, wait for the router,
// resume with the model it had.
func TestRestartRouterPausesRestartsResumes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses /bin/sh")
	}
	marker := filepath.Join(t.TempDir(), "restarted")
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	g, base, w := routerGateway(t, f)
	g.cfg.Inventory = []InventorySource{{Device: "box", Dirs: []string{t.TempDir()}, Workers: []string{"r"},
		DownloadDir: t.TempDir(), RouterRestart: []string{"/bin/sh", "-c", "touch " + marker}}}
	if err := g.setupModelControl(); err != nil {
		t.Fatal(err)
	}
	if code, body := adminJSON(t, base, "POST", "/admin/api/workers/r/restart", ""); code != http.StatusAccepted {
		t.Fatalf("restart: %d %v", code, body)
	}
	if code, _ := adminJSON(t, base, "POST", "/admin/api/workers/r/restart", ""); code != http.StatusConflict {
		t.Fatalf("second restart while one runs: %d", code)
	}
	waitFor(t, func() bool {
		for _, e := range g.events.after(0) {
			if e.To == "router restarted" {
				return w.admin.Load() == adminServing
			}
		}
		return false
	})
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("the restart command didn't run")
	}
	if l := f.loaded(); len(l) != 1 || l[0] != "gpt" {
		t.Fatalf("loaded after restart: %v", l)
	}
	var tos []string
	for _, e := range g.events.after(0) {
		tos = append(tos, e.To)
	}
	if got := strings.Join(tos, ","); got != "draining,restarting router,paused,router restarted,serving" {
		t.Fatalf("events %s", got)
	}
}

// Odd ids are refused before they reach a device (they used to panic the
// in-process call), and other actions wait while a router restarts.
func TestDeviceActionIDsAndRestartGuard(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt")
	g, base, w := routerGateway(t, f)
	g.cfg.Inventory = []InventorySource{{Device: "box", Dirs: []string{t.TempDir()}, Workers: []string{"r"}, DownloadDir: t.TempDir()}}
	if err := g.setupModelControl(); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"presets/a%20b/remove", "downloads/a%0Ab/cancel", "presets/..%2Fx/remove"} {
		if code, _ := adminJSON(t, base, "POST", "/admin/api/devices/box/"+a, ""); code != http.StatusNotFound {
			t.Fatalf("%s: %d", a, code)
		}
	}
	if code, _ := adminJSON(t, base, "POST", "/admin/api/devices/box/downloads/abc123/cancel", ""); code != http.StatusConflict {
		t.Fatalf("plain id: %d", code)
	}
	w.ctl.restarting.Store(true)
	defer w.ctl.restarting.Store(false)
	for _, a := range []string{"pause", "resume", "load?model=gpt"} {
		if code, _ := adminJSON(t, base, "POST", "/admin/api/workers/r/"+a, ""); code != http.StatusConflict {
			t.Fatalf("%s during a restart: %d", a, code)
		}
	}
}
