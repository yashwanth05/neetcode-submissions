func isPalindrome(s string) bool {
	all := ""
	s = strings.ToLower(s)
    for _, ch := range s {
        if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
            all += string(ch)
        }
    }
	middle := len(all)/2
	j := len(all)-1
	fmt.Println(all)
    for i := 0; i < middle; i++ {
		if all[i] != all[j]{
			return false
		}
		j--
	}
	return true
}
