package solution

import (
	"fmt"
	"strings"
)

func ParseKV(s string) (map[string]string, error) {
	m := make(map[string]string)
	for _, part := range strings.Split(s, ",") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		k = strings.TrimSpace(k)
		if !ok || k == "" {
			return nil, fmt.Errorf("bad pair %q", part)
		}
		m[k] = strings.TrimSpace(v)
	}
	return m, nil
}
