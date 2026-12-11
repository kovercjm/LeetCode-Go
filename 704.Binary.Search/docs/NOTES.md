# Binary Search

## V1 — Closed interval

Maintain the invariant that any remaining candidate is in [start, end]. Discard the middle and the impossible half after each unsuccessful comparison. The loop terminates when the interval is empty. Computing the midpoint as start + (end-start)/2 avoids overflow for valid nonnegative indices.

## Compare

| Version | Time | Auxiliary space |
|---|---|---|
| V1 | O(log n) | O(1) |

Asymptotically optimal in the comparison model. CI for commit 7a1f50c passed the test step; 11 fixed cases are defined. The new benchmark measures hits and misses at three sizes, excluding input construction. Run `make bench ID=704`. Numerical measurements and official judge results are not yet verified.
