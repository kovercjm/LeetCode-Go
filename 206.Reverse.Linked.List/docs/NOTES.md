# Reverse Linked List

## V1 — Explicit successor

Save the next node, reverse the current link, and advance the three references. The loop stops at the last node, whose link is handled separately. Empty and single-node inputs have explicit guards.

## V2 — Multiple assignment

Use Go's two-phase assignment to evaluate old values and selector operands before writing assignments. The statement `head.Next, pre, head = pre, head, head.Next` reverses the current link and advances both references. The loop handles all nodes uniformly.

## Compare

| Version | Time | Auxiliary space |
|---|---|---|
| V1 | O(n) | O(1) |
| V2 | O(n) | O(1) |
| Recursive alternative (not implemented) | O(n) | O(n) |

Both versions are asymptotically optimal. V2 is shorter but relies on precise Go assignment semantics. CI for commit 7a1f50c passed the test step; five fixed cases are defined per version. The benchmark repeatedly reverses the same list, updating its head each iteration, excluding construction. Run `make bench ID=206`. Numerical measurements and official judge results are not yet verified.
