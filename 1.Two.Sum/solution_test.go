package twosum

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   [2]int
	}{
		{[]int{2, 7, 11, 15}, 9, [2]int{0, 1}},
		{[]int{3, 2, 4}, 6, [2]int{1, 2}},
		{[]int{3, 3}, 6, [2]int{0, 1}},
		{[]int{-3, 4, 3, 90}, 0, [2]int{0, 2}},
		{[]int{0, 4, 3, 0}, 0, [2]int{0, 3}},
		{[]int{-1000000000, 1000000000}, 0, [2]int{0, 1}},
	}
	for _, tc := range tests {
		checkPair(t, tc.nums, tc.target, tc.want)
	}
}

func checkPair(t *testing.T, nums []int, target int, want [2]int) {
	t.Helper()
	got := twoSum(nums, target)
	if len(got) != 2 || !((got[0] == want[0] && got[1] == want[1]) ||
		(got[0] == want[1] && got[1] == want[0])) {
		t.Fatalf("twoSum(%v, %d) = %v; want %v (either order)", nums, target, got, want)
	}
}

func TestExhaustive(t *testing.T) {
	count := 0
	for n := 2; n <= 6; n++ {
		nums := make([]int, n)
		var enumerate func(int)
		enumerate = func(pos int) {
			if pos < n {
				for x := -2; x <= 2; x++ {
					nums[pos] = x
					enumerate(pos + 1)
				}
				return
			}
			for target := -4; target <= 4; target++ {
				var want [2]int
				matches := 0
				for i := 0; i < n; i++ {
					for j := i + 1; j < n; j++ {
						if nums[i]+nums[j] == target {
							want = [2]int{i, j}
							matches++
						}
					}
				}
				if matches == 1 {
					checkPair(t, nums, target, want)
					count++
				}
			}
		}
		enumerate(0)
	}
	t.Logf("unique-solution inputs checked: %d", count)
}
