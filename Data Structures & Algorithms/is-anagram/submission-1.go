func isAnagram(s string, t string) bool {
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
	for k, v := range mp2{
		if v != mp1[k]{
			return false
		}
	}
	return true 
}
