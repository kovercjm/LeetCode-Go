package validanagram

import (
	"fmt"
	"strings"
	"testing"
)

var anagramResult bool

func BenchmarkIsAnagram(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		s := strings.Repeat("ab", n/2)
		for _, tc := range []struct {
			name string
			t string
		}{
			{"match", strings.Repeat("ba", n/2)},
			{"mismatch", strings.Repeat("ba", n/2-1)+"bc"},
		} {
			b.Run(fmt.Sprintf("n=%d/%s", n, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					anagramResult = isAnagram(s, tc.t)
				}
			})
		}
	}
}
