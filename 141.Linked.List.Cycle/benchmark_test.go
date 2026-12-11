package linkedlistcycle

import (
	"fmt"
	"testing"
)

var cycleResult bool

func BenchmarkHasCycle(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		for _, cyclic := range []bool{false, true} {
			b.Run(fmt.Sprintf("n=%d/cycle=%t", n, cyclic), func(b *testing.B) {
				nodes := make([]ListNode, n)
				for i := 0; i+1 < n; i++ {
					nodes[i].Next = &nodes[i+1]
				}
				if cyclic {
					nodes[n-1].Next = &nodes[n/2]
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cycleResult = hasCycle(&nodes[0])
				}
			})
		}
	}
}
