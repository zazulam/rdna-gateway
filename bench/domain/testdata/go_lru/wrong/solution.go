package solution

// Wrong: FIFO eviction (Get does not refresh recency), no capacity check.
type LRU[K comparable, V any] struct {
	cap   int
	order []K
	m     map[K]V
}

func NewLRU[K comparable, V any](capacity int) *LRU[K, V] {
	return &LRU[K, V]{cap: capacity, m: map[K]V{}}
}

func (c *LRU[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }

func (c *LRU[K, V]) Put(k K, v V) {
	if _, ok := c.m[k]; !ok {
		c.order = append(c.order, k)
	}
	c.m[k] = v
	if len(c.order) > c.cap {
		delete(c.m, c.order[0])
		c.order = c.order[1:]
	}
}

func (c *LRU[K, V]) Len() int { return len(c.m) }
