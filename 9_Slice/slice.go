package main

import (
	"fmt"
	"slices"
)

func main() {

	// uninitialized slice is Nil
	var num []int

	fmt.Println(num == nil)
	fmt.Println(len(num))

	// other way
	// var nums = make ([]int,2,5)

	var nums = make([]int, 0, 5) // we take 0 because we don't want 0 on the other place afer append

	fmt.Println(len(nums))
	fmt.Println(nums)
	// for to find capacity

	// fmt.Println(cap(nums))

	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	nums = append(nums, 4)
	nums = append(nums, 5)
	nums = append(nums, 6)

	fmt.Println(nums)
	fmt.Println(cap(nums))

	// COPY Slices

	var nums2 = make([]int, len(nums))

	copy(nums2, nums)
	fmt.Println(nums, nums2)

	fmt.Println(len(nums2))

	// to print a particular range from slice operator

	var val = []int{1, 2, 3, 4, 5, 6}

	fmt.Println(val[0:2])
	fmt.Println(val[:3])
	fmt.Println(val[1:])

	// Slice Package to check that two slices are equal or not

	var N1 = []int{1, 2, 3, 4}
	var N2 = []int{1, 2, 3, 4}

	fmt.Println(slices.Equal(N1, N2))

	// 2D Slices
	var nm = [][]int{{1, 2, 3}, {6, 7, 8}}
	fmt.Println(nm)

}
