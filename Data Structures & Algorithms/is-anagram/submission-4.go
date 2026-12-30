func isAnagram(s string, t string) bool {
	if(len(s) != len(t)) {
		return false
	}
	mp1 := make(map[rune]int)
	mp2 := make(map[rune]int)
	for _, v := range s {
		mp1[v]++
	}
	for _, v := range t {
		mp2[v]++
	}
	for k, v := range mp1{
		if v != mp2[k]{
			return false
		}
	}
	return true 
}
