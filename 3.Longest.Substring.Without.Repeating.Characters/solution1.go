//go:build ignore

package longestsubstring

func lengthOfLongestSubstring(s string) int {
	var result, start int
	charMap := make(map[byte]int)

	for i := range s {
		lastIndex, exist := charMap[s[i]]
		if exist {
			start = max(start, lastIndex+1)
		}
		charMap[s[i]] = i
		if result < i-start+1 {
			result = i - start + 1
		}
	}

	return result
}
