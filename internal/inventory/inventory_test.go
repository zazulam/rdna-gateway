package inventory

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestScanGroupsShardsAndSkipsOtherFiles(t *testing.T) {
	d := t.TempDir()
	w := func(p string, n int) {
		os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o755)
		os.WriteFile(filepath.Join(d, p), make([]byte, n), 0o644)
	}
	w("gpt-oss-20b-MXFP4.gguf", 10)
	w("Qwen-A3B-Q4-00001-of-00002.gguf", 7)
	w("Qwen-A3B-Q4-00002-of-00002.gguf", 5)
	w("Qwen-A3B-Q4-00001-of-00002.gguf.part", 99)
	w("gemma.gguf.sha256-ok", 1)
	w("vision/mmproj-F16.gguf", 3)
	w("a/b/too-deep.gguf", 1)

	r := Scan([]string{d, filepath.Join(d, "missing")})
	got := map[string]Model{}
	for _, m := range r.Models {
		got[m.Name] = m
	}
	if len(r.Models) != 3 || r.Bytes != 25 {
		t.Fatalf("%+v", r)
	}
	if q := got["Qwen-A3B-Q4.gguf"]; q.Bytes != 12 || q.Shards != 2 || len(q.Files) != 2 {
		t.Fatalf("sharded: %+v", q)
	}
	if !got["mmproj-F16.gguf"].Projector || got["gpt-oss-20b-MXFP4.gguf"].Projector {
		t.Fatal("projector flag")
	}

	rec := httptest.NewRecorder()
	Handler([]string{d}).ServeHTTP(rec, httptest.NewRequest("GET", "/models", nil))
	var back Report
	if err := json.Unmarshal(rec.Body.Bytes(), &back); err != nil || len(back.Models) != 3 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	Handler([]string{d}).ServeHTTP(rec, httptest.NewRequest("POST", "/models", nil))
	if rec.Code != 405 {
		t.Fatalf("POST: %d", rec.Code)
	}
}

func TestScanSkipsLinkedFoldersAndCountsCopies(t *testing.T) {
	base := t.TempDir()
	real, other := filepath.Join(base, "ssd"), filepath.Join(base, "other")
	os.MkdirAll(real, 0o755)
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(real, "a.gguf"), make([]byte, 4), 0o644)
	os.WriteFile(filepath.Join(other, "a.gguf"), make([]byte, 4), 0o644)
	link := filepath.Join(base, "models")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	r := Scan([]string{real, link})
	if len(r.Models) != 1 || r.Models[0].Copies != 0 || r.Bytes != 4 || len(r.Models[0].Files) != 1 {
		t.Fatalf("linked folder scanned twice: %+v", r)
	}
	r = Scan([]string{real, other})
	if len(r.Models) != 1 || r.Models[0].Copies != 2 || r.Bytes != 4 {
		t.Fatalf("copies: %+v", r)
	}
}
