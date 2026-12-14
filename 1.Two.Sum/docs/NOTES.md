# Two Sum — Solution Evolution

## V1 — Brute Force

Enumerate each distinct pair of indices and check its sum. Starting the inner loop at the next index avoids repeated pairs.

**Limitation:** previously inspected values do not help future lookups; repeated searches scale poorly.

## V2 — Two-pass Hash Map

Record each element's required complement and original index, then look up current values in a second pass. Direct array indexing was considered first, but negative and widely spaced values make a dense array unsuitable. A map stores only the needed keys.

**Limitation:** the first pass must finish even when a matching pair appears at the beginning.

## V3 — Single-pass Hash Map

Combine lookup and insertion in one pass. Look up the current value before recording its complement so only earlier elements can match. Return immediately when a pair is found.

**Limitation:** additional storage is required; reserving capacity for the entire input can allocate unnecessary memory for an early match.

## Alternative — Sorting + Two Pointers

Sort by value while preserving original indices, then use two inward-moving pointers. Ordering eliminates impossible candidates without revisiting them. This approach was discussed but not implemented.

## Compare

| Solution | Time | Auxiliary space |
|---|---|---|
| V1 | O(n²) | O(1) |
| V2 | Expected O(n) | O(n) |
| V3 | Expected O(n) | O(n) |
| Sorting + two pointers (not implemented) | O(n log n) | O(n) |

### Correctness

All three submitted implementations passed 6 fixed examples and 32,485 exhaustive unique-solution inputs (length 2–6, values -2…2, targets -4…4). V1's official web acceptance was reported by the author; official V2/V3 results have not been established.

### Benchmark

The benchmark harness covers beginning, middle and end matches for lengths 100, 1,000 and 10,000. Inputs contain zeros except an adjacent 1 and 2 (target 3). This synthetic workload has few distinct keys and does not represent every distribution.

Historical numerical results were previously recorded here, but their raw execution logs could not be recovered during evidence reconciliation. They are retained in Git history and are not verified measurements for comparison. No new benchmark was executed in this reconciliation. B/op measures allocated bytes, not peak memory.

Reproduce with `make test 1` or `make bench 1`.
