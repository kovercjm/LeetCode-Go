package main

import (
	"fmt"
	"math"
)

func findKthLargest(nums []int, k int) int {
	return quickSearch(nums, 0, len(nums), k-1)
}

func quickSearch(nums []int, start, end, k int) int {
	fmt.Println("quickSearch", start, end, k)
	if start >= end {
		return math.MinInt
	}

	if end-start == 1 {
		return nums[start]
	} else if end-start == 2 {
		if start == k {
			return nums[start]
		}
		return nums[end-1]
	}
	i, j := start+1, end-1
	for i < j {
		for i < j && nums[i] >= nums[start] {
			i++
		}
		fmt.Println("i", i)
		for i < j && nums[j] <= nums[start] {
			j--
		}
		fmt.Println("j", j)

		nums[i], nums[j] = nums[j], nums[i]
	}
	nums[start], nums[i-1] = nums[i-1], nums[start]

	fmt.Println(nums, i)
	if i-1 == k {
		return nums[i-1]
	} else if i < k {
		return quickSearch(nums, i+1, end, k)
	} else {
		return quickSearch(nums, start, i, k)
	}
}

func main() {
	fmt.Println(findKthLargest([]int{-1, 2, 0}, 2))
}
