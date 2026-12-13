// Package inventory lists the model files (GGUF) on a host, so the gateway's
// admin page can show what each device could serve, not only what it has
// loaded. A split model (name-00001-of-00003.gguf ...) is one entry.
//
// Linux hosts serve it from hwmetrics (-inventory-listen); the gateway scans
// its own host's folders directly (Config.Inventory).
package inventory

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Model is one model on disk. Paths are not reported, only file names.
type Model struct {
	Name     string    `json:"name"`  // file name, or the first shard's name without the shard suffix
	Bytes    int64     `json:"bytes"` // all shards together
	Shards   int       `json:"shards,omitempty"`
	Modified time.Time `json:"modified"`
	// Copies counts a file found in more than one folder; Bytes is one copy.
	Copies int `json:"copies,omitempty"`
	// Projector marks a multimodal projector (mmproj) rather than a model.
	Projector bool `json:"projector,omitempty"`
	// Files are the GGUF file names, to match against what a worker loaded.
	Files []string `json:"files"`
}

// Report is what /models answers.
type Report struct {
	Models []Model `json:"models"`
	Bytes  int64   `json:"bytes"`
}

var shard = regexp.MustCompile(`^(.*)-(\d{5})-of-(\d{5})\.gguf$`)

// Scan lists the .gguf files in dirs and their immediate subfolders (as a
// Hugging Face download leaves them). Unreadable folders are skipped.
func Scan(dirs []string) Report {
	byName := map[string]*Model{}
	add := func(name string, fi os.FileInfo) {
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".gguf") {
			return
		}
		key := name
		if m := shard.FindStringSubmatch(name); m != nil {
			key = m[1] + ".gguf"
		}
		e := byName[key]
		if e == nil {
			e = &Model{Name: key, Projector: strings.Contains(lower, "mmproj")}
			byName[key] = e
		}
		for _, f := range e.Files {
			if f == name { // the same file in another folder
				if e.Copies == 0 {
					e.Copies = 1
				}
				if !shard.MatchString(name) || name == e.Files[0] {
					e.Copies++
				}
				return
			}
		}
		e.Bytes += fi.Size()
		e.Files = append(e.Files, name)
		if shard.MatchString(name) {
			e.Shards++
		}
		if fi.ModTime().After(e.Modified) {
			e.Modified = fi.ModTime().UTC().Truncate(time.Second)
		}
	}
	seenDir := map[string]bool{}
	for _, d := range dirs {
		if real, err := filepath.EvalSymlinks(d); err == nil {
			d = real
		}
		if seenDir[d] {
			continue // e.g. ~/models linking to /ssd/models, both listed
		}
		seenDir[d] = true
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.IsDir() {
				sub, err := os.ReadDir(filepath.Join(d, e.Name()))
				if err != nil {
					continue
				}
				for _, s := range sub {
					if fi, err := s.Info(); err == nil && fi.Mode().IsRegular() {
						add(s.Name(), fi)
					}
				}
				continue
			}
			if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
				add(e.Name(), fi)
			}
		}
	}
	r := Report{Models: []Model{}}
	for _, m := range byName {
		sort.Strings(m.Files)
		r.Models = append(r.Models, *m)
		r.Bytes += m.Bytes
	}
	sort.Slice(r.Models, func(i, j int) bool { return strings.ToLower(r.Models[i].Name) < strings.ToLower(r.Models[j].Name) })
	return r
}

// Handler serves GET /models with a fresh scan of dirs.
func Handler(dirs []string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /models", func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		rw.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(rw).Encode(Scan(dirs))
	})
	return mux
}
