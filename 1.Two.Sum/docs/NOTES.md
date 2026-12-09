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

Measured on Linux amd64, AMD EPYC 9V74, Go 1.23.2, GOMAXPROCS=1, three repetitions, 100ms per benchmark; medians reported. The source functions are unchanged from commit c091a68. This is a separate environment, not the repository's Go 1.27.4 target. Arrays contain zeros except an adjacent 1 and 2 (target 3); the pair is at the beginning, middle or end. This is a synthetic workload with few distinct keys, not a general performance guarantee.

| n | Position | V1 ns/op | V2 ns/op | V3 ns/op |
|---:|---|---:|---:|---:|
| 100 | first | 23.31 | 1,129 | 363 |
| 100 | middle | 1,929 | 1,675 | 1,397 |
| 100 | last | 2,577 | 2,118 | 2,324 |
| 1,000 | first | 23.72 | 10,954 | 2,506 |
| 1,000 | middle | 166,337 | 14,642 | 11,624 |
| 1,000 | last | 270,199 | 21,106 | 19,912 |
| 10,000 | first | 22.75 | 89,909 | 17,275 |
| 10,000 | middle | 17,909,511 | 143,192 | 104,119 |
| 10,000 | last | 23,773,479 | 210,031 | 185,577 |

| n | V1 B/op | V2 B/op | V3 B/op | V1 / V2 / V3 allocs/op |
|---:|---:|---:|---:|---|
| 100 | 16 | 2,728 | 2,728 | 1 / 3 / 3 |
| 1,000 | 16 | 41,000 | 41,000 | 1 / 3 / 3 |
| 10,000 | 16 | 319,528 | 319,528 | 1 / 3 / 3 |

V3 is about 128x faster than V1 for the 10,000-element late-match case, at the cost of more allocation. V3 can stop earlier than V2; it is not guaranteed faster for every input. The brute-force version wins when the first pair matches. B/op measures allocated bytes, not peak memory.

Reproduce with `make test ID=1` and `make bench ID=1`. Re-measure on the target toolchain before comparing across environments.
