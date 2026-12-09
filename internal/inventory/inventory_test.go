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
