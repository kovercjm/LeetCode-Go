package twosum

import (
	"fmt"
	"testing"
)

var benchmarkResult []int

func BenchmarkTwoSum(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		for _, scenario := range []struct {
			name string
			pos  int
		}{
			{"first", 0}, {"middle", n / 2 - 1}, {"last", n - 2},
		} {
			b.Run(fmt.Sprintf("n=%d/%s", n, scenario.name), func(b *testing.B) {
				// All other elements are zero; only 1+2 equals 3.
				nums := make([]int, n)
				nums[scenario.pos], nums[scenario.pos+1] = 1, 2
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					benchmarkResult = twoSum(nums, 3)
				}
			})
		}
	}
}
