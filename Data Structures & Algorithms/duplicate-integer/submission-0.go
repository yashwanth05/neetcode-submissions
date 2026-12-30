func hasDuplicate(nums []int) bool {
    mp := make(map[int]bool)
	for _, v := range nums {
		_, exists := mp[v]
		if exists {
			return true
		}
		mp[v] = true
	}
	return false
}
