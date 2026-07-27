func hasDuplicate(nums []int) bool {
    mapa := make(map[int]struct{})

    for _, num := range nums {
        _, ok := mapa[num]
        if ok {
            return true 
        } else {
            mapa[num] = struct{}{}
        }
    }
    return false 
}
