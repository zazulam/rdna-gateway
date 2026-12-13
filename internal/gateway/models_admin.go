package gateway

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/zazulam/rdna-gateway/internal/modelmgr"
)

// actionIDRe is a download or preset id in a device action's path.
var actionIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// deviceControl reaches one device's model control API: in this process for
// the gateway's own host, over HTTP for another host's hwmetrics.
type deviceControl struct {
	device string
	local  *modelmgr.Control // the gateway's host
	base   string            // another host: "http://100.64.0.20:9111"
	token  string
}

// setupModelControl builds the control for each inventory device that has
// one configured. Called from New.
func (g *Gateway) setupModelControl() error {
	g.hf = &modelmgr.HF{Client: modelmgr.HTTPClient(false)}
	g.controls = map[string]*deviceControl{}
	for _, src := range g.cfg.Inventory {
		switch {
		case src.local() && src.DownloadDir != "":
			tok := make([]byte, 24)
			rand.Read(tok)
			g.controls[src.Device] = &deviceControl{device: src.Device, local: &modelmgr.Control{
				Token:       hex.EncodeToString(tok), // in-process only
				Manager:     &modelmgr.Manager{Dir: src.DownloadDir, HF: g.hf},
				PresetsFile: src.PresetsFile,
				Restart:     src.RouterRestart,
			}}
		case !src.local() && src.controlToken != "":
			u, err := url.Parse(src.URL)
			if err != nil || u.Host == "" {
				return fmt.Errorf("config: inventory %q url %q", src.Device, src.URL)
			}
			g.controls[src.Device] = &deviceControl{device: src.Device, base: u.Scheme + "://" + u.Host, token: src.controlToken}
		}
	}
	return nil
}

// call sends one control request and returns the status and body.
func (g *Gateway) controlCall(ctx context.Context, d *deviceControl, method, path string, body []byte) (int, []byte, error) {
	if d.local != nil {
		req, err := http.NewRequestWithContext(ctx, method, "http://local/", bytes.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		req.URL.Path = "/control/" + path
		req.Header.Set("Authorization", "Bearer "+d.local.Token)
		rw := httptest.NewRecorder()
		d.local.ServeHTTP(rw, req)
		return rw.Code, rw.Body.Bytes(), nil
	}
	req, err := http.NewRequestWithContext(ctx, method, d.base+"/control/"+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+d.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %v", d.device, healthFailure(err))
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return resp.StatusCode, b, nil
}

// controlJSON calls and decodes a 2xx answer into `into` (nil to ignore).
func (g *Gateway) controlJSON(ctx context.Context, d *deviceControl, method, path string, body []byte, into any) error {
	code, b, err := g.controlCall(ctx, d, method, path, body)
	if err != nil {
		return err
	}
	if code/100 != 2 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(b, &e)
		if e.Error.Message == "" {
			e.Error.Message = http.StatusText(code)
		}
		return errors.New(e.Error.Message)
	}
	if into != nil {
		return json.Unmarshal(b, into)
	}
	return nil
}

// deviceStatus is one device in GET /admin/api/devices.
type deviceStatus struct {
	Device    string                `json:"device"`
	Workers   []string              `json:"workers"`
	Info      *modelmgr.Info        `json:"info,omitempty"`
	Downloads []modelmgr.Job        `json:"downloads"`
	Presets   []modelmgr.PresetInfo `json:"presets"`
	Error     string                `json:"error,omitempty"`
}

// serveDevices answers GET /admin/api/devices: every device with model
// control, its free space, downloads and presets.
func (g *Gateway) serveDevices(rw http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 6*time.Second)
	defer cancel()
	var out []deviceStatus
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, src := range g.cfg.Inventory {
		d := g.controls[src.Device]
		if d == nil {
			continue
		}
		st := deviceStatus{Device: src.Device, Workers: append([]string{}, src.Workers...), Downloads: []modelmgr.Job{}, Presets: []modelmgr.PresetInfo{}}
		mu.Lock()
		out = append(out, st)
		i := len(out) - 1
		mu.Unlock()
		wg.Add(1)
		go func() {
			defer wg.Done()
			var info modelmgr.Info
			var dl struct {
				Downloads []modelmgr.Job `json:"downloads"`
			}
			var ps struct {
				Presets []modelmgr.PresetInfo `json:"presets"`
			}
			err := errors.Join(
				g.controlJSON(ctx, d, http.MethodGet, "info", nil, &info),
				g.controlJSON(ctx, d, http.MethodGet, "downloads", nil, &dl),
				g.controlJSON(ctx, d, http.MethodGet, "presets", nil, &ps))
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				out[i].Error = strings.ReplaceAll(err.Error(), "\n", "; ")
				return
			}
			info.Dir = "" // the page doesn't need the host's paths
			out[i].Info = &info
			if dl.Downloads != nil {
				out[i].Downloads = dl.Downloads
			}
			if ps.Presets != nil {
				out[i].Presets = ps.Presets
			}
		}()
	}
	wg.Wait()
	if out == nil {
		out = []deviceStatus{}
	}
	writeJSON(rw, http.StatusOK, map[string]any{"devices": out})
}

// serveDeviceAction forwards POST /admin/api/devices/<device>/<action> to
// that device's control API. Only these actions pass.
func (g *Gateway) serveDeviceAction(rw http.ResponseWriter, req *http.Request, rest string) {
	device, action, _ := strings.Cut(rest, "/")
	d := g.controls[device]
	if d == nil {
		writeErr(rw, http.StatusNotFound, "no model control on device "+device)
		return
	}
	ok := action == "downloads" || action == "presets"
	for _, p := range []struct{ pre, suf string }{{"downloads/", "/cancel"}, {"presets/", "/remove"}} {
		if id, found := strings.CutPrefix(action, p.pre); found {
			id, found = strings.CutSuffix(id, p.suf)
			ok = ok || (found && actionIDRe.MatchString(id))
		}
	}
	if !ok {
		writeErr(rw, http.StatusNotFound, "unsupported device action "+action)
		return
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, 64<<10))
	if err != nil {
		writeErr(rw, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), 45*time.Second)
	defer cancel()
	code, b, err := g.controlCall(ctx, d, http.MethodPost, action, body)
	if err != nil {
		writeErr(rw, http.StatusBadGateway, err.Error())
		return
	}
	g.logf("admin: %s %s on %s (by %s): %d", req.Method, action, device, clientAddr(req), code)
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	rw.Write(b)
}

// serveHF answers GET /admin/api/hf/search?q= and /admin/api/hf/files?repo=.
func (g *Gateway) serveHF(rw http.ResponseWriter, req *http.Request, what string) {
	ctx, cancel := context.WithTimeout(req.Context(), 25*time.Second)
	defer cancel()
	q := req.URL.Query()
	switch what {
	case "search":
		rs, err := g.hf.Search(ctx, q.Get("q"))
		if err != nil {
			writeErr(rw, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(rw, http.StatusOK, map[string]any{"repos": rs})
	case "files":
		l, err := g.hf.List(ctx, q.Get("repo"), q.Get("rev"))
		if err != nil {
			writeErr(rw, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(rw, http.StatusOK, l)
	default:
		writeErr(rw, http.StatusNotFound, "unsupported call")
	}
}

// restartRouter makes a router worker read its presets again: pause it
// (requests go elsewhere, the model unloads), restart its router through its
// device's control API, wait for it, and resume it (loading what it had).
// It runs in the background; the Activity list shows how it went.
func (g *Gateway) restartRouter(w *Worker, by string) error {
	if !w.Router {
		return errors.New("not a router worker")
	}
	d := g.controls[g.deviceOf(w.Name)]
	if d == nil {
		return fmt.Errorf("%s's device has no model control configured", w.Name)
	}
	if !w.ctl.restarting.CompareAndSwap(false, true) {
		return errors.New("already restarting")
	}
	wasServing := w.admin.Load() == adminServing
	if wasServing {
		if err := g.pause(w, false, by); err != nil {
			w.ctl.restarting.Store(false)
			return err
		}
	} else if w.admin.Load() != adminPaused {
		w.ctl.restarting.Store(false)
		return errNotServing
	}
	g.adminEvent(w, "restarting router", by, "to read its presets")
	go func() {
		defer w.ctl.restarting.Store(false)
		fail := func(msg string) {
			w.ctl.mu.Lock()
			w.ctl.lastErr = msg
			w.ctl.mu.Unlock()
			g.adminEvent(w, "restart_failed", by, msg)
		}
		deadline := time.Now().Add(time.Duration(g.cfg.Admin.DrainTimeout) + 2*time.Minute)
		for w.admin.Load() != adminPaused {
			if time.Now().After(deadline) || w.admin.Load() == adminServing {
				fail("the worker didn't pause; router not restarted")
				return
			}
			time.Sleep(g.drainPoll)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err := g.controlJSON(ctx, d, http.MethodPost, "restart", nil, nil)
		cancel()
		if err != nil {
			fail("restart: " + err.Error())
			return
		}
		// Wait for the router to answer again (it may be unreachable for a
		// moment, or still the old process for one check).
		time.Sleep(4 * g.drainPoll)
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		for g.readPresets(ctx, w) != nil {
			select {
			case <-ctx.Done():
				fail("the router didn't come back within 3 minutes")
				return
			case <-time.After(4 * g.drainPoll):
			}
		}
		g.adminEvent(w, "router restarted", "", "")
		if wasServing {
			if err := g.resume(w, ""); err != nil {
				fail("resume after restart: " + err.Error())
			}
		}
	}()
	return nil
}
