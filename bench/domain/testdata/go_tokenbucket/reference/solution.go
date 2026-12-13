package solution

import "time"

type Bucket struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func NewBucket(rate float64, burst int, now time.Time) *Bucket {
	return &Bucket{rate: rate, burst: float64(burst), tokens: float64(burst), last: now}
}

func (b *Bucket) Allow(now time.Time) bool {
	if now.After(b.last) {
		b.tokens += now.Sub(b.last).Seconds() * b.rate
		if b.tokens > b.burst {
			b.tokens = b.burst
		}
		b.last = now
	}
	if b.tokens >= 1-1e-9 {
		b.tokens--
		return true
	}
	return false
}
