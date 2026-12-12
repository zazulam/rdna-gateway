package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "test-admin-token-0123456789abcdef"

type cmdLog struct {
	mu   sync.Mutex
	ran  []string
	fail map[string]bool
}

func (l *cmdLog) run(_ context.Context, argv []string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ran = append(l.ran, strings.Join(argv, " "))
	if l.fail[argv[0]] {
		return "boom", errors.New("exit status 1")
	}
	return "", nil
}

func (l *cmdLog) got() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.ran...)
}

// adminGateway has workers a (with pause/resume commands) and b (without).
func adminGateway(t *testing.T, mod func(*Config)) (*Gateway, string, *fakeWorker, *cmdLog) {
	t.Helper()
	a, b := newFake(t, "a"), newFake(t, "b")
	g, srv := newTestGateway(t, func(c *Config) {
		c.Policy = PolicyLeastLoaded
		c.Admin = &AdminConfig{TokenFile: "unused", token: testToken}
		c.Workers[0].Pause = []string{"stop-a"}
		c.Workers[0].Resume = []string{"start-a"}
		if mod != nil {
			mod(c)
		}
	}, a, b)
	cmds := &cmdLog{fail: map[string]bool{}}
	g.run = cmds.run
	g.drainPoll = 5 * time.Millisecond
	return g, srv.URL, a, cmds
}

// longJobOnA starts a request that holds worker a until gate closes. b is
// briefly kept out of routing so the job can only land on a.
func longJobOnA(t *testing.T, g *Gateway, base string, a *fakeWorker, gate chan struct{}) chan struct{} {
	t.Helper()
	a.mu.Lock()
	a.block = gate
	a.mu.Unlock()
	wb := g.router.workers[1]
	wb.admin.Store(adminPaused)
	done := make(chan struct{})
	go func() { defer close(done); send(t, base, newConvo(system, "long job"), "") }()
	waitFor(t, func() bool { return g.router.workers[0].inflight.Load() == 1 })
	wb.admin.Store(adminServing)
	return done
}

func release(a *fakeWorker, gate chan struct{}) {
	a.mu.Lock()
	a.block = nil
	a.mu.Unlock()
	close(gate)
}

func adminCall(t *testing.T, base, method, path, token string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, base+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestAdminNeedsToken(t *testing.T) {
	_, base, _, _ := adminGateway(t, nil)
	for _, tok := range []string{"", "wrong", testToken + "x"} {
		if code, _ := adminCall(t, base, "GET", "/admin/api/workers", tok); code != http.StatusUnauthorized {
			t.Fatalf("token %q: want 401, got %d", tok, code)
		}
		if code, _ := adminCall(t, base, "POST", "/admin/api/workers/a/pause", tok); code != http.StatusUnauthorized {
			t.Fatalf("token %q: pause want 401, got %d", tok, code)
		}
	}
	// The page itself carries no data and no token.
	resp, err := http.Get(base + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(page), "<title>Gateway</title>") || strings.Contains(string(page), testToken) ||
		resp.Header.Get("X-Frame-Options") != "DENY" || !strings.Contains(resp.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("page: %d %v", resp.StatusCode, resp.Header)
	}
	// GET can't change anything.
	if code, _ := adminCall(t, base, "GET", "/admin/api/workers/a/pause", testToken); code != http.StatusNotFound {
		t.Fatalf("GET pause: want 404, got %d", code)
	}
}

func TestAdminOffByDefault(t *testing.T) {
	a := newFake(t, "a")
	_, srv := newTestGateway(t, nil, a)
	for _, p := range []string{"/admin", "/admin/api/workers"} {
		if code, _ := adminCall(t, srv.URL, "GET", p, testToken); code != http.StatusNotFound {
			t.Fatalf("%s: want 404, got %d", p, code)
		}
	}
}

// A pause stops routing at once, lets the running request finish, then runs
// the pause command; resume runs the resume command and routing comes back.
func TestPauseDrainsThenUnloads(t *testing.T) {
	g, base, a, cmds := adminGateway(t, nil)
	wa := g.router.workers[0]

	gate := make(chan struct{})
	done := longJobOnA(t, g, base, a, gate)

	if code, body := adminCall(t, base, "POST", "/admin/api/workers/a/pause", testToken); code != http.StatusAccepted || body["state"] != "draining" {
		t.Fatalf("pause: %d %v", code, body)
	}
	// New work goes to b while a drains, and a is out of /v1/models' workers.
	if w, _, _ := send(t, base, newConvo("other "+system, "x"), ""); w != "b" {
		t.Fatalf("routed to %s while a drains", w)
	}
	time.Sleep(30 * time.Millisecond)
	if len(cmds.got()) != 0 || wa.admin.Load() != adminDraining {
		t.Fatalf("unloaded before the request finished: %v", cmds.got())
	}

	release(a, gate)
	<-done
	waitFor(t, func() bool { return wa.admin.Load() == adminPaused })
	if got := cmds.got(); len(got) != 1 || got[0] != "stop-a" {
		t.Fatalf("commands %v", got)
	}
	if code, _ := adminCall(t, base, "POST", "/admin/api/workers/a/pause", testToken); code != http.StatusConflict {
		t.Fatalf("second pause: want 409, got %d", code)
	}

	if code, body := adminCall(t, base, "POST", "/admin/api/workers/a/resume", testToken); code != http.StatusAccepted || body["state"] != "serving" {
		t.Fatalf("resume: %d %v", code, body)
	}
	if got := cmds.got(); len(got) != 2 || got[1] != "start-a" {
		t.Fatalf("commands %v", got)
	}
	if !wa.routable() {
		t.Fatal("a should be routable again")
	}
}

func TestResumeWhileDrainingCallsItOff(t *testing.T) {
	g, base, a, cmds := adminGateway(t, nil)
	wa := g.router.workers[0]
	gate := make(chan struct{})
	done := longJobOnA(t, g, base, a, gate)

	adminCall(t, base, "POST", "/admin/api/workers/a/pause", testToken)
	if code, _ := adminCall(t, base, "POST", "/admin/api/workers/a/resume", testToken); code != http.StatusAccepted {
		t.Fatalf("resume: %d", code)
	}
	release(a, gate)
	<-done
	time.Sleep(30 * time.Millisecond)
	if got := cmds.got(); len(got) != 0 || wa.admin.Load() != adminServing {
		t.Fatalf("a drain that was called off must run nothing: %v state %d", got, wa.admin.Load())
	}
}

func TestPauseNowAndDrainTimeout(t *testing.T) {
	g, base, a, cmds := adminGateway(t, func(c *Config) { c.Admin.DrainTimeout = Duration(time.Hour) })
	wa := g.router.workers[0]
	gate := make(chan struct{})
	done := longJobOnA(t, g, base, a, gate)
	t.Cleanup(func() { release(a, gate); <-done })

	adminCall(t, base, "POST", "/admin/api/workers/a/pause", testToken)
	time.Sleep(20 * time.Millisecond)
	if wa.admin.Load() != adminDraining {
		t.Fatal("should still be draining")
	}
	// "Pause now" on a draining worker ends the wait.
	if code, _ := adminCall(t, base, "POST", "/admin/api/workers/a/pause?now=1", testToken); code != http.StatusAccepted {
		t.Fatalf("pause now: %d", code)
	}
	waitFor(t, func() bool { return wa.admin.Load() == adminPaused })
	if got := cmds.got(); len(got) != 1 {
		t.Fatalf("commands %v", got)
	}

	// And the drain timeout ends it on its own.
	g2, base2, a2, cmds2 := adminGateway(t, func(c *Config) { c.Admin.DrainTimeout = Duration(50 * time.Millisecond) })
	gate2 := make(chan struct{})
	done2 := longJobOnA(t, g2, base2, a2, gate2)
	t.Cleanup(func() { release(a2, gate2); <-done2 })
	adminCall(t, base2, "POST", "/admin/api/workers/a/pause", testToken)
	waitFor(t, func() bool { return g2.router.workers[0].admin.Load() == adminPaused })
	if got := cmds2.got(); len(got) != 1 {
		t.Fatalf("commands %v", got)
	}
}

// Without commands, a pause only stops routing; a failed resume command
// leaves the worker paused with the error shown.
func TestPauseWithoutCommandsAndFailedResume(t *testing.T) {
	g, base, _, cmds := adminGateway(t, nil)
	wb := g.router.workers[1]
	adminCall(t, base, "POST", "/admin/api/workers/b/pause", testToken)
	waitFor(t, func() bool { return wb.admin.Load() == adminPaused })
	if len(cmds.got()) != 0 || !wb.healthy.Load() || wb.routable() {
		t.Fatalf("b: cmds %v healthy %v routable %v", cmds.got(), wb.healthy.Load(), wb.routable())
	}
	adminCall(t, base, "POST", "/admin/api/workers/b/resume", testToken)

	wa := g.router.workers[0]
	cmds.fail["start-a"] = true
	adminCall(t, base, "POST", "/admin/api/workers/a/pause", testToken)
	waitFor(t, func() bool { return wa.admin.Load() == adminPaused })
	code, body := adminCall(t, base, "POST", "/admin/api/workers/a/resume", testToken)
	if code != http.StatusConflict || wa.admin.Load() != adminPaused {
		t.Fatalf("failed resume: %d %v state %d", code, body, wa.admin.Load())
	}
	_, st := adminCall(t, base, "GET", "/admin/api/workers", testToken)
	ws := st["workers"].([]any)
	if e, _ := ws[0].(map[string]any)["error"].(string); !strings.Contains(e, "resume command failed") {
		t.Fatalf("status %v", ws[0])
	}
}

func TestAdminConfig(t *testing.T) {
	dir := t.TempDir()
	short := filepath.Join(dir, "short")
	good := filepath.Join(dir, "good")
	os.WriteFile(short, []byte("abc\n"), 0o600)
	os.WriteFile(good, []byte(testToken+"\n"), 0o600)
	w := []WorkerConfig{{Name: "a", URL: "http://x"}}
	cases := []struct {
		cfg  Config
		want string
	}{
		{Config{Admin: &AdminConfig{}, Workers: w}, "token_file"},
		{Config{Admin: &AdminConfig{TokenFile: filepath.Join(dir, "missing")}, Workers: w}, "token_file"},
		{Config{Admin: &AdminConfig{TokenFile: short}, Workers: w}, "shorter"},
		{Config{Workers: []WorkerConfig{{Name: "a", URL: "http://x", Pause: []string{"p"}, Resume: []string{"r"}}}}, "admin is off"},
		{Config{Admin: &AdminConfig{TokenFile: good}, Workers: []WorkerConfig{{Name: "a", URL: "http://x", Pause: []string{"p"}}}}, "both"},
		{Config{Admin: &AdminConfig{TokenFile: good}, Workers: w}, ""},
	}
	for i, c := range cases {
		err := c.cfg.normalize()
		if (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("case %d: got %v, want %q", i, err, c.want)
		}
	}
}
