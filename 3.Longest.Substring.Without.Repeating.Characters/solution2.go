package longestsubstring

func lengthOfLongestSubstring(s string) int {
	var (
		result, start int
		charIndex     [256]int
	)

	for i := range s {
		start = max(start, charIndex[s[i]])
		charIndex[s[i]] = i + 1
		if result < i-start+1 {
			result = i - start + 1
		}
	}

	return result
}
