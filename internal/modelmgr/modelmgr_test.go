package modelmgr

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const rev = "0123456789abcdef0123456789abcdef01234567"

// fakeHub serves a repository "acme/model-GGUF" at rev: a split model in a
// folder, a single file, a projector, a README, and a file whose published
// hash is wrong. /resolve redirects to /cdn like Hugging Face does.
type fakeHub struct {
	srv   *httptest.Server
	files map[string][]byte
	sha   map[string]string // published; defaults to the real hash
	block chan struct{}     // if set, /cdn sends half a file and waits on it
	mu    sync.Mutex
	hits  int
}

func newHub(t *testing.T) *fakeHub {
	h := &fakeHub{files: map[string][]byte{
		"Q4/model-Q4-00001-of-00002.gguf": bytes.Repeat([]byte("a"), 3000),
		"Q4/model-Q4-00002-of-00002.gguf": bytes.Repeat([]byte("b"), 2000),
		"model-Q8.gguf":                   bytes.Repeat([]byte("c"), 4000),
		"mmproj-model-f16.gguf":           []byte("proj"),
		"bad-hash.gguf":                   []byte("tampered"),
		"README.md":                       []byte("hi"),
	}, sha: map[string]string{"bad-hash.gguf": strings.Repeat("0", 64)}}
	h.srv = httptest.NewServer(http.HandlerFunc(h.serve))
	t.Cleanup(h.srv.Close)
	return h
}

func (h *fakeHub) published(p string) string {
	if s, ok := h.sha[p]; ok {
		return s
	}
	s := sha256.Sum256(h.files[p])
	return hex.EncodeToString(s[:])
}

func (h *fakeHub) serve(rw http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/models":
		json.NewEncoder(rw).Encode([]map[string]any{{"id": "acme/model-GGUF", "downloads": 10, "likes": 2}, {"id": "../evil", "downloads": 1}})
	case r.URL.Path == "/api/models/acme/model-GGUF/revision/main":
		json.NewEncoder(rw).Encode(map[string]string{"sha": rev})
	case r.URL.Path == "/api/models/acme/model-GGUF/tree/"+rev:
		var out []map[string]any
		for p, b := range h.files {
			e := map[string]any{"type": "file", "path": p, "size": len(b)}
			if strings.HasSuffix(p, ".gguf") {
				e["lfs"] = map[string]any{"oid": h.published(p), "size": len(b)}
			}
			out = append(out, e)
		}
		out = append(out, map[string]any{"type": "file", "path": "../escape.gguf", "size": 1, "lfs": map[string]any{"oid": strings.Repeat("1", 64), "size": 1}})
		json.NewEncoder(rw).Encode(out)
	case strings.HasPrefix(r.URL.Path, "/acme/model-GGUF/resolve/"+rev+"/"):
		http.Redirect(rw, r, "/cdn/"+strings.TrimPrefix(r.URL.Path, "/acme/model-GGUF/resolve/"+rev+"/"), http.StatusFound)
	case strings.HasPrefix(r.URL.Path, "/cdn/"):
		h.mu.Lock()
		h.hits++
		h.mu.Unlock()
		b, ok := h.files[strings.TrimPrefix(r.URL.Path, "/cdn/")]
		if !ok {
			http.NotFound(rw, r)
			return
		}
		rw.Header().Set("Content-Length", fmt.Sprint(len(b)))
		if h.block != nil {
			rw.Write(b[:len(b)/2])
			rw.(http.Flusher).Flush()
			select {
			case <-h.block:
			case <-r.Context().Done():
				return
			}
			rw.Write(b[len(b)/2:])
			return
		}
		rw.Write(b)
	default:
		http.NotFound(rw, r)
	}
}

func newManager(t *testing.T, h *fakeHub) *Manager {
	return &Manager{Dir: t.TempDir(), HF: &HF{Base: h.srv.URL, Client: HTTPClient(true)},
		freeBytes: func(string) (int64, error) { return 100 << 30, nil }}
}

func waitJob(t *testing.T, m *Manager, id string, states ...string) Job {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, j := range m.Jobs() {
			if j.ID == id {
				for _, s := range states {
					if j.State == s {
						return j
					}
				}
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %s never reached %v: %+v", id, states, m.Jobs())
	return Job{}
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	es, _ := os.ReadDir(dir)
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func TestListGroupsShardsAndSkipsTheRest(t *testing.T) {
	h := newHub(t)
	hf := &HF{Base: h.srv.URL, Client: HTTPClient(true)}
	l, err := hf.List(context.Background(), "acme/model-GGUF", "")
	if err != nil {
		t.Fatal(err)
	}
	if l.Revision != rev {
		t.Fatalf("revision %s", l.Revision)
	}
	var got []string
	for _, v := range l.Variants {
		got = append(got, fmt.Sprintf("%s:%d:%v:%v", v.Name, len(v.Files), v.Complete, v.Projector))
	}
	want := "bad-hash.gguf:1:true:false model-Q4.gguf:2:true:false model-Q8.gguf:1:true:false mmproj-model-f16.gguf:1:true:true"
	if strings.Join(got, " ") != want {
		t.Fatalf("variants\n got %s\nwant %s", strings.Join(got, " "), want)
	}
	rs, err := hf.Search(context.Background(), "model")
	if err != nil || len(rs) != 1 || rs[0].ID != "acme/model-GGUF" {
		t.Fatalf("search %v %v", rs, err)
	}
	if _, err := hf.List(context.Background(), "acme/../x", ""); err == nil {
		t.Fatal("a repo name with .. was accepted")
	}
}

func TestDownloadVerifiesAndKeepsOnlyWholeModels(t *testing.T) {
	h := newHub(t)
	m := newManager(t, h)
	ctx := context.Background()

	j, err := m.Start(ctx, Request{Repo: "acme/model-GGUF", Files: []string{"Q4/model-Q4-00001-of-00002.gguf", "Q4/model-Q4-00002-of-00002.gguf"}})
	if err != nil {
		t.Fatal(err)
	}
	if j.Revision != rev || j.Bytes != 5000 {
		t.Fatalf("job %+v", j)
	}
	if got := waitJob(t, m, j.ID, Done, Failed); got.State != Done || got.Done != 5000 {
		t.Fatalf("job %+v", got)
	}
	if n := strings.Join(names(t, m.Dir), ","); n != "model-Q4-00001-of-00002.gguf,model-Q4-00002-of-00002.gguf" {
		t.Fatalf("files %s", n)
	}

	// Already here: refused before anything is fetched.
	if _, err := m.Start(ctx, Request{Repo: "acme/model-GGUF", Files: []string{"Q4/model-Q4-00001-of-00002.gguf"}}); err == nil || !strings.Contains(err.Error(), "already on this device") {
		t.Fatalf("duplicate: %v", err)
	}
	// Not published, or not a GGUF file: refused.
	for _, f := range []string{"README.md", "../escape.gguf", "nope.gguf"} {
		if _, err := m.Start(ctx, Request{Repo: "acme/model-GGUF", Files: []string{f}}); err == nil {
			t.Fatalf("%s was accepted", f)
		}
	}

	// A hash that doesn't match: nothing kept, and the model's other file
	// (fetched first) is removed too.
	j, err = m.Start(ctx, Request{Repo: "acme/model-GGUF", Files: []string{"model-Q8.gguf", "bad-hash.gguf"}})
	if err != nil {
		t.Fatal(err)
	}
	got := waitJob(t, m, j.ID, Done, Failed)
	if got.State != Failed || !strings.Contains(got.Error, "doesn't match the published") {
		t.Fatalf("job %+v", got)
	}
	for _, n := range names(t, m.Dir) {
		if strings.Contains(n, "Q8") || strings.Contains(n, "bad-hash") {
			t.Fatalf("kept %s after a failed download", n)
		}
	}
}

func TestDownloadNeedsDiskSpace(t *testing.T) {
	h := newHub(t)
	m := newManager(t, h)
	m.freeBytes = func(string) (int64, error) { return 3 << 30, nil } // 2 GiB kept free leaves 1
	m.MinFreeBytes = 2 << 30
	m.HF.Client = HTTPClient(true)
	h.files["model-Q8.gguf"] = make([]byte, 10)
	if _, err := m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Files: []string{"model-Q8.gguf"}}); err != nil {
		t.Fatalf("small file refused: %v", err)
	}
	m.freeBytes = func(string) (int64, error) { return 1 << 30, nil }
	_, err := m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Files: []string{"mmproj-model-f16.gguf"}})
	if err == nil || !strings.Contains(err.Error(), "not enough disk space") {
		t.Fatalf("want a disk space error, got %v", err)
	}
}

func TestCancelAndStall(t *testing.T) {
	h := newHub(t)
	h.block = make(chan struct{})
	defer close(h.block)
	m := newManager(t, h)
	j, err := m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Files: []string{"model-Q8.gguf"}})
	if err != nil {
		t.Fatal(err)
	}
	waitJob(t, m, j.ID, Downloading)
	time.Sleep(50 * time.Millisecond)
	if err := m.Cancel(j.ID); err != nil {
		t.Fatal(err)
	}
	if got := waitJob(t, m, j.ID, Cancelled, Failed); got.State != Cancelled {
		t.Fatalf("job %+v", got)
	}
	if n := names(t, m.Dir); len(n) != 0 {
		t.Fatalf("left %v", n)
	}

	m.StallTimeout = 100 * time.Millisecond
	j, _ = m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Files: []string{"model-Q8.gguf"}})
	got := waitJob(t, m, j.ID, Cancelled, Failed, Done)
	if got.State != Failed || !strings.Contains(got.Error, "nothing received") {
		t.Fatalf("job %+v", got)
	}
	if n := names(t, m.Dir); len(n) != 0 {
		t.Fatalf("left %v", n)
	}
}

func TestRedirectsStayOnHTTPS(t *testing.T) {
	c := HTTPClient(false)
	req, _ := http.NewRequest(http.MethodGet, "http://cdn.example/x", nil)
	if err := c.CheckRedirect(req, []*http.Request{{}}); err == nil {
		t.Fatal("a redirect to http was allowed")
	}
	req, _ = http.NewRequest(http.MethodGet, "https://cdn.example/x", nil)
	req.Header.Set("Authorization", "Bearer x")
	if err := c.CheckRedirect(req, []*http.Request{{}}); err != nil || req.Header.Get("Authorization") != "" {
		t.Fatalf("https redirect: %v, auth %q", err, req.Header.Get("Authorization"))
	}
}

const presetsFile = "[*]\r\nn-gpu-layers = 999\r\n\r\n[gpt-oss-20b]\r\nalias = gpt-oss:20b,gpt-oss:20b-long\r\nmodel = C:\\models\\gpt-oss-20b.gguf\r\n\r\n; tuned by hand\r\n[qwen]\r\nalias = qwen:35b\r\nmodel = C:\\models\\qwen.gguf\r\n"

func TestPresets(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(t.TempDir(), "presets.ini")
	os.WriteFile(file, []byte(presetsFile), 0o644)
	os.WriteFile(filepath.Join(dir, "new-00001-of-00002.gguf"), []byte("x"), 0o644)

	p := Preset{ID: "new-model", Alias: "new:7b", File: "new-00001-of-00002.gguf", CtxSize: 32768, NCPUMoE: 20, Source: "acme/new-GGUF@" + rev[:12]}
	if err := AddPreset(file, dir, p); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("incomplete split model: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "new-00002-of-00002.gguf"), []byte("y"), 0o644)
	for _, bad := range []Preset{
		{ID: "gpt-oss-20b", Alias: "x", File: p.File, CtxSize: 4096},
		{ID: "x", Alias: "gpt-oss:20b-long", File: p.File, CtxSize: 4096},
		{ID: "x", Alias: "x", File: "../../etc/passwd.gguf", CtxSize: 4096},
		{ID: "x", Alias: "x", File: "new-00002-of-00002.gguf", CtxSize: 4096},
		{ID: "x", Alias: "x\nmodel = /etc/shadow", File: p.File, CtxSize: 4096},
		{ID: "X Y", Alias: "x", File: p.File, CtxSize: 4096},
		{ID: "x", Alias: "x", File: p.File, CtxSize: 10},
	} {
		if err := AddPreset(file, dir, bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if err := AddPreset(file, dir, p); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	s := string(b)
	if !strings.HasPrefix(s, presetsFile) || !strings.Contains(s, "\r\n[new-model]\r\nalias = new:7b\r\nmodel = "+filepath.Join(dir, p.File)+"\r\nctx-size = 32768\r\nn-cpu-moe = 20\r\n") {
		t.Fatalf("file:\n%q", s)
	}
	if baks, _ := filepath.Glob(file + ".bak-*"); len(baks) != 1 {
		t.Fatalf("backups %v", baks)
	}
	ps, _ := ListPresets(file)
	var got []string
	for _, x := range ps {
		got = append(got, fmt.Sprintf("%s=%s/%s/%v", x.ID, x.Alias, x.File, x.Added))
	}
	if strings.Join(got, " ") != "gpt-oss-20b=gpt-oss:20b,gpt-oss:20b-long/gpt-oss-20b.gguf/false qwen=qwen:35b/qwen.gguf/false new-model=new:7b/new-00001-of-00002.gguf/true" {
		t.Fatalf("list %v", got)
	}

	if err := RemovePreset(file, "qwen"); err == nil {
		t.Fatal("removed a hand-written preset")
	}
	if err := RemovePreset(file, "new-model"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(file)
	if strings.TrimRight(string(b), "\r\n") != strings.TrimRight(presetsFile, "\r\n") {
		t.Fatalf("after remove:\n%q", b)
	}
}

// Removing a preset in the middle keeps the comment of the one after it.
func TestRemoveKeepsTheNextSection(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.gguf"), []byte("x"), 0o644)
	file := filepath.Join(t.TempDir(), "presets.ini")
	os.WriteFile(file, []byte("[*]\nngl = 1\n"), 0o644)
	AddPreset(file, dir, Preset{ID: "a", Alias: "a", File: "a.gguf", CtxSize: 4096})
	f, _ := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("; hand notes\n[b]\nalias = b\n")
	f.Close()
	if err := RemovePreset(file, "a"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	if !strings.Contains(string(b), "; hand notes\n[b]\nalias = b") || strings.Contains(string(b), "[a]") {
		t.Fatalf("after remove:\n%s", b)
	}
}

func TestControlNeedsItsToken(t *testing.T) {
	h := newHub(t)
	for _, tok := range []string{"", "right-token-right-token-1"} {
		c := &Control{Token: tok, Manager: newManager(t, h)}
		for _, auth := range []string{"", "Bearer ", "Bearer wrong", "Bearer right-token-right-token-1"} {
			req := httptest.NewRequest(http.MethodGet, "/control/downloads", nil)
			if auth != "" {
				req.Header.Set("Authorization", auth)
			}
			rw := httptest.NewRecorder()
			c.ServeHTTP(rw, req)
			want := http.StatusUnauthorized
			if tok != "" && auth == "Bearer "+tok {
				want = http.StatusOK
			}
			if rw.Code != want {
				t.Fatalf("token %q auth %q: %d, want %d", tok, auth, rw.Code, want)
			}
		}
	}
}

func TestPresetWritesKeepModeLinksAndUpdates(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(t.TempDir(), "real.ini")
	os.WriteFile(real, []byte("[*]\nngl = 1\n"), 0o640)
	link := filepath.Join(t.TempDir(), "presets.ini")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	hand := real + ".bak-20261211-pre-something"
	os.WriteFile(hand, []byte("mine"), 0o600)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("m%02d.gguf", i)
		os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := AddPreset(link, dir, Preset{ID: strings.TrimSuffix(name, ".gguf"), Alias: name, File: name, CtxSize: 4096}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the symlink was replaced")
	}
	if fi, _ := os.Stat(real); fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v", fi.Mode().Perm())
	}
	ps, _ := ListPresets(link)
	if len(ps) != 20 {
		t.Fatalf("%d presets after 20 concurrent adds", len(ps))
	}
	baks, _ := filepath.Glob(real + ".bak-*")
	if len(baks) != keepBackups+1 { // ours, pruned, plus the hand-made one
		t.Fatalf("backups %d: %v", len(baks), baks)
	}
	for _, b := range baks {
		if fi, _ := os.Stat(b); fi.Mode().Perm()&0o077&^0o040 != 0 {
			t.Fatalf("%s is %v", b, fi.Mode().Perm())
		}
	}
	if _, err := os.Stat(hand); err != nil {
		t.Fatal("a hand-made backup was pruned")
	}
}

func TestMarkerNeedsToSitOnItsSection(t *testing.T) {
	file := filepath.Join(t.TempDir(), "p.ini")
	os.WriteFile(file, []byte("; rdnagw: looks like ours\n\n[x]\nalias = x\n"), 0o644)
	ps, _ := ListPresets(file)
	if len(ps) != 1 || ps[0].Added {
		t.Fatalf("%+v", ps)
	}
	if err := RemovePreset(file, "x"); err == nil {
		t.Fatal("removed a section the marker doesn't sit on")
	}
}

func TestBadSizesAndTrickles(t *testing.T) {
	body := bytes.Repeat([]byte("t"), 400)
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/tree/"+rev):
			lfs := func(size int) map[string]any { return map[string]any{"oid": hex.EncodeToString(sum[:]), "size": size} }
			json.NewEncoder(rw).Encode([]map[string]any{
				{"type": "file", "path": "big.gguf", "size": 1, "lfs": lfs(50 << 30)},
				{"type": "file", "path": "neg.gguf", "size": 1, "lfs": lfs(-50 << 30)},
				{"type": "file", "path": "slow.gguf", "size": 1, "lfs": lfs(len(body))}})
		case strings.HasSuffix(r.URL.Path, "/slow.gguf"):
			for _, c := range body { // one byte every 10 ms: never stalls
				if _, err := rw.Write([]byte{c}); err != nil {
					return
				}
				rw.(http.Flusher).Flush()
				time.Sleep(10 * time.Millisecond)
			}
		default:
			http.NotFound(rw, r)
		}
	}))
	defer srv.Close()
	m := &Manager{Dir: t.TempDir(), HF: &HF{Base: srv.URL, Client: HTTPClient(true)},
		freeBytes: func(string) (int64, error) { return 3 << 30, nil }, SlowWindow: 300 * time.Millisecond}
	files, err := m.HF.Files(context.Background(), "acme/model-GGUF", rev)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Name == "neg.gguf" {
			t.Fatal("a negative size was listed")
		}
	}
	if _, err := m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Revision: rev, Files: []string{"big.gguf", "neg.gguf"}}); err == nil {
		t.Fatal("a negative size got past the disk check")
	}
	j, err := m.Start(context.Background(), Request{Repo: "acme/model-GGUF", Revision: rev, Files: []string{"slow.gguf"}})
	if err != nil {
		t.Fatal(err)
	}
	got := waitJob(t, m, j.ID, Done, Failed)
	if got.State != Failed || !strings.Contains(got.Error, "too slow") {
		t.Fatalf("job %+v", got)
	}
}
