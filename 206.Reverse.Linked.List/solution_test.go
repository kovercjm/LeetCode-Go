package reverselist

import (
	"slices"
	"testing"
)

func TestReverseList(t *testing.T) {
	tests := []struct {
		input, want []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{[]int{1, 2}, []int{2, 1}},
		{nil, nil},
		{[]int{7}, []int{7}},
		{[]int{3, 3, -1, 0}, []int{0, -1, 3, 3}},
	}
	for _, tc := range tests {
		var head *ListNode
		for i := len(tc.input) - 1; i >= 0; i-- {
			head = &ListNode{Val: tc.input[i], Next: head}
		}
		var got []int
		for p := reverseList(head); p != nil; p = p.Next {
			if len(got) >= len(tc.input) {
				t.Fatalf("reverseList(%v): cycle or excess nodes", tc.input)
			}
			got = append(got, p.Val)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("reverseList(%v) = %v; want %v", tc.input, got, tc.want)
		}
	}
}
