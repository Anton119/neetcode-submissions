func hasDuplicate(nums []int) bool {
    
	existMap := make(map[int]struct{})
	for _, num := range nums {
		if _,ok := existMap[num]; ok {
			return true 
		} else {
			existMap[num] = struct{}{}
		}
	}
	return false 
}
