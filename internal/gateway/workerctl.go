package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// routerPreset is one model a router worker can load, and its state there:
// loaded, loading, unloaded, or failed (its last load exited).
type routerPreset struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Name is what clients ask for: its first alias, else its id.
	Name string `json:"name"`
}

// auth adds the worker's API key, if it has one.
func (w *Worker) auth(req *http.Request) {
	if w.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+w.apiKey)
	}
}

// getWorker GETs path on w with its key and decodes the JSON answer.
func (g *Gateway) getWorker(ctx context.Context, w *Worker, path string, into any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, w.URL+path, nil)
	w.auth(req)
	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("%s: %w", resp.Status, errHealthStatus)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(into)
}

// readPresets reads a router worker's presets (GET /models): the loaded ones
// become the models it is routed for.
func (g *Gateway) readPresets(ctx context.Context, w *Worker) error {
	var lm struct {
		Data []struct {
			ID      string   `json:"id"`
			Aliases []string `json:"aliases"`
			Status  struct {
				Value  string `json:"value"`
				Failed bool   `json:"failed"`
			} `json:"status"`
		} `json:"data"`
	}
	if err := g.getWorker(ctx, w, "/models", &lm); err != nil {
		return err
	}
	var loaded []string
	presets := make([]routerPreset, 0, len(lm.Data))
	for _, d := range lm.Data {
		st := d.Status.Value
		if st == "unloaded" && d.Status.Failed {
			st = "failed"
		}
		name := d.ID
		if len(d.Aliases) > 0 {
			name = d.Aliases[0]
		}
		presets = append(presets, routerPreset{ID: d.ID, State: st, Name: name})
		if st == "loaded" {
			loaded = append(loaded, d.ID)
			loaded = append(loaded, d.Aliases...)
		}
	}
	w.mu.Lock()
	w.models, w.presets, w.modelsKnown = loaded, presets, true
	w.mu.Unlock()
	return nil
}

func (w *Worker) routerPresets() []routerPreset {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]routerPreset(nil), w.presets...)
}

// loadedPresets are the preset ids a router worker has loaded.
func (w *Worker) loadedPresets() []string {
	var out []string
	for _, p := range w.routerPresets() {
		if p.State == "loaded" || p.State == "loading" {
			out = append(out, p.ID)
		}
	}
	return out
}

// routerLoadTimeout bounds one model load (a 13 GB model from disk takes
// ~20 s; a slow disk or a big MoE model longer).
const routerLoadTimeout = 5 * time.Minute

// routerCall POSTs {"model": id} to /models/load or /models/unload.
func (g *Gateway) routerCall(ctx context.Context, w *Worker, action, id string) error {
	body, _ := json.Marshal(map[string]string{"model": id})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, w.URL+"/models/"+action, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w.auth(req)
	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", action, id, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(b, &e)
		if e.Error.Message == "" {
			e.Error.Message = resp.Status
		}
		return fmt.Errorf("%s %s: %s", action, id, e.Error.Message)
	}
	return nil
}

// routerLoad loads id and waits until it is loaded or its load failed.
func (g *Gateway) routerLoad(ctx context.Context, w *Worker, id string) error {
	ctx, cancel := context.WithTimeout(ctx, routerLoadTimeout)
	defer cancel()
	// The router may already have it: loaded at its own startup
	// (load-on-startup) or by hand while the worker was paused.
	if g.readPresets(ctx, w) == nil {
		for _, p := range w.routerPresets() {
			if p.ID == id && p.State == "loaded" {
				return nil
			}
		}
	}
	if err := g.routerCall(ctx, w, "load", id); err != nil {
		if !strings.Contains(err.Error(), "already running") {
			return err
		}
	}
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("load %s: not loaded after %s", id, routerLoadTimeout)
		case <-time.After(g.drainPoll * 4):
		}
		if err := g.readPresets(ctx, w); err != nil {
			continue // the router may be busy; keep asking until the deadline
		}
		for _, p := range w.routerPresets() {
			if p.ID != id {
				continue
			}
			switch p.State {
			case "loaded":
				return nil
			case "failed":
				return fmt.Errorf("load %s failed (see the worker's log: often not enough GPU memory)", id)
			}
		}
	}
}

// routerUnloadAll unloads every loaded preset and waits until none is.
func (g *Gateway) routerUnloadAll(ctx context.Context, w *Worker) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := g.readPresets(ctx, w); err != nil {
		return nil, err
	}
	was := w.loadedPresets()
	for _, id := range was {
		if err := g.routerCall(ctx, w, "unload", id); err != nil {
			return was, err
		}
	}
	for len(w.loadedPresets()) > 0 {
		select {
		case <-ctx.Done():
			return was, errors.New("unload: models still loaded after a minute")
		case <-time.After(g.drainPoll * 4):
		}
		g.readPresets(ctx, w)
	}
	return was, nil
}
