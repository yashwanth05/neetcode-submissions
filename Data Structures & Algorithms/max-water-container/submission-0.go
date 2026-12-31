func maxArea(heights []int) int {
	i := 0
	j := len(heights) - 1
	result := 0
	for j > i{
		area := (j-i) * min(heights[i],heights[j])
		result = max(area, result)
		if heights[i] <= heights[j] {
			i++
		}else{
			j--
		}
	}
	return result
}
