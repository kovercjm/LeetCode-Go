package binarysearch

import (
	"fmt"
	"testing"
)

var searchResult int

func BenchmarkSearch(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i - n/2
		}
		for _, tc := range []struct {
			name string
			target int
		}{{"hit", nums[n-1]}, {"miss", -9999}} {
			b.Run(fmt.Sprintf("n=%d/%s", n, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					searchResult = search(nums, tc.target)
				}
			})
		}
	}
}
