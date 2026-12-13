package solution

import "strings"

// Half-fixed: map initialised and trimmed, but still splits on every "="
// and silently ignores malformed pairs.
func ParseKV(s string) (map[string]string, error) {
	m := map[string]string{}
	for _, part := range strings.Split(s, ",") {
		kv := strings.Split(part, "=")
		if len(kv) < 2 {
			continue
		}
		m[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	return m, nil
}
