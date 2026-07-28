func twoSum(nums []int, target int) []int {
	mapa := make(map[int]int)
	for i, num := range nums {
		dif := target - num
		_, ok := mapa[dif]
		if !ok {
			mapa[num] = i

		} else {
			return []int{mapa[dif], i}
		}

	}
	return nil
}