package twosum

func twoSum(nums []int, target int) []int {
	numMap := make(map[int]int, len(nums))
	for i, num := range nums {
		if j, ok := numMap[nums[i]]; ok {
			return []int{i, j}
		}
		numMap[target-num] = i
	}
	return []int{-1, -1} // should not reach here
}
