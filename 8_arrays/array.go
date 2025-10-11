package main

import "fmt"

func main(){

	var nums [4]int
	nums[0] =1

	fmt.Println(nums[0])

	// to print whole array
	fmt.Println(nums)
	// to find the length of a array we use len() function

	fmt.Println(len(nums))

	var val [4]bool

	fmt.Println(val)


	var str [4]string
	fmt.Println(str)


	// assign values to Arrays
	values :=[4]int{1,2,3,4}
	fmt.Println(values)

	// 2D arrays in GOlang

	num :=[2][2]int{{2,3},{4,5}}
	fmt.Println(num)
	

}