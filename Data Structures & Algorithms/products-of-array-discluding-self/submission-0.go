func productExceptSelf(nums []int) []int {
	result := make([]int,0,0)
	pre := 1
	for _, v := range nums {
		result = append(result, pre)
		pre = pre*v
	}
	post := 1
	for i := len(nums) - 1; i >= 0; i-- {
    	result[i] = result[i] * post
		post = post*nums[i]
	}
	return result
}