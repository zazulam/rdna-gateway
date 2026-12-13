package solution

import "testing"

func TestBasicEviction(t *testing.T) {
	c := NewLRU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = %v,%v", v, ok)
	}
	c.Put("c", 3) // evicts b (a was used more recently)
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = %v,%v", v, ok)
	}
	if c.Len() != 2 {
		t.Fatalf("Len = %d", c.Len())
	}
}

func TestUpdateRefreshes(t *testing.T) {
	c := NewLRU[int, string](2)
	c.Put(1, "x")
	c.Put(2, "y")
	c.Put(1, "z") // update + refresh 1
	c.Put(3, "w") // evicts 2
	if v, ok := c.Get(1); !ok || v != "z" {
		t.Fatalf("Get(1) = %q,%v", v, ok)
	}
	if _, ok := c.Get(2); ok {
		t.Fatal("2 should be evicted")
	}
	if c.Len() != 2 {
		t.Fatalf("Len = %d", c.Len())
	}
}

func TestMissReturnsZero(t *testing.T) {
	c := NewLRU[string, int](1)
	v, ok := c.Get("nope")
	if ok || v != 0 {
		t.Fatalf("miss = %v,%v", v, ok)
	}
}

func TestCapacityOne(t *testing.T) {
	c := NewLRU[int, int](1)
	for i := 0; i < 100; i++ {
		c.Put(i, i*i)
	}
	if c.Len() != 1 {
		t.Fatalf("Len = %d", c.Len())
	}
	if v, ok := c.Get(99); !ok || v != 9801 {
		t.Fatalf("Get(99) = %v,%v", v, ok)
	}
}

func TestManyOps(t *testing.T) {
	c := NewLRU[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3)
	c.Get(1)
	c.Get(2)
	c.Put(4, 4) // evicts 3
	c.Get(1)
	c.Put(5, 5) // evicts 2
	for k, want := range map[int]bool{1: true, 2: false, 3: false, 4: true, 5: true} {
		if _, ok := c.Get(k); ok != want {
			t.Errorf("key %d present=%v want %v", k, ok, want)
		}
	}
}

func TestPanicsOnBadCapacity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewLRU(0) should panic")
		}
	}()
	NewLRU[int, int](0)
}
