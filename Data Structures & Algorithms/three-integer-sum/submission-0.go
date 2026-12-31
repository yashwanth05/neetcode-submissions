func threeSum(nums []int) [][]int {
	sort.Slice(nums, func(i,j int) bool {
		return nums[i] < nums[j]
	})
	result := [][]int{}
	for i, v := range nums {
		if i>0 && nums[i-1] == v {
			continue
		}
		target := -v
		j := i + 1
		k := len(nums) - 1
		for k>j {
			temp := nums[k] + nums[j]
			if temp > target {
				k--
			} else if temp < target {
				j++
			} else {
				tempArr := []int{v,nums[j],nums[k]}
				result = append(result, tempArr)
				j++
			}
		}
	}
	return result
}
