
func threeSum(nums []int) [][]int {
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})

	result := [][]int{}

	for i, v := range nums {
		if i > 0 && nums[i-1] == v {
			continue
		}

		target := -v
		left, right := i+1, len(nums)-1

		for left < right {
			if left > i+1 && nums[left] == nums[left-1] {
				left++
				continue
			}

			sum := nums[left] + nums[right]

			if sum > target {
				right--
			} else if sum < target {
				left++
			} else {
				result = append(result, []int{v, nums[left], nums[right]})
				left++
			}
		}
	}

	return result
}
