package main

import "fmt"

func main() {
	// rangeiin slice
	nums := []int{6, 7, 8}
	sum := 0

	for i, num := range nums {
		fmt.Println(i, num)
		sum = sum + nums[i]

	}
	fmt.Println(sum)

	//RAnge in maps

	m := map[string]string{"fname": "jon", "age": "23", "lastname": "doe"}

	for k, v := range m {
		fmt.Println(k, v) // if we want only key we print only 'k' (for k:=range m { } then print)

	}

	// Range in strings

	for i, s := range "Golang" {
		fmt.Println(i, s) // this will gives us the unicode point rune

		//if we want to print as it is string we use the in build function string()
		fmt.Println(i, string(s))

	}
}
