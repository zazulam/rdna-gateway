package modelmgr

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A router preset added from the admin page carries this comment line just
// above its section, so the page can tell its own presets from hand-written
// ones (and only ever removes its own).
const presetMark = "; rdnagw:"

var (
	presetIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	aliasRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,79}$`)
	sourceRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/@-]{0,160}$`)
)

// Preset is a router preset (a section of llama-server's --models-preset
// file). Only these keys can be set from the page; the file's [*] section
// still applies to it.
type Preset struct {
	ID    string `json:"id"`
	Alias string `json:"alias"`
	// File is the model's file name in the download folder (the first shard
	// of a split model). The path written is the folder's, never the caller's.
	File      string `json:"file"`
	CtxSize   int    `json:"ctx_size"`
	NCPUMoE   int    `json:"n_cpu_moe,omitempty"`
	BatchSize int    `json:"batch_size,omitempty"`
	UBatch    int    `json:"ubatch_size,omitempty"`
	CacheRAM  int    `json:"cache_ram,omitempty"` // MiB
	// Source is where the file came from ("owner/repo@sha"), for the comment.
	Source string `json:"source,omitempty"`
}

// PresetInfo is one section of the presets file, as listed to the page.
type PresetInfo struct {
	ID    string `json:"id"`
	Alias string `json:"alias,omitempty"`
	File  string `json:"file,omitempty"` // the model's base name
	Added bool   `json:"added"`          // added from the admin page
}

func (p Preset) validate(dir string) error {
	if !presetIDRe.MatchString(p.ID) {
		return fmt.Errorf("preset id %q: use lowercase letters, digits, '.', '_' and '-'", p.ID)
	}
	if !aliasRe.MatchString(p.Alias) {
		return fmt.Errorf("alias %q: use letters, digits and . _ : / -", p.Alias)
	}
	if !fileRe.MatchString(p.File) {
		return fmt.Errorf("not a model file name: %q", p.File)
	}
	if m := shardRe.FindStringSubmatch(p.File); m != nil && m[2] != "00001" {
		return fmt.Errorf("use the first file of a split model (…-00001-of-%s.gguf)", m[3])
	}
	fi, err := os.Stat(filepath.Join(dir, p.File))
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("%s isn't in the model folder", p.File)
	}
	if m := shardRe.FindStringSubmatch(p.File); m != nil {
		n, _ := strconv.Atoi(m[3])
		for i := 2; i <= n; i++ {
			s := fmt.Sprintf("%s-%05d-of-%s.gguf", m[1], i, m[3])
			if _, err := os.Stat(filepath.Join(dir, s)); err != nil {
				return fmt.Errorf("%s is missing; the model isn't complete", s)
			}
		}
	}
	in := func(name string, v, lo, hi int, optional bool) error {
		if optional && v == 0 {
			return nil
		}
		if v < lo || v > hi {
			return fmt.Errorf("%s: %d is outside %d..%d", name, v, lo, hi)
		}
		return nil
	}
	for _, err := range []error{
		in("context size", p.CtxSize, 512, 1<<20, false),
		in("expert layers in system RAM", p.NCPUMoE, 1, 512, true),
		in("batch size", p.BatchSize, 32, 16384, true),
		in("micro-batch size", p.UBatch, 32, 16384, true),
		in("prompt cache in RAM (MiB)", p.CacheRAM, 256, 1<<20, true),
	} {
		if err != nil {
			return err
		}
	}
	if p.Source != "" && !sourceRe.MatchString(p.Source) {
		return fmt.Errorf("source %q", p.Source)
	}
	return nil
}

// ListPresets reads the sections of a presets file ([*] excluded).
func ListPresets(file string) ([]PresetInfo, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var out []PresetInfo
	var cur *PresetInfo
	marked := false
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, presetMark):
			marked = true
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			id := strings.TrimSpace(line[1 : len(line)-1])
			cur = nil
			if id != "*" {
				out = append(out, PresetInfo{ID: id, Added: marked})
				cur = &out[len(out)-1]
			}
			marked = false
		case line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#"):
		default:
			marked = false
			k, v, ok := strings.Cut(line, "=")
			if !ok || cur == nil {
				continue
			}
			switch strings.TrimSpace(k) {
			case "alias":
				cur.Alias = strings.TrimSpace(v)
			case "model":
				cur.File = filepath.Base(strings.ReplaceAll(strings.TrimSpace(v), `\`, "/"))
			}
		}
	}
	return out, nil
}

// AddPreset appends p to the presets file after copying the file to
// file.bak-<time>. The model path is dir joined with p.File.
func AddPreset(file, dir string, p Preset) error {
	if err := p.validate(dir); err != nil {
		return err
	}
	have, err := ListPresets(file)
	if err != nil {
		return err
	}
	for _, h := range have {
		if h.ID == p.ID {
			return fmt.Errorf("there is already a preset %s", p.ID)
		}
		for _, a := range strings.Split(h.Alias, ",") {
			if strings.TrimSpace(a) == p.Alias {
				return fmt.Errorf("preset %s already uses the alias %s", h.ID, p.Alias)
			}
		}
	}
	old, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	nl := "\n"
	if strings.Contains(string(old), "\r\n") {
		nl = "\r\n"
	}
	var b strings.Builder
	b.Write(old)
	if len(old) > 0 && !strings.HasSuffix(string(old), "\n") {
		b.WriteString(nl)
	}
	src := p.Source
	if src == "" {
		src = "a download"
	}
	b.WriteString(nl + presetMark + " added " + time.Now().Format("2006-01-02") + " from the admin page (" + src + ")" + nl)
	b.WriteString("[" + p.ID + "]" + nl)
	kv := func(k, v string) { b.WriteString(k + " = " + v + nl) }
	kv("alias", p.Alias)
	kv("model", filepath.Join(dir, p.File))
	kv("ctx-size", strconv.Itoa(p.CtxSize))
	if p.NCPUMoE > 0 {
		kv("n-cpu-moe", strconv.Itoa(p.NCPUMoE))
	}
	if p.BatchSize > 0 {
		kv("batch-size", strconv.Itoa(p.BatchSize))
	}
	if p.UBatch > 0 {
		kv("ubatch-size", strconv.Itoa(p.UBatch))
	}
	if p.CacheRAM > 0 {
		kv("cache-ram", strconv.Itoa(p.CacheRAM))
	}
	return replaceWithBackup(file, old, []byte(b.String()))
}

// RemovePreset deletes a section the admin page added (never a hand-written
// one), after a backup.
func RemovePreset(file, id string) error {
	have, err := ListPresets(file)
	if err != nil {
		return err
	}
	found := false
	for _, h := range have {
		if h.ID == id {
			if !h.Added {
				return fmt.Errorf("preset %s was written by hand; edit the file to change it", id)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("no preset %s", id)
	}
	old, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := strings.SplitAfter(string(old), "\n")
	var out strings.Builder
	skip := false
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, presetMark) && i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "["+id+"]" {
			skip = true
			continue
		}
		// A section written here has no blank or comment lines inside, so
		// the first one ends it (and belongs to whatever follows).
		if skip && t != "["+id+"]" && (t == "" || strings.HasPrefix(t, "[") || strings.HasPrefix(t, ";") || strings.HasPrefix(t, "#")) {
			skip = false
		}
		if !skip {
			out.WriteString(lines[i])
		}
	}
	return replaceWithBackup(file, old, []byte(strings.TrimRight(out.String(), "\r\n")+"\n"))
}

func replaceWithBackup(file string, old, data []byte) error {
	bak := file + ".bak-" + time.Now().Format("20060102-150405")
	if err := os.WriteFile(bak, old, 0o644); err != nil {
		return fmt.Errorf("backup: %v", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".presets-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}
