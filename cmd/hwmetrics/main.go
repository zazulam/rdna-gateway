// hwmetrics writes a Linux host's GPU and host power, GPU utilization and
// memory, and temperatures for node_exporter's textfile collector, in the same
// hw_* form the gateway serves for Windows hosts at /metrics/host (see
// internal/hw and docs/HARDWARE-METRICS.md).
//
//	hwmetrics                                  # ~/.node-textfile/hw.prom every 15s
//	hwmetrics -textfile /path/hw.prom -interval 30s
//	hwmetrics -once -textfile -                # print once to stdout
//
// With -worker it also writes workers.prom next to it: each llama-server
// unit's restarts (systemd's NRestarts), when its process started, how long
// its model took to load and which model it serves (docs/HARDWARE-METRICS.md):
//
//	hwmetrics -worker server-6700xt=llama-worker.service,http://127.0.0.1:8081
//
// It reads amdgpu hwmon on a GPU box and the INA3221 rails on a Jetson. Using
// the textfile collector rather than its own listener means no new port or
// scrape job: node_exporter already runs on both kinds of box.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/zazulam/rdna-gateway/internal/hw"
	"github.com/zazulam/rdna-gateway/internal/inventory"
)

func main() {
	home, _ := os.UserHomeDir()
	textfile := flag.String("textfile", filepath.Join(home, ".node-textfile", "hw.prom"), `output file ("-" for stdout)`)
	interval := flag.Duration("interval", 15*time.Second, "how often to read the sensors")
	once := flag.Bool("once", false, "write once and exit")
	root := flag.String("root", "/", "filesystem root to read /sys from (for tests)")
	var workers workerFlags
	flag.Var(&workers, "worker", "a llama-server systemd user unit to follow: name=unit,url (repeatable)")
	var modelDirs dirFlags
	flag.Var(&modelDirs, "models", "a folder of model files to list at /models (repeatable; needs -inventory-listen)")
	invListen := flag.String("inventory-listen", "", `serve the model list (GET /models, read-only) on this address, e.g. "100.64.0.20:9111": one specific IP, never all interfaces`)
	flag.Parse()

	s := &hw.Sysfs{Root: *root}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *invListen != "" {
		srv, err := inventoryServer(*invListen, modelDirs)
		if err != nil {
			log.Fatalf("hwmetrics: %v", err)
		}
		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("hwmetrics: inventory: %v", err)
			}
		}()
		go func() { <-ctx.Done(); srv.Close() }()
		log.Printf("hwmetrics: listing %d model folder(s) at http://%s/models", len(modelDirs), *invListen)
	} else if len(modelDirs) > 0 {
		log.Fatal("hwmetrics: -models needs -inventory-listen")
	}
	var ww *workerWatcher
	if len(workers) > 0 && !*once {
		ww = newWorkerWatcher(workers, *interval)
		ww.run(ctx)
	}
	workersFile := filepath.Join(filepath.Dir(*textfile), "workers.prom")
	for {
		var b bytes.Buffer
		hw.Render(&b, s.Read())
		if err := write(*textfile, b.Bytes()); err != nil {
			log.Printf("hwmetrics: %v", err)
		}
		if *once {
			return
		}
		if ww != nil && *textfile != "-" {
			var b bytes.Buffer
			ww.render(&b)
			if err := write(workersFile, b.Bytes()); err != nil {
				log.Printf("hwmetrics: %v", err)
			}
		}
		var nudge chan struct{}
		if ww != nil {
			nudge = ww.changed
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(*interval):
		case <-nudge: // a model finished loading: publish it now
		}
	}
}

// write replaces path atomically (temp file + rename in the same directory),
// so node_exporter never reads a half-written file.
func write(path string, data []byte) error {
	b := bytes.NewBuffer(data)
	if path == "-" {
		_, err := os.Stdout.Write(b.Bytes())
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".hw-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

type dirFlags []string

func (d *dirFlags) String() string     { return strings.Join(*d, ",") }
func (d *dirFlags) Set(v string) error { *d = append(*d, v); return nil }

// inventoryServer serves the model list on one specific address. An address
// on all interfaces is refused: the list is for the tailnet, not every
// network the host is on.
func inventoryServer(addr string, dirs []string) (*http.Server, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("-inventory-listen %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsUnspecified() {
		return nil, fmt.Errorf("-inventory-listen %q: give one IP address (e.g. the tailnet one), not a name or all interfaces", addr)
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("-inventory-listen needs at least one -models folder")
	}
	return &http.Server{Addr: addr, Handler: inventory.Handler(dirs),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second}, nil
}
