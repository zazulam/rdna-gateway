package solution

import "strings"

// Wrong: plain string comparison after stripping "v".
func Compare(a, b string) (int, error) {
	return strings.Compare(strings.TrimPrefix(a, "v"), strings.TrimPrefix(b, "v")), nil
}
