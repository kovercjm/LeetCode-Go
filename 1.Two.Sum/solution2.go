//go:build ignore

package twosum

func twoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i, num := range nums {
		numMap[target-num] = i
	}
	for i := range nums {
		if j, ok := numMap[nums[i]]; ok && i != j {
			return []int{i, j}
		}
	}
	return []int{-1, -1} // should not reach here
}
