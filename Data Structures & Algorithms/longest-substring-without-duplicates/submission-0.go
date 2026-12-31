
func lengthOfLongestSubstring(s string) int {
	result := 0
	i := 0
	j := 0

	mp := make(map[byte]struct{})

	for j < len(s) {
		if _, exists := mp[s[j]]; !exists {
			mp[s[j]] = struct{}{}
			result = max(result, j-i+1)
			j++
		} else {
			delete(mp, s[i])
			i++
		}
	}

	return result
}
