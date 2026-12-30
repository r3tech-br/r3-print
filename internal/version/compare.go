package version

import (
	"strconv"
	"strings"
)

// Compare semver A.B.C: -1 se a<b, 0 se igual, 1 se a>b.
func Compare(a, b string) int {
	ap := parseParts(a)
	bp := parseParts(b)
	for i := 0; i < 3; i++ {
		if ap[i] < bp[i] {
			return -1
		}
		if ap[i] > bp[i] {
			return 1
		}
	}
	return 0
}

func IsOlderThan(current, published string) bool {
	if published == "" || published == "—" {
		return false
	}
	return Compare(current, published) < 0
}

func parseParts(v string) [3]int {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}