package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zazulam/rdna-gateway/internal/inventory"
)

type inventoryModel struct {
	inventory.Model
	LoadedBy []string `json:"loaded_by,omitempty"`
}

type inventoryDevice struct {
	Device string           `json:"device"`
	Error  string           `json:"error,omitempty"`
	Bytes  int64            `json:"bytes"`
	Models []inventoryModel `json:"models"`
}

// serveInventory answers GET /admin/api/inventory: each configured device's
// model files, read in parallel, with the models its workers have loaded.
func (g *Gateway) serveInventory(rw http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	out := make([]inventoryDevice, len(g.cfg.Inventory))
	var wg sync.WaitGroup
	for i, src := range g.cfg.Inventory {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = g.deviceInventory(ctx, src)
		}()
	}
	wg.Wait()
	writeJSON(rw, http.StatusOK, map[string]any{"devices": out})
}

func (g *Gateway) deviceInventory(ctx context.Context, src InventorySource) inventoryDevice {
	d := inventoryDevice{Device: src.Device, Models: []inventoryModel{}}
	var rep inventory.Report
	if src.URL != "" {
		if err := g.getJSON(ctx, src.URL, &rep); err != nil {
			d.Error = "can't read its model list: " + healthFailure(err)
			return d
		}
	} else {
		rep = inventory.Scan(src.Dirs)
	}
	loaded := g.loadedFiles(ctx, src.Workers) // file name -> workers
	for _, m := range rep.Models {
		im := inventoryModel{Model: m}
		for _, f := range m.Files {
			im.LoadedBy = append(im.LoadedBy, loaded[f]...)
		}
		d.Models = append(d.Models, im)
		d.Bytes += m.Bytes
	}
	return d
}

// loadedFiles asks each worker's llama-server which file it loaded (/props).
func (g *Gateway) loadedFiles(ctx context.Context, names []string) map[string][]string {
	out := map[string][]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, n := range names {
		w := g.workerNamed(n)
		if w == nil || !w.healthy.Load() {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var p struct {
				ModelPath string `json:"model_path"`
			}
			paths := []string{"/props"}
			if w.Router { // a router answers /props per loaded model
				paths = nil
				for _, m := range w.Models() {
					paths = append(paths, "/props?model="+url.QueryEscape(m))
				}
			}
			for _, path := range paths {
				if g.getWorker(ctx, w, path, &p) != nil || p.ModelPath == "" {
					continue
				}
				base := p.ModelPath[strings.LastIndexAny(p.ModelPath, `/\`)+1:]
				mu.Lock()
				out[base] = append(out[base], w.Name)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return out
}

// getJSON is get with a size limit, for answers from other hosts.
func (g *Gateway) getJSON(ctx context.Context, url string, into any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
