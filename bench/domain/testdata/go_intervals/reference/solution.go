package solution

import "sort"

type Interval struct {
	Start, End int
}

func Merge(in []Interval) []Interval {
	cp := make([]Interval, 0, len(in))
	for _, iv := range in {
		if iv.End > iv.Start {
			cp = append(cp, iv)
		}
	}
	sort.Slice(cp, func(i, j int) bool { return cp[i].Start < cp[j].Start })
	out := []Interval{}
	for _, iv := range cp {
		if n := len(out); n > 0 && iv.Start <= out[n-1].End {
			if iv.End > out[n-1].End {
				out[n-1].End = iv.End
			}
			continue
		}
		out = append(out, iv)
	}
	return out
}
