package main

func MoveZeroes(nums []int) {
	i := 0

	for j := range len(nums) {
		if nums[j] != 0 {
			nums[i] = nums[j]
			i++
		}
	}

	for i < len(nums) {
		nums[i] = 0
		i++
	}
}
