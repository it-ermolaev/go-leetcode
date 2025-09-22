package main

import "sort"

func MoveZeroes(nums []int) {
	var index int

	sort.Slice(nums, func(i, j int) bool {
		if nums[i] != 0 {
			return false
		}

		index = i + 1

		return nums[i] < nums[j]
	})

	copy(nums, append(nums[index:], nums[0:index]...))
}
