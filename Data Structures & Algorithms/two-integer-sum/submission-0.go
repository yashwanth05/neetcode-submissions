func twoSum(nums []int, target int) []int {
    mp1 := make(map[int]int)
	for i, n := range nums {
		if v, e := mp1[n]; e {
            return []int{v, i}
        }
		mp1[target - n] = i
	}
	return []int{}
}
