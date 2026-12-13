package solution

import "time"

// Wrong: refills whole tokens per elapsed whole second, no cap, uses
// the clock difference even when time goes backwards.
type Bucket struct {
	rate   float64
	tokens int
	last   time.Time
}

func NewBucket(rate float64, burst int, now time.Time) *Bucket {
	return &Bucket{rate: rate, tokens: burst, last: now}
}

func (b *Bucket) Allow(now time.Time) bool {
	b.tokens += int(now.Sub(b.last).Seconds()) * int(b.rate)
	b.last = now
	if b.tokens > 0 {
		b.tokens--
		return true
	}
	return false
}
