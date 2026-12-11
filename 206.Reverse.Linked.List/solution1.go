//go:build ignore

package reverselist

import "github.com/kovercjm/leetcode-go/data_structure"

type ListNode = data_structure.ListNode

func reverseList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	var pre *ListNode
	cur, next := head, head.Next
	for next != nil {
		cur.Next = pre
		pre = cur
		cur = next
		next = next.Next
	}
	cur.Next = pre
	return cur
}
