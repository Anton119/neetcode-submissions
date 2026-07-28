func twoSum(nums []int, target int) []int {
	indicies := []int{}
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				indicies = append(indicies, i)
				indicies = append(indicies, j)
			}
		}
	}
	return indicies
}