package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, num := range nums {

		total = total + num
	}
	return total
}

func main() {
	// if we want to pass slice
	nums := []int{3, 4, 7}

	result1 := sum(nums...)
	fmt.Println(result1)

	result := sum(1, 4, 7, 5)
	fmt.Println(result)

}
