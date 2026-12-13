package solution

import "sort"

type Interval struct {
	Start, End int
}

// Wrong: sorts the caller's slice in place, treats touching intervals as
// separate, keeps invalid intervals.
func Merge(in []Interval) []Interval {
	sort.Slice(in, func(i, j int) bool { return in[i].Start < in[j].Start })
	var out []Interval
	for _, iv := range in {
		if n := len(out); n > 0 && iv.Start < out[n-1].End {
			if iv.End > out[n-1].End {
				out[n-1].End = iv.End
			}
			continue
		}
		out = append(out, iv)
	}
	return out
}
