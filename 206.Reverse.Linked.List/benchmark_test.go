package reverselist

import (
	"fmt"
	"testing"
)

var reverseResult *ListNode

func BenchmarkReverseList(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			var head *ListNode
			for i := 0; i < n; i++ {
				head = &ListNode{Val: i, Next: head}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				head = reverseList(head)
			}
			reverseResult = head
		})
	}
}
