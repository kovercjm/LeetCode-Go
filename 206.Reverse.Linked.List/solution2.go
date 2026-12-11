package reverselist

import (
	"github.com/kovercjm/leetcode-go/data_structure"
)

type ListNode = data_structure.ListNode

func reverseList(head *ListNode) *ListNode {
	var pre *ListNode

	for head != nil {
		head.Next, pre, head = pre, head, head.Next
	}

	return pre
}
