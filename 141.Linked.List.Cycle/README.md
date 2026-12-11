# 141. Linked List Cycle

[LeetCode](https://leetcode.com/problems/linked-list-cycle/) · Easy

Given the head of a singly linked list, determine whether it contains a cycle. A cycle exists if following Next references can revisit a node indefinitely.

## Examples

- [3,2,0,-4], pos = 1 → true
- [1,2], pos = 0 → true
- [1], pos = -1 → false

The test setup uses pos to connect the last node to an earlier node. pos is not a function argument.

## Constraints

- 0 to 10,000 nodes
- -100,000 ≤ Node.Val ≤ 100,000
- pos is -1 or a valid node index.

Can you use O(1) extra memory?
