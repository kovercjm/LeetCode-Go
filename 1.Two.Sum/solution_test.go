package twosum

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums []int
		target int
		want [2]int
	}{
		{[]int{2, 7, 11, 15}, 9, [2]int{0, 1}},
		{[]int{3, 2, 4}, 6, [2]int{1, 2}},
		{[]int{3, 3}, 6, [2]int{0, 1}},
		{[]int{-3, 4, 3, 90}, 0, [2]int{0, 2}},
		{[]int{0, 4, 3, 0}, 0, [2]int{0, 3}},
		{[]int{-1000000000, 1000000000}, 0, [2]int{0, 1}},
	}
	for _, tc := range tests {
		got := twoSum(tc.nums, tc.target)
		if len(got) != 2 || !((got[0] == tc.want[0] && got[1] == tc.want[1]) ||
			(got[0] == tc.want[1] && got[1] == tc.want[0])) {
			t.Errorf("twoSum(%v, %d) = %v; want %v (either order)", tc.nums, tc.target, got, tc.want)
		}
	}
}
