func groupAnagrams(strs []string) [][]string {
	mp := make(map[[26]int][]string)
	for _, v := range strs {
		mp1 := [26]int{}
		for _, s := range v {
			mp1[s-'a']++
		}
		mp[mp1] = append(mp[mp1],v)
	}
	result := make([][]string,0)
	for _, v := range mp {
		result = append(result, v)
	}
	return result
}
