package main

import "fmt"

// for = only construct in go looping
func main() {

	// while loop
	var i = 1
	for i <= 5 {
		fmt.Println(i)

		i = i + 1

	}

	// infinite loop

	// for {
	// 	fmt.Println("1")
	// }

	// classic for loop

	for i := 0; i < 4; i++ {
		// break -> to stop the loop

		// continue
		if i == 2 {
			continue
		}
		fmt.Println(i)
	}

	// range
	for i := range 3 {
		fmt.Println(i)
	}
}
