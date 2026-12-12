package modelmgr

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Request asks for some of a repository's files at one revision.
type Request struct {
	Repo     string   `json:"repo"`
	Revision string   `json:"revision"` // a commit sha (from a Listing), or a branch to resolve now
	Files    []string `json:"files"`    // paths in the repository, as a Listing gives them
}

// Job states.
const (
	Queued      = "queued"
	Downloading = "downloading"
	Done        = "done"
	Failed      = "failed"
	Cancelled   = "cancelled"
)

// Job is one download: a variant's files, fetched one after another.
type Job struct {
	ID       string `json:"id"`
	Repo     string `json:"repo"`
	Revision string `json:"revision"`
	Files    []File `json:"files"`
	State    string `json:"state"`
	Bytes    int64  `json:"bytes"` // all files together
	Done     int64  `json:"done"`  // bytes downloaded and kept so far
	// BPS is the recent download speed, bytes a second.
	BPS      float64 `json:"bps"`
	Error    string  `json:"error,omitempty"`
	Created  string  `json:"created"`
	Finished string  `json:"finished,omitempty"`

	cancel context.CancelFunc
}

// Manager downloads into Dir, one job at a time.
type Manager struct {
	Dir string
	HF  *HF
	// MinFreeBytes is kept free on the disk after a download (default 2 GiB).
	MinFreeBytes int64
	// StallTimeout ends a download that receives nothing for this long
	// (default 2 minutes).
	StallTimeout time.Duration
	// SlowWindow: a download must get 1 MiB in every window this long
	// (default 5 minutes), so a trickle can't hold the queue forever.
	SlowWindow time.Duration
	// freeBytes reports the space left where Dir is; tests replace it.
	freeBytes func(dir string) (int64, error)

	mu    sync.Mutex
	jobs  []*Job
	queue chan *Job
	once  sync.Once
}

// keepJobs is how many finished jobs the list keeps.
const keepJobs = 30

func (m *Manager) start() {
	m.once.Do(func() {
		m.queue = make(chan *Job, 64)
		if m.freeBytes == nil {
			m.freeBytes = diskFree
		}
		go func() {
			for j := range m.queue {
				m.run(j)
			}
		}()
	})
}

// Jobs returns a copy of the jobs, newest first.
func (m *Manager) Jobs() []Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Job, 0, len(m.jobs))
	for i := len(m.jobs) - 1; i >= 0; i-- {
		j := *m.jobs[i]
		j.cancel = nil
		j.Files = append([]File(nil), j.Files...)
		out = append(out, j)
	}
	return out
}

// Free is the space left on Dir's disk.
func (m *Manager) Free() (int64, error) {
	m.start()
	return m.freeBytes(m.Dir)
}

func (m *Manager) minFree() int64 {
	if m.MinFreeBytes > 0 {
		return m.MinFreeBytes
	}
	return 2 << 30
}

// Start checks a request against Hugging Face and the disk, then queues it.
func (m *Manager) Start(ctx context.Context, r Request) (Job, error) {
	m.start()
	if len(r.Files) == 0 || len(r.Files) > 64 {
		return Job{}, errors.New("name 1 to 64 files")
	}
	rev, err := m.HF.Resolve(ctx, r.Repo, r.Revision)
	if err != nil {
		return Job{}, err
	}
	published, err := m.HF.Files(ctx, r.Repo, rev)
	if err != nil {
		return Job{}, err
	}
	byPath := map[string]File{}
	for _, f := range published {
		byPath[f.Path] = f
	}
	var files []File
	var total int64
	seen := map[string]bool{}
	for _, p := range r.Files {
		f, ok := byPath[p]
		if !ok {
			return Job{}, fmt.Errorf("%s has no GGUF file %q at %.12s", r.Repo, p, rev)
		}
		if seen[f.Name] {
			return Job{}, fmt.Errorf("two files would both be saved as %s", f.Name)
		}
		seen[f.Name] = true
		if _, err := os.Lstat(filepath.Join(m.Dir, f.Name)); err == nil {
			return Job{}, fmt.Errorf("%s is already on this device", f.Name)
		}
		files = append(files, f)
		total += f.Bytes
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	var pending int64 // bytes other queued or running jobs will still write
	for _, j := range m.jobs {
		if j.State != Queued && j.State != Downloading {
			continue
		}
		pending += j.Bytes - j.Done
		for _, f := range j.Files {
			if seen[f.Name] {
				return Job{}, fmt.Errorf("%s is already being downloaded", f.Name)
			}
		}
	}
	free, err := m.freeBytes(m.Dir)
	if err != nil {
		return Job{}, fmt.Errorf("can't tell the free space in the model folder: %v", err)
	}
	if need := total + pending + m.minFree(); free < need {
		return Job{}, fmt.Errorf("not enough disk space: needs %s (with %s kept free and other downloads), %s free",
			gib(need), gib(m.minFree()), gib(free))
	}
	j := &Job{ID: newID(), Repo: r.Repo, Revision: rev, Files: files, State: Queued, Bytes: total,
		Created: time.Now().UTC().Format(time.RFC3339)}
	m.jobs = append(m.jobs, j)
	m.trim()
	select {
	case m.queue <- j:
	default:
		j.State, j.Error = Failed, "too many downloads waiting"
	}
	c := *j
	c.cancel = nil
	return c, nil
}

// trim drops the oldest finished jobs beyond keepJobs. mu held.
func (m *Manager) trim() {
	finished := 0
	for _, j := range m.jobs {
		if j.State == Done || j.State == Failed || j.State == Cancelled {
			finished++
		}
	}
	for i := 0; finished > keepJobs && i < len(m.jobs); {
		if s := m.jobs[i].State; s == Done || s == Failed || s == Cancelled {
			m.jobs = append(m.jobs[:i], m.jobs[i+1:]...)
			finished--
			continue
		}
		i++
	}
}

// Cancel stops a queued or running job and removes its partial files.
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.jobs {
		if j.ID != id {
			continue
		}
		switch j.State {
		case Queued:
			j.State, j.Finished = Cancelled, now()
		case Downloading:
			if j.cancel != nil {
				j.cancel()
			}
		default:
			return fmt.Errorf("download %s is %s", id, j.State)
		}
		return nil
	}
	return fmt.Errorf("no download %s", id)
}

func (m *Manager) set(j *Job, f func(*Job)) {
	m.mu.Lock()
	f(j)
	m.mu.Unlock()
}

func (m *Manager) run(j *Job) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var state string
	m.set(j, func(j *Job) {
		state = j.State
		if state == Queued {
			j.State, j.cancel = Downloading, cancel
		}
	})
	if state != Queued {
		return // cancelled while waiting
	}
	var kept []string
	err := func() error {
		for _, f := range j.Files {
			if err := m.fetch(ctx, j, f); err != nil {
				return err
			}
			kept = append(kept, f.Name)
		}
		return nil
	}()
	m.set(j, func(j *Job) {
		j.cancel, j.BPS, j.Finished = nil, 0, now()
		switch {
		case err == nil:
			j.State = Done
		case ctx.Err() != nil && !errors.Is(err, errStalled):
			j.State = Cancelled
		default:
			j.State, j.Error = Failed, err.Error()
		}
	})
	if err != nil {
		// A variant is only useful whole: don't leave some of its shards.
		for _, n := range kept {
			os.Remove(filepath.Join(m.Dir, n))
		}
	}
}

var errStalled = errors.New("stalled")

func (m *Manager) slowWindow() time.Duration {
	if m.SlowWindow > 0 {
		return m.SlowWindow
	}
	return 5 * time.Minute
}

// fetch downloads one file to name.part, checks its sha256 and renames it.
func (m *Manager) fetch(ctx context.Context, j *Job, f File) error {
	final := filepath.Join(m.Dir, f.Name)
	part := final + ".part"
	defer os.Remove(part) // gone on success (renamed) and on failure
	out, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	defer out.Close()

	stall := m.StallTimeout
	if stall == 0 {
		stall = 2 * time.Minute
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, m.HF.fileURL(j.Repo, j.Revision, f.Path), nil)
	req.Header.Set("User-Agent", "rdna-gateway")
	resp, err := m.HF.Client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: hugging face answered %s", f.Name, resp.Status)
	}

	h := sha256.New()
	var got int64
	base := func() int64 { // bytes of earlier files in this job
		var b int64
		for _, x := range j.Files {
			if x.Name == f.Name {
				break
			}
			b += x.Bytes
		}
		return b
	}()
	timer := time.AfterFunc(stall, func() { cancel(errStalled) })
	defer timer.Stop()
	buf := make([]byte, 1<<20)
	lastT, lastN := time.Now(), int64(0)
	// A trickle resets the stall timer forever; also want 1 MiB every 5 min.
	winT, winN := time.Now(), int64(0)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			timer.Reset(stall)
			if got+int64(n) > f.Bytes {
				return fmt.Errorf("%s: more bytes than the %d Hugging Face lists", f.Name, f.Bytes)
			}
			if _, err := out.Write(buf[:n]); err != nil {
				return fmt.Errorf("%s: %v", f.Name, err)
			}
			h.Write(buf[:n])
			got += int64(n)
			if t := time.Now(); t.Sub(winT) >= m.slowWindow() {
				if got-winN < 1<<20 && got < f.Bytes {
					return fmt.Errorf("%s: under 1 MiB in %s; too slow", f.Name, m.slowWindow())
				}
				winT, winN = t, got
			}
			if t := time.Now(); t.Sub(lastT) >= time.Second {
				bps := float64(got-lastN) / t.Sub(lastT).Seconds()
				m.set(j, func(j *Job) { j.Done, j.BPS = base+got, bps })
				lastT, lastN = t, got
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if c := context.Cause(ctx); errors.Is(c, errStalled) {
				return fmt.Errorf("%s: nothing received for %s", f.Name, stall)
			}
			return fmt.Errorf("%s: %v", f.Name, rerr)
		}
	}
	if got != f.Bytes {
		return fmt.Errorf("%s: got %d bytes, Hugging Face lists %d", f.Name, got, f.Bytes)
	}
	if sum := hexSum(h); sum != f.SHA256 {
		return fmt.Errorf("%s: sha256 %s doesn't match the published %s; not kept", f.Name, sum[:12], f.SHA256[:12])
	}
	if err := out.Sync(); err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	out.Close()
	if _, err := os.Lstat(final); err == nil {
		return fmt.Errorf("%s appeared on this device meanwhile; not replaced", f.Name)
	}
	if err := os.Rename(part, final); err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	m.set(j, func(j *Job) { j.Done = base + got })
	return nil
}

func hexSum(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func gib(b int64) string { return fmt.Sprintf("%.1f GB", float64(b)/(1<<30)) }

// HTTPClient is a client for Hugging Face downloads: https only (also after
// redirects to its CDN), no overall timeout (a model takes many minutes),
// bounded waits for the connection and headers.
func HTTPClient(allowHTTP bool) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ResponseHeaderTimeout: time.Minute,
			IdleConnTimeout:       30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" && !(allowHTTP && req.URL.Scheme == "http") {
				return fmt.Errorf("refusing a redirect to %s", req.URL.Scheme)
			}
			req.Header.Del("Authorization")
			return nil
		},
	}
}
