package linkedlistcycle

import "testing"

func TestHasCycle(t *testing.T) {
	for _, tc := range []struct {
		values []int
		pos int
		want bool
	}{
		{[]int{3, 2, 0, -4}, 1, true},
		{[]int{1, 2}, 0, true},
		{[]int{1}, -1, false},
		{nil, -1, false},
		{[]int{1}, 0, true},
		{[]int{1, 2}, -1, false},
		{[]int{7, 7, 7}, -1, false},
		{[]int{7, 7, 7}, 2, true},
	} {
		nodes := make([]*ListNode, len(tc.values))
		for i, value := range tc.values {
			nodes[i] = &ListNode{Val: value}
			if i > 0 {
				nodes[i-1].Next = nodes[i]
			}
		}
		var head *ListNode
		if len(nodes) > 0 {
			head = nodes[0]
			if tc.pos >= 0 {
				nodes[len(nodes)-1].Next = nodes[tc.pos]
			}
		}
		if got := hasCycle(head); got != tc.want {
			t.Errorf("hasCycle(%v, pos=%d) = %t; want %t", tc.values, tc.pos, got, tc.want)
		}
	}
}
