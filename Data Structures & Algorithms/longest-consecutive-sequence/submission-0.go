func longestConsecutive(nums []int) int {
	mp1 := make(map[int]struct{})
	for _, n := range nums {
		sample := struct{}{}
		if _, e := mp1[n]; !e {
			mp1[n] = sample
		}
	}
	longest := 0
	for _, v := range nums {
		if _, ok := mp1[v-1]; !ok{
			length := 0
			for {
				if _, ok := mp1[v+length]; !ok{
					break
				}
				length++
			}
			longest = max(length, longest)
		}
	}
	return longest
}
