package gateway

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zazulam/rdna-gateway/internal/otlp"
)

// Config is the gateway's JSON config file.
type Config struct {
	// Listen address, e.g. ":8080" or "100.x.y.z:8080".
	Listen string `json:"listen"`
	// APIKey, if set, is required as "Authorization: Bearer <key>" on /v1/*.
	APIKey string `json:"api_key,omitempty"`
	// Policy is the default routing policy: least-loaded (default), cache-aware,
	// cost-aware or round-robin. A request can override it with the
	// X-Gateway-Policy header. least-loaded measured best on two unequal cards
	// (docs/BENCHMARKS.md): affinity overfills a warm card's slots.
	Policy string `json:"policy,omitempty"`
	// BlockChars is the prefix-index block size in bytes (~4 bytes per token).
	BlockChars int `json:"block_chars,omitempty"`
	// MaxNodes bounds the prefix index.
	MaxNodes int `json:"max_nodes,omitempty"`
	// MinMatchBlocks is the shortest prefix match that's worth routing for.
	MinMatchBlocks int `json:"min_match_blocks,omitempty"`
	// HealthInterval is how often workers are polled, e.g. "5s".
	HealthInterval Duration `json:"health_interval,omitempty"`
	// StallTimeout aborts a response stream that sends nothing for this long,
	// e.g. "2m". It doesn't bound prompt processing before the first byte.
	StallTimeout Duration `json:"stall_timeout,omitempty"`
	// HostMetrics is a local exporter to relay at /metrics/host, e.g.
	// LibreHardwareMonitor's "http://127.0.0.1:8085/metrics" for GPU temperatures
	// on Windows. Its output is regrouped into valid Prometheus text, and
	// LibreHardwareMonitor's sensors are also served as the shared hw_* series
	// (internal/hw).
	HostMetrics string `json:"host_metrics,omitempty"`
	// MetricsFiles are Prometheus text files on this host to serve at
	// /metrics/files, like node_exporter's textfile collector: e.g. the restart
	// and model-load metrics workers/windows/supervise.ps1 writes. Each may be
	// a glob. Missing files are skipped.
	MetricsFiles []string `json:"metrics_files,omitempty"`
	// OTLP exports a span per proxied request to an OpenTelemetry collector
	// (OTLP/HTTP JSON). The standard OTEL_EXPORTER_OTLP_* and OTEL_SERVICE_NAME
	// environment variables override it; with no endpoint, export is off.
	OTLP otlp.Config `json:"otlp,omitempty"`
	// Auto, when present, serves a virtual model (default "auto") that picks
	// a real model per request: cheap rules first, then a small classifier
	// model. "auto": {} turns it on with the defaults (see AutoConfig).
	Auto *AutoConfig `json:"auto,omitempty"`
	// Admin, when present, serves /admin: a page and API to pause a worker
	// (stop routing to it, let in-flight requests finish, then run its pause
	// command, e.g. to unload the model from the GPU) and to resume it.
	Admin *AdminConfig `json:"admin,omitempty"`
	// Inventory lists the model files on each device for the admin page:
	// this host's folders directly, other hosts through hwmetrics'
	// -inventory-listen. Needs admin.
	Inventory []InventorySource `json:"inventory,omitempty"`
	Workers   []WorkerConfig    `json:"workers"`
}

// WorkerConfig describes one llama-server (or any OpenAI-compatible) backend.
type WorkerConfig struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// Slots is the worker's parallel decode slots (llama-server --parallel).
	// Load is measured as in-flight requests / slots.
	Slots int `json:"slots,omitempty"`
	// Models this worker serves. Empty = discover from its /v1/models.
	Models []string `json:"models,omitempty"`
	// Weight scales the worker's capacity when comparing load across unequal
	// GPUs (default 1). A slower card can be given e.g. 0.7.
	Weight float64 `json:"weight,omitempty"`
	// Fallback workers only receive traffic when no primary worker is up,
	// e.g. a laptop that should cover outages but never slow the pool down.
	Fallback bool `json:"fallback,omitempty"`
	// Pause and Resume are commands the gateway runs on its own host when an
	// admin pauses or resumes this worker (Config.Admin), as argv: no shell,
	// nothing from the request. Pause runs once in-flight requests have
	// drained, e.g. stopping the worker's supervisor so the GPU is freed.
	// Without them, pausing only stops routing to the worker.
	Pause  []string `json:"pause,omitempty"`
	Resume []string `json:"resume,omitempty"`
	// Router marks a llama-server in router mode (--models-preset): one
	// process that loads and unloads its preset models on request. The
	// gateway routes only to the models it has loaded, and the admin page can
	// switch between its presets, unload it to free the GPU and load it again.
	Router bool `json:"router,omitempty"`
	// APIKeyFile holds the worker's --api-key, sent on every call to it.
	// Recommended for a router worker: without it anyone who can reach the
	// worker can load and unload its models.
	APIKeyFile string `json:"api_key_file,omitempty"`

	apiKey string
}

// AdminConfig turns on the admin page and API.
type AdminConfig struct {
	// TokenFile holds the bearer token every admin API call needs, on one
	// line. Required, even when api_key is unset: the admin API can free a
	// GPU, so it never runs open. Keep the file readable only by the
	// gateway's user.
	TokenFile string `json:"token_file"`
	// DrainTimeout bounds how long a pause waits for in-flight requests to
	// finish before running the pause command anyway, e.g. "3m" (default).
	DrainTimeout Duration `json:"drain_timeout,omitempty"`

	token string
}

// InventorySource is one device's model files: Dirs on the gateway's own
// host, or URL for another host's hwmetrics ("http://100.64.0.20:9111/models").
type InventorySource struct {
	Device string   `json:"device"`
	Dirs   []string `json:"dirs,omitempty"`
	URL    string   `json:"url,omitempty"`
	// Workers on this device, so the page can mark which model each has loaded.
	Workers []string `json:"workers,omitempty"`

	// Model control: downloading models from Hugging Face onto the device
	// and adding router presets for them, from the admin page. Off unless set.
	//
	// The gateway's own host (dirs): DownloadDir turns it on; PresetsFile is
	// the router's --models-preset file; RouterRestart (argv, no shell)
	// restarts the router so it reads new presets.
	DownloadDir   string   `json:"download_dir,omitempty"`
	PresetsFile   string   `json:"presets_file,omitempty"`
	RouterRestart []string `json:"router_restart,omitempty"`
	// Another host (url): its hwmetrics serves the control API next to
	// /models (-control-token-file), and this file holds the same token.
	ControlTokenFile string `json:"control_token_file,omitempty"`

	controlToken string
}

// local reports whether the device is the gateway's own host.
func (s InventorySource) local() bool { return s.URL == "" }

const minAdminToken = 24

func (a *AdminConfig) normalize() error {
	if a.TokenFile == "" {
		return fmt.Errorf("config: admin needs token_file")
	}
	if a.token == "" {
		b, err := os.ReadFile(a.TokenFile)
		if err != nil {
			return fmt.Errorf("config: admin token_file: %w", err)
		}
		a.token = strings.TrimSpace(string(b))
	}
	if len(a.token) < minAdminToken {
		return fmt.Errorf("config: admin token in token_file is shorter than %d characters", minAdminToken)
	}
	if a.DrainTimeout <= 0 {
		a.DrainTimeout = Duration(3 * time.Minute)
	}
	return nil
}

// Duration is a time.Duration that unmarshals from "5s"-style strings.
type Duration time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

// LoadConfig reads and validates a config file, filling defaults.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &c, c.normalize()
}

func (c *Config) normalize() error {
	if c.Listen == "" {
		c.Listen = ":8080"
	}
	if c.Policy == "" {
		c.Policy = PolicyLeastLoaded
	}
	if _, err := parsePolicy(c.Policy); err != nil {
		return err
	}
	if c.BlockChars <= 0 {
		c.BlockChars = 512
	}
	if c.MaxNodes <= 0 {
		c.MaxNodes = 200_000
	}
	if c.MinMatchBlocks <= 0 {
		c.MinMatchBlocks = 1
	}
	if c.HealthInterval <= 0 {
		c.HealthInterval = Duration(5 * time.Second)
	}
	if c.StallTimeout <= 0 {
		c.StallTimeout = Duration(2 * time.Minute)
	}
	if len(c.Workers) == 0 {
		return fmt.Errorf("config: no workers")
	}
	if c.Auto != nil {
		if err := c.Auto.normalize(); err != nil {
			return err
		}
	}
	if c.Admin != nil {
		if err := c.Admin.normalize(); err != nil {
			return err
		}
	}
	if len(c.Inventory) > 0 && c.Admin == nil {
		return fmt.Errorf("config: inventory needs admin")
	}
	devices := map[string]bool{}
	for i := range c.Inventory {
		src := &c.Inventory[i]
		if src.Device == "" || (len(src.Dirs) > 0) == (src.URL != "") {
			return fmt.Errorf("config: inventory entry %q needs a device and either dirs or url", src.Device)
		}
		if devices[src.Device] {
			return fmt.Errorf("config: inventory device %q listed twice", src.Device)
		}
		devices[src.Device] = true
		if src.local() {
			if src.ControlTokenFile != "" {
				return fmt.Errorf("config: inventory %q: control_token_file is for another host's url; this host uses download_dir", src.Device)
			}
			if src.DownloadDir == "" && (src.PresetsFile != "" || len(src.RouterRestart) > 0) {
				return fmt.Errorf("config: inventory %q: presets_file and router_restart need download_dir", src.Device)
			}
		} else {
			if src.DownloadDir != "" || src.PresetsFile != "" || len(src.RouterRestart) > 0 {
				return fmt.Errorf("config: inventory %q: download_dir, presets_file and router_restart are set on that host (hwmetrics flags), not here", src.Device)
			}
			if src.ControlTokenFile != "" && src.controlToken == "" {
				b, err := os.ReadFile(src.ControlTokenFile)
				if err != nil {
					return fmt.Errorf("config: inventory %q control_token_file: %w", src.Device, err)
				}
				if src.controlToken = strings.TrimSpace(string(b)); len(src.controlToken) < 24 {
					return fmt.Errorf("config: inventory %q control_token_file: the token needs at least 24 characters", src.Device)
				}
			}
		}
	}
	seen := map[string]bool{}
	for i := range c.Workers {
		w := &c.Workers[i]
		w.URL = strings.TrimRight(w.URL, "/")
		if w.URL == "" {
			return fmt.Errorf("config: worker %d has no url", i)
		}
		if w.Name == "" {
			w.Name = w.URL
		}
		if seen[w.Name] {
			return fmt.Errorf("config: duplicate worker name %q", w.Name)
		}
		seen[w.Name] = true
		if w.Slots <= 0 {
			w.Slots = 1
		}
		if w.Weight <= 0 {
			w.Weight = 1
		}
		if w.APIKeyFile != "" && w.apiKey == "" {
			b, err := os.ReadFile(w.APIKeyFile)
			if err != nil {
				return fmt.Errorf("config: worker %q api_key_file: %w", w.Name, err)
			}
			if w.apiKey = strings.TrimSpace(string(b)); w.apiKey == "" {
				return fmt.Errorf("config: worker %q api_key_file is empty", w.Name)
			}
		}
		if w.Router && (len(w.Models) > 0 || len(w.Pause) > 0) {
			return fmt.Errorf("config: router worker %q takes its models from its presets and is paused by unloading; drop models/pause/resume", w.Name)
		}
		if (len(w.Pause) > 0 || len(w.Resume) > 0) && c.Admin == nil {
			return fmt.Errorf("config: worker %q has pause/resume commands but admin is off", w.Name)
		}
		if len(w.Pause) > 0 != (len(w.Resume) > 0) {
			return fmt.Errorf("config: worker %q needs both pause and resume, or neither", w.Name)
		}
	}
	for _, src := range c.Inventory {
		for _, n := range src.Workers {
			if !seen[n] {
				return fmt.Errorf("config: inventory %q names unknown worker %q", src.Device, n)
			}
		}
	}
	return nil
}
