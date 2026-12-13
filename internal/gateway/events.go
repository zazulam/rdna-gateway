package gateway

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// eventLogSize is how many recent worker events the admin page can show.
const eventLogSize = 200

// workerEvent is one change the admin page lists under Activity: an admin
// action (pause, resume, a model switch, a failure of one) or a worker going
// up or down. Nothing here names an address or a key.
type workerEvent struct {
	Seq    int64  `json:"seq"`
	Time   string `json:"time"`
	Worker string `json:"worker"`
	Kind   string `json:"kind"` // "admin" or "health"
	To     string `json:"to"`
	By     string `json:"by,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// eventLog keeps the last eventLogSize events in memory. They are lost on
// restart; the OTLP log records are the durable copy.
type eventLog struct {
	mu   sync.Mutex
	seq  int64
	ring []workerEvent
}

func (l *eventLog) add(e workerEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seq++
	e.Seq = l.seq
	if e.Time == "" {
		e.Time = time.Now().UTC().Format(time.RFC3339)
	}
	if len(l.ring) == eventLogSize {
		copy(l.ring, l.ring[1:])
		l.ring = l.ring[:eventLogSize-1]
	}
	l.ring = append(l.ring, e)
}

// after returns the events newer than seq, oldest first.
func (l *eventLog) after(seq int64) []workerEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []workerEvent{}
	for _, e := range l.ring {
		if e.Seq > seq {
			out = append(out, e)
		}
	}
	return out
}

// serveEvents answers GET /admin/api/events[?after=SEQ].
func (g *Gateway) serveEvents(rw http.ResponseWriter, req *http.Request) {
	after, _ := strconv.ParseInt(req.URL.Query().Get("after"), 10, 64)
	writeJSON(rw, http.StatusOK, map[string]any{"events": g.events.after(after)})
}
