package gateway

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zazulam/rdna-gateway/internal/hw"
	"github.com/zazulam/rdna-gateway/internal/otlp"
)

// A worker's admin state. Only a serving worker is routed to.
const (
	adminServing  int32 = iota
	adminDraining       // no new requests; waiting for in-flight ones, then the pause command
	adminPaused
)

var adminStateNames = [...]string{"serving", "draining", "paused"}

// adminCtl is a worker's pause bookkeeping. The state itself is
// Worker.admin, so the router reads it without a lock. op serializes the
// pause and resume commands; mu guards the fields and is never held while a
// command runs, so status reads stay quick.
type adminCtl struct {
	op       sync.Mutex
	mu       sync.Mutex
	since    time.Time
	cancel   context.CancelFunc // stops a drain in progress
	hurry    chan struct{}      // closed to end a drain early ("pause now")
	unloaded bool               // the pause command ran (or a router unloaded), so resume undoes it
	lastErr  string
	// Router workers: target is the preset a switch is loading ("" for a
	// plain pause); prev is what was loaded before, for resume and rollback.
	target string
	prev   []string
	// restarting is set while a router restart (restartRouter) runs.
	restarting atomic.Bool
}

// cmdTimeout bounds a pause or resume command.
const cmdTimeout = 90 * time.Second

//go:embed admin.html
var adminPage []byte

// runCommand runs argv on this host. Tests replace Gateway.run.
func runCommand(ctx context.Context, argv []string) (string, error) {
	out, err := exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// serveAdmin serves the page at /admin and the API under /admin/api/. The
// page holds no data, so it is served to anyone who can reach the gateway;
// every API call needs the admin token.
func (g *Gateway) serveAdmin(rw http.ResponseWriter, req *http.Request) {
	if g.cfg.Admin == nil {
		http.NotFound(rw, req)
		return
	}
	h := rw.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	if req.URL.Path == "/admin" || req.URL.Path == "/admin/" {
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("Content-Type", "text/html; charset=utf-8")
		rw.Write(adminPage)
		return
	}
	if !g.adminAuthorized(req) {
		writeErr(rw, http.StatusUnauthorized, "invalid or missing admin token")
		return
	}
	switch rest := strings.TrimPrefix(req.URL.Path, "/admin/api/"); {
	case rest == "workers" && req.Method == http.MethodGet:
		g.serveAdminStatus(rw, req)
	case rest == "events" && req.Method == http.MethodGet:
		g.serveEvents(rw, req)
	case rest == "devices" && req.Method == http.MethodGet:
		g.serveDevices(rw, req)
	case strings.HasPrefix(rest, "devices/") && req.Method == http.MethodPost:
		g.serveDeviceAction(rw, req, strings.TrimPrefix(rest, "devices/"))
	case strings.HasPrefix(rest, "hf/") && req.Method == http.MethodGet:
		g.serveHF(rw, req, strings.TrimPrefix(rest, "hf/"))
	case rest == "inventory" && req.Method == http.MethodGet:
		g.serveInventory(rw, req)
	case strings.HasPrefix(rest, "workers/") && req.Method == http.MethodPost:
		name, action, _ := strings.Cut(strings.TrimPrefix(rest, "workers/"), "/")
		w := g.workerNamed(name)
		if w == nil {
			writeErr(rw, http.StatusNotFound, "no worker "+name)
			return
		}
		if w.ctl.restarting.Load() {
			writeErr(rw, http.StatusConflict, "the router is restarting; try again when it's back")
			return
		}
		var err error
		switch action {
		case "pause":
			err = g.pause(w, req.URL.Query().Get("now") == "1", clientAddr(req))
		case "resume":
			err = g.resume(w, clientAddr(req))
		case "load":
			err = g.switchModel(w, req.URL.Query().Get("model"), req.URL.Query().Get("now") == "1", clientAddr(req))
		case "restart":
			err = g.restartRouter(w, clientAddr(req))
		default:
			writeErr(rw, http.StatusNotFound, "unknown action "+action)
			return
		}
		if err != nil {
			writeErr(rw, http.StatusConflict, err.Error())
			return
		}
		writeJSON(rw, http.StatusAccepted, g.workerStatus(w))
	default:
		writeErr(rw, http.StatusNotFound, "unsupported admin call")
	}
}

func (g *Gateway) adminAuthorized(req *http.Request) bool {
	got, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
	return ok && subtle.ConstantTimeCompare([]byte(got), []byte(g.cfg.Admin.token)) == 1
}

func clientAddr(req *http.Request) string {
	if i := strings.LastIndexByte(req.RemoteAddr, ':'); i > 0 {
		return req.RemoteAddr[:i]
	}
	return req.RemoteAddr
}

func (g *Gateway) workerNamed(name string) *Worker {
	for _, w := range g.router.workers {
		if w.Name == name {
			return w
		}
	}
	return nil
}

var (
	errNotServing = errors.New("already pausing or paused")
	errNotPaused  = errors.New("not paused")
)

// pause stops routing to w at once, then in the background waits for its
// in-flight requests (up to DrainTimeout, or not at all with now) and runs
// its pause command. now on a worker already draining ends the wait.
func (g *Gateway) pause(w *Worker, now bool, by string) error {
	return g.startDrain(w, now, by, "")
}

// switchModel loads preset id on a router worker: drain like a pause, unload
// what is loaded, load id, and route again. If id fails to load, the model
// that was loaded before is loaded back. A paused worker just loads id.
func (g *Gateway) switchModel(w *Worker, id string, now bool, by string) error {
	if !w.Router {
		return errors.New("not a router worker")
	}
	known := false
	for _, p := range w.routerPresets() {
		known = known || p.ID == id
	}
	if !known {
		return fmt.Errorf("no preset %q on %s", id, w.Name)
	}
	c := &w.ctl
	c.mu.Lock()
	if w.admin.Load() == adminPaused {
		ctx, cancel := context.WithCancel(context.Background())
		hurry := make(chan struct{})
		close(hurry)
		c.since, c.cancel, c.hurry, c.lastErr, c.target = time.Now(), cancel, nil, "", id
		w.admin.Store(adminDraining)
		c.mu.Unlock()
		g.adminEvent(w, "loading "+id, by, "")
		go g.drainThenPause(ctx, w, hurry)
		return nil
	}
	c.mu.Unlock()
	return g.startDrain(w, now, by, id)
}

func (g *Gateway) startDrain(w *Worker, now bool, by, target string) error {
	c := &w.ctl
	c.mu.Lock()
	defer c.mu.Unlock()
	if now && w.admin.Load() == adminDraining && c.hurry != nil {
		close(c.hurry) // stop waiting for the drain
		c.hurry = nil
		g.adminEvent(w, "pausing now", by, "")
		return nil
	}
	if !w.admin.CompareAndSwap(adminServing, adminDraining) {
		return errNotServing
	}
	ctx, cancel := context.WithCancel(context.Background())
	hurry := make(chan struct{})
	if now {
		close(hurry)
	} else {
		c.hurry = hurry
	}
	c.since, c.cancel, c.lastErr, c.unloaded, c.target = time.Now(), cancel, "", false, target
	what := "draining"
	if target != "" {
		what = "draining to load " + target
	}
	g.adminEvent(w, what, by, "")
	go g.drainThenPause(ctx, w, hurry)
	return nil
}

func (g *Gateway) drainThenPause(ctx context.Context, w *Worker, hurry <-chan struct{}) {
	deadline := time.Now().Add(time.Duration(g.cfg.Admin.DrainTimeout))
wait:
	for w.inflight.Load() > 0 && time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return // resumed while draining
		case <-hurry:
			break wait
		case <-time.After(g.drainPoll):
		}
	}
	note := ""
	if left := w.inflight.Load(); left > 0 {
		note = fmt.Sprintf("%d request(s) still running were cut off", left)
	}
	c := &w.ctl
	c.op.Lock() // a resume arriving now waits, then undoes this pause
	defer c.op.Unlock()
	c.mu.Lock()
	if ctx.Err() != nil || w.admin.Load() != adminDraining {
		c.mu.Unlock()
		return
	}
	// Past the point of calling it off: from here a resume waits on op and
	// then undoes whatever this did.
	c.cancel, c.hurry = nil, nil
	c.mu.Unlock()
	if w.Router {
		g.routerPauseOrSwitch(ctx, w, note)
		return
	}
	var errMsg string
	if len(w.Pause) > 0 {
		cctx, cancel := context.WithTimeout(ctx, cmdTimeout)
		out, err := g.run(cctx, w.Pause)
		cancel()
		if err != nil {
			errMsg = commandError("pause", err, out)
		}
	}
	c.mu.Lock()
	c.unloaded = len(w.Pause) > 0 // even a failed command may have stopped something
	c.lastErr = errMsg
	c.cancel, c.hurry = nil, nil
	c.since = time.Now()
	w.admin.Store(adminPaused)
	c.mu.Unlock()
	g.adminEvent(w, "paused", "", strings.TrimSpace(note+" "+errMsg))
}

// resume undoes a pause: a drain in progress is called off; a finished
// pause runs the worker's resume command. Routing starts again once the
// worker passes a health check.
func (g *Gateway) resume(w *Worker, by string) error {
	c := &w.ctl
	c.mu.Lock()
	if w.admin.Load() == adminDraining && c.cancel != nil {
		// Still waiting for requests: call the drain off; its goroutine sees
		// the cancelled context.
		c.cancel()
		g.markServing(w)
		c.mu.Unlock()
		g.adminEvent(w, "serving", by, "drain called off")
		return nil
	}
	c.mu.Unlock()

	c.op.Lock() // waits for a pause command that is still running
	defer c.op.Unlock()
	c.mu.Lock()
	state, unloaded := w.admin.Load(), c.unloaded
	c.mu.Unlock()
	switch state {
	case adminServing:
		return errNotPaused
	case adminDraining: // called off by another resume and paused again meanwhile
		return errNotServing
	}
	if unloaded && w.Router {
		c.mu.Lock()
		prev := append([]string(nil), c.prev...)
		c.mu.Unlock()
		for _, id := range prev {
			if err := g.routerLoad(context.Background(), w, id); err != nil {
				msg := "resume: " + err.Error()
				c.mu.Lock()
				c.lastErr = msg
				c.mu.Unlock()
				g.adminEvent(w, "resume_failed", by, msg)
				return errors.New(msg)
			}
		}
	} else if unloaded && len(w.Resume) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		out, err := g.run(ctx, w.Resume)
		cancel()
		if err != nil {
			// Stay paused: the worker may not be coming back, and the page
			// should say why rather than show it as serving.
			msg := commandError("resume", err, out)
			c.mu.Lock()
			c.lastErr = msg
			c.mu.Unlock()
			g.adminEvent(w, "resume_failed", by, msg)
			return errors.New(msg)
		}
	}
	c.mu.Lock()
	g.markServing(w)
	c.mu.Unlock()
	g.adminEvent(w, "serving", by, "")
	go g.check(context.Background(), w)
	return nil
}

// markServing puts w back in rotation. Call with w.ctl.mu held.
func (g *Gateway) markServing(w *Worker) {
	c := &w.ctl
	c.cancel, c.hurry = nil, nil
	c.since, c.lastErr, c.unloaded, c.target = time.Now(), "", false, ""
	w.admin.Store(adminServing)
}

// routerPauseOrSwitch runs once a router worker has drained (with c.op
// held): it unloads what is loaded, then either stays paused or loads the
// switch's target, loading the previous model back if that fails.
func (g *Gateway) routerPauseOrSwitch(ctx context.Context, w *Worker, note string) {
	c := &w.ctl
	c.mu.Lock()
	target := c.target
	c.mu.Unlock()
	was, err := g.routerUnloadAll(ctx, w)
	if len(was) == 0 { // already unloaded (switching from a pause): keep what resume would load
		c.mu.Lock()
		was = c.prev
		c.mu.Unlock()
	}
	finish := func(state int32, msg, event string) {
		c.mu.Lock()
		c.cancel, c.hurry, c.target = nil, nil, ""
		c.since, c.lastErr = time.Now(), msg
		if state == adminPaused {
			c.unloaded, c.prev = true, was
		} else {
			c.unloaded, c.prev = false, nil
		}
		w.admin.Store(state)
		c.mu.Unlock()
		g.adminEvent(w, event, "", strings.TrimSpace(note+" "+msg))
	}
	if err != nil {
		finish(adminPaused, err.Error(), "paused")
		return
	}
	if target == "" {
		finish(adminPaused, "", "paused")
		return
	}
	if err := g.routerLoad(ctx, w, target); err != nil {
		msg := err.Error()
		for _, id := range was {
			if id == target {
				continue
			}
			if g.routerLoad(ctx, w, id) == nil {
				finish(adminServing, msg+"; back on "+id, "serving "+id)
				return
			}
		}
		finish(adminPaused, msg, "paused")
		return
	}
	finish(adminServing, "", "serving "+target)
}

func commandError(what string, err error, out string) string {
	if len(out) > 300 {
		out = out[len(out)-300:]
	}
	if out != "" {
		return fmt.Sprintf("%s command failed: %v: %s", what, err, out)
	}
	return fmt.Sprintf("%s command failed: %v", what, err)
}

// adminEvent logs an admin change and sends it as an OTLP log record.
func (g *Gateway) adminEvent(w *Worker, to, by, detail string) {
	g.events.add(workerEvent{Worker: w.Name, Kind: "admin", To: to, By: by, Detail: detail})
	msg := "admin: worker " + w.Name + " " + to
	if by != "" {
		msg += " (by " + by + ")"
	}
	if detail != "" {
		msg += ": " + detail
	}
	g.logf("%s", msg)
	attrs := []otlp.KeyValue{otlp.String("worker", w.Name), otlp.String("to", to)}
	if by != "" {
		attrs = append(attrs, otlp.String("client.address", by))
	}
	g.otel.Emit(otlp.LogRecord{EventName: "rdnagw.worker.admin", SeverityNumber: otlp.SeverityInfo, Body: msg, Attrs: attrs})
}

type adminWorker struct {
	Name      string         `json:"name"`
	Models    []string       `json:"models"`
	State     string         `json:"state"` // serving, draining, paused
	Healthy   bool           `json:"healthy"`
	Inflight  int64          `json:"inflight"`
	Slots     int            `json:"slots"`
	Fallback  bool           `json:"fallback"`
	CanUnload bool           `json:"can_unload"` // pausing frees the GPU (pause/resume commands, or a router)
	Router    bool           `json:"router,omitempty"`
	Presets   []routerPreset `json:"presets,omitempty"`
	Target    string         `json:"target,omitempty"` // the preset a switch is loading
	Since     string         `json:"since,omitempty"`
	Error     string         `json:"error,omitempty"`
	// Device is the inventory device the worker runs on, when the config
	// names it there; the page puts that device's GPU reading on the card.
	Device string      `json:"device,omitempty"`
	Stats  workerStats `json:"stats"`
	// Unloaded: the presets a paused router worker had loaded, which resume
	// loads again. The page warns when no other worker serves them.
	Unloaded []string `json:"unloaded,omitempty"`
}

// workerStats are the worker's counters since the gateway started. The page
// turns them into rates by sampling.
type workerStats struct {
	Requests       int64   `json:"requests"`
	Failures       int64   `json:"failures"`
	PromptTokens   int64   `json:"prompt_tokens"`
	CachedTokens   int64   `json:"cached_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	PrefillTPS     float64 `json:"prefill_tps"`     // learned, uncached prompt tokens/s
	ServiceSeconds float64 `json:"service_seconds"` // learned, seconds a request holds a slot
	HealthChanged  string  `json:"health_changed,omitempty"`
}

func (g *Gateway) workerStatus(w *Worker) adminWorker {
	c := &w.ctl
	c.mu.Lock()
	defer c.mu.Unlock()
	a := adminWorker{
		Name: w.Name, Models: w.Models(), State: adminStateNames[w.admin.Load()],
		Healthy: w.healthy.Load(), Inflight: w.inflight.Load(), Slots: w.Slots,
		Fallback: w.Fallback, CanUnload: len(w.Pause) > 0 || w.Router, Error: c.lastErr,
		Router: w.Router, Target: c.target,
	}
	if w.Router {
		a.Presets = w.routerPresets()
		if a.State != "serving" && c.unloaded {
			a.Unloaded = append([]string(nil), c.prev...)
		}
	}
	a.Device = g.deviceOf(w.Name)
	pp, svc := w.speeds()
	a.Stats = workerStats{
		Requests: w.requests.Load(), Failures: w.failures.Load(),
		PromptTokens: w.promptTokens.Load(), CachedTokens: w.cachedTokens.Load(), OutputTokens: w.outputTokens.Load(),
		PrefillTPS: math.Round(pp*10) / 10, ServiceSeconds: math.Round(svc*100) / 100,
	}
	if ns := w.lastChange.Load(); ns > 0 {
		a.Stats.HealthChanged = time.Unix(0, ns).UTC().Format(time.RFC3339)
	}
	if a.Models == nil {
		a.Models = []string{}
	}
	if !c.since.IsZero() {
		a.Since = c.since.UTC().Format(time.RFC3339)
	}
	return a
}

type adminGPU struct {
	Device string `json:"device"`
	// Host is the inventory device the gateway runs on (the one listed by
	// folder rather than URL), so the page can pair this GPU with its workers.
	Host          string   `json:"host,omitempty"`
	MemUsedBytes  *float64 `json:"mem_used_bytes,omitempty"`
	MemLimitBytes *float64 `json:"mem_limit_bytes,omitempty"`
	Utilization   *float64 `json:"utilization,omitempty"`
	PowerW        *float64 `json:"power_w,omitempty"`
}

func (g *Gateway) serveAdminStatus(rw http.ResponseWriter, req *http.Request) {
	out := struct {
		Workers []adminWorker `json:"workers"`
		GPUs    []adminGPU    `json:"gpus"`
	}{Workers: []adminWorker{}, GPUs: g.hostGPUs(req.Context())}
	for _, w := range g.router.workers {
		out.Workers = append(out.Workers, g.workerStatus(w))
	}
	writeJSON(rw, http.StatusOK, out)
}

// hostGPUs reads this host's GPUs from the host-metrics exporter, when one
// is configured; nil otherwise or on any error (the page just omits them).
func (g *Gateway) hostGPUs(ctx context.Context) []adminGPU {
	if g.cfg.HostMetrics == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, g.cfg.HostMetrics, nil)
	resp, err := g.client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil
	}
	num := func(v float64) *float64 {
		if math.IsNaN(v) {
			return nil
		}
		return &v
	}
	var gpus []adminGPU
	for _, d := range hw.FromLHM(body) {
		if d.Kind == "gpu" {
			gpus = append(gpus, adminGPU{Device: d.ID, Host: g.localDevice(), MemUsedBytes: num(d.MemUsedBytes),
				MemLimitBytes: num(d.MemLimitBytes), Utilization: num(d.Utilization), PowerW: num(d.PowerW)})
		}
	}
	return gpus
}

// deviceOf names the inventory device that lists worker name, or "".
func (g *Gateway) deviceOf(name string) string {
	for _, src := range g.cfg.Inventory {
		for _, w := range src.Workers {
			if w == name {
				return src.Device
			}
		}
	}
	return ""
}

// localDevice names the inventory device read from folders on this host
// (rather than another host's URL), or "".
func (g *Gateway) localDevice() string {
	for _, src := range g.cfg.Inventory {
		if src.URL == "" && len(src.Dirs) > 0 {
			return src.Device
		}
	}
	return ""
}
