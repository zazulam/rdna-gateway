// Package modelmgr downloads GGUF models from Hugging Face onto a host and
// adds router presets for them, for the gateway's admin page.
//
// What reaches the disk is decided here, never by the caller: a download
// names a repository, a revision and file names; the file list, sizes and
// sha256 come from Hugging Face's own API for that exact revision, and a
// file is kept only if its bytes hash to the published value. Only .gguf
// files are written, only into the configured folder, under their own base
// name.
package modelmgr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// DefaultHub is Hugging Face. Tests point HF.Base at a local server.
const DefaultHub = "https://huggingface.co"

var (
	repoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,95}/[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`)
	revRe  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	// A file's base name as it lands on disk.
	fileRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,200}\.gguf$`)
	shardRe  = regexp.MustCompile(`^(.*)-(\d{5})-of-(\d{5})\.gguf$`)
	sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ValidRepo reports whether s looks like "owner/name".
func ValidRepo(s string) bool { return repoRe.MatchString(s) && !strings.Contains(s, "..") }

// HF is an anonymous Hugging Face API client: no token, public repos only.
type HF struct {
	Base   string // DefaultHub unless testing
	Client *http.Client
}

func (h *HF) base() string {
	if h.Base == "" {
		return DefaultHub
	}
	return strings.TrimRight(h.Base, "/")
}

func (h *HF) getJSON(ctx context.Context, u string, into any) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("User-Agent", "rdna-gateway")
	resp, err := h.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return fmt.Errorf("hugging face: %s (a private or gated repository needs a login, which this doesn't do)", resp.Status)
		}
		return fmt.Errorf("hugging face: %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(into)
}

// Repo is one search result.
type Repo struct {
	ID        string `json:"id"`
	Downloads int64  `json:"downloads"`
	Likes     int64  `json:"likes"`
	Updated   string `json:"updated,omitempty"`
}

// Search lists GGUF repositories matching q, most downloaded first.
func (h *HF) Search(ctx context.Context, q string) ([]Repo, error) {
	q = strings.TrimSpace(q)
	if q == "" || len(q) > 100 {
		return nil, fmt.Errorf("search: give 1 to 100 characters")
	}
	v := url.Values{"search": {q}, "filter": {"gguf"}, "sort": {"downloads"}, "direction": {"-1"}, "limit": {"40"}}
	var raw []struct {
		ID           string `json:"id"`
		Downloads    int64  `json:"downloads"`
		Likes        int64  `json:"likes"`
		LastModified string `json:"lastModified"`
	}
	if err := h.getJSON(ctx, h.base()+"/api/models?"+v.Encode(), &raw); err != nil {
		return nil, err
	}
	out := []Repo{}
	for _, r := range raw {
		if ValidRepo(r.ID) {
			out = append(out, Repo{ID: r.ID, Downloads: r.Downloads, Likes: r.Likes, Updated: r.LastModified})
		}
	}
	return out, nil
}

// File is one GGUF file at a revision, as Hugging Face publishes it.
type File struct {
	Path   string `json:"path"` // in the repository; may be in a folder
	Name   string `json:"name"` // base name, as written to disk
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Variant groups a model's files: one file, or every shard of a split
// model. Download all of a variant's files to use it.
type Variant struct {
	Name      string `json:"name"` // first file's name, without the shard suffix
	Files     []File `json:"files"`
	Bytes     int64  `json:"bytes"`
	Projector bool   `json:"projector,omitempty"` // a multimodal projector (mmproj)
	Complete  bool   `json:"complete"`            // every shard is listed
}

// Listing is a repository's GGUF files at one revision.
type Listing struct {
	Repo     string    `json:"repo"`
	Revision string    `json:"revision"` // a commit sha: what was listed is what gets downloaded
	Variants []Variant `json:"variants"`
}

// Resolve turns a branch or tag (or "") into the commit sha it points at now.
func (h *HF) Resolve(ctx context.Context, repo, rev string) (string, error) {
	if !ValidRepo(repo) {
		return "", fmt.Errorf("not a repository name: %q", repo)
	}
	if revRe.MatchString(rev) {
		return rev, nil
	}
	if rev == "" {
		rev = "main"
	}
	if strings.ContainsAny(rev, "/?#%") || len(rev) > 100 {
		return "", fmt.Errorf("not a revision: %q", rev)
	}
	var info struct {
		SHA string `json:"sha"`
	}
	if err := h.getJSON(ctx, h.base()+"/api/models/"+repo+"/revision/"+url.PathEscape(rev), &info); err != nil {
		return "", err
	}
	if !revRe.MatchString(info.SHA) {
		return "", fmt.Errorf("hugging face gave no commit for %s@%s", repo, rev)
	}
	return info.SHA, nil
}

// Files lists the GGUF files of repo at commit sha rev.
func (h *HF) Files(ctx context.Context, repo, rev string) ([]File, error) {
	if !ValidRepo(repo) || !revRe.MatchString(rev) {
		return nil, fmt.Errorf("files: need a repository and a commit sha")
	}
	var tree []struct {
		Type string `json:"type"`
		Path string `json:"path"`
		Size int64  `json:"size"`
		LFS  *struct {
			OID  string `json:"oid"`
			Size int64  `json:"size"`
		} `json:"lfs"`
	}
	if err := h.getJSON(ctx, h.base()+"/api/models/"+repo+"/tree/"+rev+"?recursive=true", &tree); err != nil {
		return nil, err
	}
	var out []File
	for _, t := range tree {
		name := path.Base(t.Path)
		if t.Type != "file" || t.LFS == nil || !fileRe.MatchString(name) || !sha256Re.MatchString(t.LFS.OID) {
			continue
		}
		if strings.Contains(t.Path, "..") || strings.HasPrefix(t.Path, "/") {
			continue
		}
		size := t.LFS.Size
		if size == 0 {
			size = t.Size
		}
		if size <= 0 || size > 1<<40 {
			continue // nothing real is empty, negative or over a TiB
		}
		out = append(out, File{Path: t.Path, Name: name, Bytes: size, SHA256: t.LFS.OID})
	}
	return out, nil
}

// List resolves rev and groups the repository's GGUF files into variants.
func (h *HF) List(ctx context.Context, repo, rev string) (Listing, error) {
	sha, err := h.Resolve(ctx, repo, rev)
	if err != nil {
		return Listing{}, err
	}
	files, err := h.Files(ctx, repo, sha)
	if err != nil {
		return Listing{}, err
	}
	return Listing{Repo: repo, Revision: sha, Variants: Group(files)}, nil
}

// Group puts the shards of a split model together, ordered by name.
func Group(files []File) []Variant {
	by := map[string]*Variant{}
	want := map[string]int{}
	for _, f := range files {
		key, of := f.Path, 1
		if m := shardRe.FindStringSubmatch(f.Path); m != nil {
			key = m[1] + ".gguf"
			fmt.Sscan(m[3], &of)
		}
		v := by[key]
		if v == nil {
			v = &Variant{Name: path.Base(key), Projector: strings.Contains(strings.ToLower(f.Name), "mmproj")}
			by[key] = v
		}
		v.Files = append(v.Files, f)
		v.Bytes += f.Bytes
		want[key] = of
	}
	out := make([]Variant, 0, len(by))
	for k, v := range by {
		sort.Slice(v.Files, func(i, j int) bool { return v.Files[i].Path < v.Files[j].Path })
		v.Complete = len(v.Files) == want[k]
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Projector != out[j].Projector {
			return !out[i].Projector
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// fileURL is where a file's bytes are served (Hugging Face redirects to its
// CDN).
func (h *HF) fileURL(repo, rev, p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return h.base() + "/" + repo + "/resolve/" + rev + "/" + strings.Join(parts, "/")
}
