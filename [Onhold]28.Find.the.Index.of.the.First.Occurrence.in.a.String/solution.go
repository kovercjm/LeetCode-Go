package main

func strStr(haystack string, needle string) int {
	h, n := []byte(haystack), []byte(needle)

	next := make([]int, len(n))
	next[0] = 0
	for i, j := 0, 1; j < len(n); j++ {
		for n[j] != n[i] && i > 1 {
			i = next[i-1]
		}
		if n[j] == n[i] {
			next[j] = next[i] + 1
			i++
		}
	}

	for i, j := 0, 0; i < len(h) && j < len(n); {
		if h[i] == n[j] {
			i++
			j++
		}
	}

	return -1
}

func main() {
	strStr("mississippi", "issip")
}
