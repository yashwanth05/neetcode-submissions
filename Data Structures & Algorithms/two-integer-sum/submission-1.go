func twoSum(nums []int, target int) []int {
    sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})
	left := 0
	right := len(nums) - 1
	for left<right {
		sum := nums[left] + nums[right]
		if sum > target {
			right--
		} else if sum < target{
			left++
		} else{
			return []int{left,right}
		}
	}
	return []int{}
}
