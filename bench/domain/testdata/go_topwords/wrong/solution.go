package solution

import (
	"sort"
	"strings"
)

type WordCount struct {
	Word  string
	Count int
}

// Wrong: splits on whitespace only (punctuation stays attached), unstable
// tie order.
func TopWords(text string, k int) []WordCount {
	counts := map[string]int{}
	for _, w := range strings.Fields(strings.ToLower(text)) {
		counts[w]++
	}
	var out []WordCount
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	if k >= 0 && len(out) > k {
		out = out[:k]
	}
	return out
}
