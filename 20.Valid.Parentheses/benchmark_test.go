package validparentheses

import (
	"fmt"
	"strings"
	"testing"
)

var parenthesesResult bool

func BenchmarkIsValid(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		for _, tc := range []struct {
			name string
			s string
		}{
			{"pairs", strings.Repeat("()", n/2)},
			{"nested", strings.Repeat("(", n/2)+strings.Repeat(")", n/2)},
			{"invalid", strings.Repeat("()", n/2-1)+"(]"},
		} {
			b.Run(fmt.Sprintf("n=%d/%s", n, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					parenthesesResult = isValid(tc.s)
				}
			})
		}
	}
}
