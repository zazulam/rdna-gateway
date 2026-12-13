package gateway

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const routerKey = "router-key-0123456789abcdef"

// fakeRouter imitates llama-server in router mode with --models-max 1 and
// --no-models-autoload: presets load in the background, "broken" never does,
// and everything but /health needs the API key.
type fakeRouter struct {
	srv *httptest.Server

	mu       sync.Mutex
	state    map[string]string // id -> loaded/loading/unloaded/failed
	order    []string
	loads    []string
	noKey    int
	inflight chan struct{} // if non-nil, completions wait on it
}

func newFakeRouter(t *testing.T, loaded string, presets ...string) *fakeRouter {
	f := &fakeRouter{state: map[string]string{}, order: presets}
	for _, p := range presets {
		f.state[p] = "unloaded"
	}
	if loaded != "" {
		f.state[loaded] = "loaded"
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeRouter) serve(rw http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		io.WriteString(rw, `{"status":"ok"}`)
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+routerKey {
		f.mu.Lock()
		f.noKey++
		f.mu.Unlock()
		http.Error(rw, `{"error":{"message":"Invalid API Key"}}`, http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	model := func() string {
		var b struct{ Model string }
		json.NewDecoder(r.Body).Decode(&b)
		return b.Model
	}
	switch r.URL.Path {
	case "/models", "/v1/models":
		var data []map[string]any
		for _, id := range f.order {
			st := map[string]any{"value": f.state[id]}
			if f.state[id] == "failed" {
				st = map[string]any{"value": "unloaded", "failed": true, "exit_code": 1}
			}
			data = append(data, map[string]any{"id": id, "aliases": []string{}, "status": st})
		}
		json.NewEncoder(rw).Encode(map[string]any{"data": data})
	case "/models/load":
		id := model()
		if _, ok := f.state[id]; !ok {
			http.Error(rw, `{"error":{"message":"File Not Found"}}`, http.StatusNotFound)
			return
		}
		if f.state[id] == "loaded" { // what llama-server answers
			http.Error(rw, `{"error":{"code":400,"message":"model is already running"}}`, http.StatusBadRequest)
			return
		}
		f.loads = append(f.loads, id)
		for k, v := range f.state { // models-max 1
			if v == "loaded" {
				f.state[k] = "unloaded"
			}
		}
		f.state[id] = "loading"
		go func() {
			time.Sleep(30 * time.Millisecond)
			f.mu.Lock()
			if id == "broken" {
				f.state[id] = "failed"
			} else {
				f.state[id] = "loaded"
			}
			f.mu.Unlock()
		}()
		io.WriteString(rw, `{"success":true}`)
	case "/models/unload":
		f.state[model()] = "unloaded"
		io.WriteString(rw, `{"success":true}`)
	case "/metrics":
		m := r.URL.Query().Get("model")
		if m == "" {
			http.Error(rw, `{"error":{"message":"model name is missing from the request"}}`, http.StatusBadRequest)
			return
		}
		fmt.Fprintf(rw, "llamacpp:requests_processing{model=%q} 0\n", m)
	case "/props":
		fmt.Fprintf(rw, `{"model_path":"/models/%s.gguf"}`, r.URL.Query().Get("model"))
	case "/v1/chat/completions":
		id := model()
		if f.state[id] != "loaded" {
			http.Error(rw, `{"error":{"code":400,"message":"model is not loaded"}}`, http.StatusBadRequest)
			return
		}
		blk := f.inflight
		f.mu.Unlock()
		if blk != nil {
			<-blk
		}
		f.mu.Lock()
		rw.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(rw, "data: {\"choices\":[{\"delta\":{\"content\":\"hi from %s\"}}]}\n\n", id)
		io.WriteString(rw, "data: [DONE]\n\n")
	default:
		http.NotFound(rw, r)
	}
}

func (f *fakeRouter) loaded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, id := range f.order {
		if f.state[id] == "loaded" {
			out = append(out, id)
		}
	}
	return out
}

func routerGateway(t *testing.T, f *fakeRouter) (*Gateway, string, *Worker) {
	t.Helper()
	keyFile := filepath.Join(t.TempDir(), "key")
	os.WriteFile(keyFile, []byte(routerKey+"\n"), 0o600)
	cfg := &Config{Policy: PolicyLeastLoaded,
		Admin:   &AdminConfig{TokenFile: "unused", token: testToken},
		Workers: []WorkerConfig{{Name: "r", URL: f.srv.URL, Router: true, APIKeyFile: keyFile}}}
	g, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	g.logf = t.Logf
	g.drainPoll = 5 * time.Millisecond
	g.checkAllSync(t.Context())
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	return g, srv.URL, g.router.workers[0]
}

func chat(t *testing.T, base, model string) (int, string) {
	t.Helper()
	resp, err := http.Post(base+"/v1/chat/completions", "application/json",
		strings.NewReader(`{"model":"`+model+`","stream":true,"messages":[{"role":"user","content":"hi"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestRouterWorkerRoutesOnlyLoadedModels(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	_, base, w := routerGateway(t, f)
	if got := w.Models(); len(got) != 1 || got[0] != "gpt" {
		t.Fatalf("models %v", got)
	}
	if code, body := chat(t, base, "gpt"); code != 200 || !strings.Contains(body, "hi from gpt") {
		t.Fatalf("gpt: %d %s", code, body)
	}
	// An unloaded preset is refused by the gateway, never sent to load.
	if code, _ := chat(t, base, "qwen"); code != http.StatusServiceUnavailable {
		t.Fatalf("qwen unloaded: want 503, got %d", code)
	}
	resp, _ := http.Get(base + "/metrics/workers/r")
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), `model="gpt"`) {
		t.Fatalf("metrics relay: %d %s", resp.StatusCode, b)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.noKey != 0 {
		t.Fatalf("%d calls went without the worker's key", f.noKey)
	}
	if len(f.loads) != 0 {
		t.Fatalf("nothing should have been loaded: %v", f.loads)
	}
}

// A switch waits for the running request, then loads the new preset.
func TestRouterSwitchDrainsThenLoads(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	_, base, w := routerGateway(t, f)
	gate := make(chan struct{})
	f.mu.Lock()
	f.inflight = gate
	f.mu.Unlock()
	done := make(chan struct{})
	go func() { defer close(done); chat(t, base, "gpt") }()
	waitFor(t, func() bool { return w.inflight.Load() == 1 })

	code, st := adminCall(t, base, "POST", "/admin/api/workers/r/load?model=qwen", testToken)
	if code != http.StatusAccepted || st["state"] != "draining" || st["target"] != "qwen" {
		t.Fatalf("load: %d %v", code, st)
	}
	time.Sleep(30 * time.Millisecond)
	if l := f.loaded(); len(l) != 1 || l[0] != "gpt" {
		t.Fatalf("switched before the request finished: %v", l)
	}
	f.mu.Lock()
	f.inflight = nil
	f.mu.Unlock()
	close(gate)
	<-done
	waitFor(t, func() bool { return w.admin.Load() == adminServing && w.serves("qwen") })
	if code, body := chat(t, base, "qwen"); code != 200 || !strings.Contains(body, "hi from qwen") {
		t.Fatalf("qwen: %d %s", code, body)
	}
	if code, _ := adminCall(t, base, "POST", "/admin/api/workers/r/load?model=nope", testToken); code != http.StatusConflict {
		t.Fatalf("unknown preset: %d", code)
	}
}

func TestRouterFailedSwitchRollsBack(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "broken")
	g, base, w := routerGateway(t, f)
	adminCall(t, base, "POST", "/admin/api/workers/r/load?model=broken", testToken)
	waitFor(t, func() bool {
		return w.admin.Load() == adminServing && g.workerStatus(w).Target == "" && len(f.loaded()) == 1
	})
	if l := f.loaded(); l[0] != "gpt" {
		t.Fatalf("loaded %v", l)
	}
	_, st := adminCall(t, base, "GET", "/admin/api/workers", testToken)
	e := st["workers"].([]any)[0].(map[string]any)["error"].(string)
	if !strings.Contains(e, "broken failed") || !strings.Contains(e, "back on gpt") {
		t.Fatalf("error %q", e)
	}
	if code, _ := chat(t, base, "gpt"); code != 200 {
		t.Fatalf("gpt after rollback: %d", code)
	}
}

// Pause unloads (freeing the GPU on any host); resume loads it back; a
// switch from paused loads the chosen preset.
func TestRouterPauseResumeAndLoadFromPaused(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	_, base, w := routerGateway(t, f)
	adminCall(t, base, "POST", "/admin/api/workers/r/pause", testToken)
	waitFor(t, func() bool { return w.admin.Load() == adminPaused })
	if l := f.loaded(); len(l) != 0 {
		t.Fatalf("still loaded: %v", l)
	}
	if code, _ := adminCall(t, base, "POST", "/admin/api/workers/r/resume", testToken); code != http.StatusAccepted {
		t.Fatalf("resume: %d", code)
	}
	if l := f.loaded(); len(l) != 1 || l[0] != "gpt" || w.admin.Load() != adminServing {
		t.Fatalf("after resume: %v state %d", l, w.admin.Load())
	}

	adminCall(t, base, "POST", "/admin/api/workers/r/pause", testToken)
	waitFor(t, func() bool { return w.admin.Load() == adminPaused })
	adminCall(t, base, "POST", "/admin/api/workers/r/load?model=qwen", testToken)
	waitFor(t, func() bool { return w.admin.Load() == adminServing && w.serves("qwen") })
	if l := f.loaded(); len(l) != 1 || l[0] != "qwen" {
		t.Fatalf("after load from paused: %v", l)
	}
}

func TestRouterConfig(t *testing.T) {
	for i, wc := range []WorkerConfig{
		{Name: "a", URL: "http://x", Router: true, Models: []string{"m"}},
		{Name: "a", URL: "http://x", Router: true, Pause: []string{"p"}, Resume: []string{"r"}},
		{Name: "a", URL: "http://x", APIKeyFile: filepath.Join(t.TempDir(), "missing")},
	} {
		c := Config{Admin: &AdminConfig{TokenFile: "x", token: testToken}, Workers: []WorkerConfig{wc}}
		if err := c.normalize(); err == nil {
			t.Errorf("case %d should be refused", i)
		}
	}
}

// A router that loaded the paused worker's model by itself (its
// load-on-startup after a restart, or a load by hand) resumes without an
// error: the gateway sees it loaded and routes to it again.
func TestRouterResumeWhenAlreadyLoaded(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	_, base, w := routerGateway(t, f)
	adminCall(t, base, "POST", "/admin/api/workers/r/pause", testToken)
	waitFor(t, func() bool { return w.admin.Load() == adminPaused })
	if _, body := adminCall(t, base, "GET", "/admin/api/workers", testToken); fmt.Sprint(body["workers"].([]any)[0].(map[string]any)["unloaded"]) != "[gpt]" {
		t.Fatalf("paused worker should say what it unloaded: %v", body["workers"])
	}
	f.mu.Lock()
	f.state["gpt"] = "loaded"
	loads := len(f.loads)
	f.mu.Unlock()
	if code, body := adminCall(t, base, "POST", "/admin/api/workers/r/resume", testToken); code != http.StatusAccepted {
		t.Fatalf("resume: %d %v", code, body)
	}
	f.mu.Lock()
	again := len(f.loads) - loads
	f.mu.Unlock()
	if again != 0 || w.admin.Load() != adminServing || !w.serves("gpt") {
		t.Fatalf("loads %d, state %d, serves gpt %v", again, w.admin.Load(), w.serves("gpt"))
	}
}

// The admin page's Activity list and per-worker numbers.
func TestAdminEventsAndStats(t *testing.T) {
	f := newFakeRouter(t, "gpt", "gpt", "qwen")
	g, base, w := routerGateway(t, f)
	g.cfg.Inventory = []InventorySource{{Device: "box", Dirs: []string{t.TempDir()}, Workers: []string{"r"}}}
	if code, _ := chat(t, base, "gpt"); code != http.StatusOK {
		t.Fatalf("chat: %d", code)
	}
	adminCall(t, base, "POST", "/admin/api/workers/r/pause", testToken)
	waitFor(t, func() bool { return w.admin.Load() == adminPaused })
	adminCall(t, base, "POST", "/admin/api/workers/r/resume", testToken)

	code, body := adminCall(t, base, "GET", "/admin/api/events", testToken)
	if code != http.StatusOK {
		t.Fatalf("events: %d", code)
	}
	var tos []string
	var last float64
	for _, e := range body["events"].([]any) {
		m := e.(map[string]any)
		if m["worker"] != "r" || m["kind"] != "admin" || m["time"] == "" {
			t.Fatalf("event %v", m)
		}
		tos = append(tos, m["to"].(string))
		last = m["seq"].(float64)
	}
	if strings.Join(tos, ",") != "draining,paused,serving" {
		t.Fatalf("events %v", tos)
	}
	if _, body := adminCall(t, base, "GET", fmt.Sprintf("/admin/api/events?after=%d", int(last)), testToken); len(body["events"].([]any)) != 0 {
		t.Fatalf("after %d: %v", int(last), body["events"])
	}

	_, body = adminCall(t, base, "GET", "/admin/api/workers", testToken)
	ws := body["workers"].([]any)[0].(map[string]any)
	st := ws["stats"].(map[string]any)
	if ws["device"] != "box" || st["requests"].(float64) != 1 || st["failures"].(float64) != 0 {
		t.Fatalf("worker %v", ws)
	}
}
