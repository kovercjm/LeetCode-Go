package longestsubstring

import (
	"fmt"
	"strings"
	"testing"
)

var substringResult int

func BenchmarkLengthOfLongestSubstring(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		for _, pattern := range []string{"a", "abcdefghijklmnopqrstuvwxyz0123456789"} {
			s := strings.Repeat(pattern, (n+len(pattern)-1)/len(pattern))[:n]
			b.Run(fmt.Sprintf("n=%d/pattern=%d", n, len(pattern)), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					substringResult = lengthOfLongestSubstring(s)
				}
			})
		}
	}
}
