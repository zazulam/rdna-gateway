package solution

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	cases := []struct {
		in, want []Interval
	}{
		{nil, []Interval{}},
		{[]Interval{{10, 20}}, []Interval{{10, 20}}},
		{[]Interval{{30, 40}, {10, 20}}, []Interval{{10, 20}, {30, 40}}},
		{[]Interval{{10, 20}, {15, 25}}, []Interval{{10, 25}}},
		{[]Interval{{10, 20}, {20, 30}}, []Interval{{10, 30}}},
		{[]Interval{{10, 50}, {20, 30}}, []Interval{{10, 50}}},
		{[]Interval{{5, 5}, {7, 3}, {1, 2}}, []Interval{{1, 2}}},
		{[]Interval{{360, 375}, {300, 330}, {325, 361}, {400, 410}, {410, 420}}, []Interval{{300, 375}, {400, 420}}},
		{[]Interval{{0, 1}, {2, 3}, {1, 2}}, []Interval{{0, 3}}},
	}
	for _, c := range cases {
		got := Merge(c.in)
		if got == nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("Merge(%v) = %#v, want %v", c.in, got, c.want)
		}
	}
}

func TestDoesNotMutateInput(t *testing.T) {
	in := []Interval{{30, 40}, {10, 35}, {0, 5}}
	cp := append([]Interval(nil), in...)
	Merge(in)
	if !reflect.DeepEqual(in, cp) {
		t.Fatalf("input mutated: %v", in)
	}
}
