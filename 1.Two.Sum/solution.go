package twosum

// v1
// func twoSum(nums []int, target int) []int {
// 	for i := 0; i < len(nums)-1; i++ {
// 		for j := i + 1; j < len(nums); j++ {
// 			if nums[i]+nums[j] == target {
// 				return []int{i, j}
// 			}
// 		}
// 	}
// 	return []int{-1, -1} // should not reach here
// }

// v2
// func twoSum(nums []int, target int) []int {
// 	numMap := make(map[int]int, len(nums))
// 	for i, num := range nums {
// 		numMap[target-num] = i
// 	}
// 	for i := range nums {
// 		if j, ok := numMap[nums[i]]; ok && i != j {
// 			return []int{i, j}
// 		}
// 	}
// 	return []int{-1, -1} // should not reach here
// }

// v3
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
