# LeetCode-Go

Go solutions and algorithm practice, organized by problem.

## Reviewed problems

| ID | Problem | Difficulty | Topics | Solutions | Notes |
|---:|---|---|---|---:|---|
| 1 | [Two Sum](1.Two.Sum/README.md) | Easy | Array, Hash Table | 3 | [EN](1.Two.Sum/docs/NOTES.md) · [中文](1.Two.Sum/docs/NOTES_CN.md) |
| 704 | [Binary Search](704.Binary.Search/README.md) | Easy | Binary Search | 1 | [EN](704.Binary.Search/docs/NOTES.md) · [中文](704.Binary.Search/docs/NOTES_CN.md) |
| 206 | [Reverse Linked List](206.Reverse.Linked.List/README.md) | Easy | Linked List | 2 | [EN](206.Reverse.Linked.List/docs/NOTES.md) · [中文](206.Reverse.Linked.List/docs/NOTES_CN.md) |

Only reviewed problems receive topic labels to avoid exposing hints for upcoming exercises.

## Current exercises — Batch 001 continuation

| ID | Problem | Difficulty |
|---:|---|---|
| 3 | [Longest Substring Without Repeating Characters](3.Longest.Substring.Without.Repeating.Characters/README.md) | Medium |
| 20 | [Valid Parentheses](20.Valid.Parentheses/README.md) | Easy |

## Batch 002 — Additional exercises

| ID | Problem | Difficulty |
|---:|---|---|
| 141 | [Linked List Cycle](141.Linked.List.Cycle/README.md) | Easy |
| 242 | [Valid Anagram](242.Valid.Anagram/README.md) | Easy |

Exercise stubs intentionally fail when tested locally until implemented. CI compiles untouched scaffold functions without executing their tests, and reports them as pending. Topic labels and solution notes are added only after review.

## Historical problems (not yet revalidated)

- [15.3Sum](15.3Sum/)
- [18.4Sum](18.4Sum/)
- [19.Remove.Nth.Node.From.End.of.List](19.Remove.Nth.Node.From.End.of.List/)
- [24.Swap.Nodes.in.Pairs](24.Swap.Nodes.in.Pairs/)
- [27.Remove.Element](27.Remove.Element/)
- [59.Spiral.Matrix.II](59.Spiral.Matrix.II/)
- [74.Search.a.2D.Matrix](74.Search.a.2D.Matrix/)
- [77.Combinations](77.Combinations/)
- [142.Linked.List.Cycle.II](142.Linked.List.Cycle.II/)
- [151.Reverse.Words.in.a.String](151.Reverse.Words.in.a.String/)
- [160.Intersection.of.Two.Linked.Lists](160.Intersection.of.Two.Linked.Lists/)
- [202.Happy.Number](202.Happy.Number/)
- [203.Remove.Linked.List.Elements](203.Remove.Linked.List.Elements/)
- [209.Minimum.Size.Subarray.Sum](209.Minimum.Size.Subarray.Sum/)
- [344.Reverse.String](344.Reverse.String/)
- [349.Intersection.of.Two.Arrays](349.Intersection.of.Two.Arrays/)
- [383.Ransom.Note](383.Ransom.Note/)
- [454.4Sum.II](454.4Sum.II/)
- [541.Reverse.String.II](541.Reverse.String.II/)
- [557.Reverse.Words.in.a.String.III](557.Reverse.Words.in.a.String.III/)
- [852.Peak.Index.in.a.Mountain.Array](852.Peak.Index.in.a.Mountain.Array/)
- [974.Subarray.Sums.Divisible.by.K](974.Subarray.Sums.Divisible.by.K/)
- [977.Squares.of.a.Sorted.Array](977.Squares.of.a.Sorted.Array/)
- [1002.Find.Common.Characters](1002.Find.Common.Characters/)
- [1281.Subtract.the.Product.and.Sum.of.Digits.of.an.Integer](1281.Subtract.the.Product.and.Sum.of.Digits.of.an.Integer/)
- [2500.Delete.Greatest.Value.in.Each.Row](2500.Delete.Greatest.Value.in.Each.Row/)

## Development

- Each new or reviewed problem uses `solution1.go`, `solution2.go`, etc. with the original function signature; shared `solution_test.go` and optional `benchmark_test.go` live beside them.
- Keep one default solution without a build constraint. Other solutions use `//go:build ignore`. Explicit file selection by Make compiles each version independently without rewriting source or exporting functions.
- Technical notes belong in `docs/NOTES.md` and `docs/NOTES_CN.md`, with comparisons at the end.
- This convention is applied incrementally; historical directories are not bulk-migrated.

| Command | Purpose |
|---|---|
| `make new 206` | Copy latest solution into a new version, preserving the old implementation |
| `make test 206 2` | Test and benchmark version 2 |
| `make bench 206 2` | Benchmark version 2 only |
| `make test 206` | Test and benchmark all versions of problem 206 |
| `make bench 206` | Benchmark all versions without unit tests |
| `make test ID=1` | Test and benchmark all versions of problem 1 |
| `make test ID=1 V=2` | Test and benchmark version 2 only |
| `make bench ID=1` | Benchmark all versions |
| `make test` | Test and benchmark changed problems vs upstream (fallback: HEAD), including untracked files |
| `make bench` | Benchmark changed problems only |
| `make test ID=all` | All prepared problems |
| `make test BASE=<commit>` | Changed problems vs explicit base |

Historical directories without the numbered solution and common test are skipped by batch commands. A clean synchronized tree can have no changed problems; use ID explicitly. The test command first tests all selected versions. Only if every selected implementation passes (and any CI-only pending scaffolds compile) does it benchmark the selected implemented versions. Any test failure skips the entire benchmark phase and returns a nonzero exit status. Missing benchmark files are reported. Benchmarks run single-core, three repetitions by default; `BENCHTIME` and `COUNT` are configurable. Official judging remains optional and manual.
