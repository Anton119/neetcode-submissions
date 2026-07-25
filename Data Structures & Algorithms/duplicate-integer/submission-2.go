func hasDuplicate(nums []int) bool {
	mapa := make(map[int]int)

	for _, num := range nums {

		_, ok := mapa[num]

		if !ok {
			mapa[num] = 0
		} else {
			return true
		}

	}

	return false
}
