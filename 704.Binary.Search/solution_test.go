package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		nums []int
		target, want int
	}{
		{[]int{-1, 0, 3, 5, 9, 12}, 9, 4},
		{[]int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{[]int{5}, 5, 0},
		{[]int{5}, 4, -1},
		{[]int{1, 3}, 1, 0},
		{[]int{1, 3}, 3, 1},
		{[]int{1, 3}, 2, -1},
		{[]int{-9, -6, -3, 0, 5}, -9, 0},
		{[]int{-9, -6, -3, 0, 5}, 5, 4},
		{[]int{-9, -6, -3, 0, 5}, -10, -1},
		{[]int{-9, -6, -3, 0, 5}, 6, -1},
	}
	for _, tc := range tests {
		if got := search(tc.nums, tc.target); got != tc.want {
			t.Errorf("search(%v, %d) = %d; want %d", tc.nums, tc.target, got, tc.want)
		}
	}
}
