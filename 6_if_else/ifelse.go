package main

import "fmt"

func main() {
	age := 20

	if age >= 18 {
		fmt.Println("person is adult")
	} else {
		fmt.Println("person is not adult")
	}

	runs := 30

	if runs >= 100 {
		fmt.Println("it's a century")
	} else if runs >= 50 {
		fmt.Println("it's a half century")
	} else {
		fmt.Println("it's not a any type of century ")
	}

	var role = "coder"
	// var haspermit = false
	var haspermit = true

	if role == "coder" || haspermit {
		fmt.Println("yes")
	}

	if role == "coder" && haspermit {
		fmt.Println("yes sir")
	}

	// Another way to write if loop
	if age := 23; age >= 18 {
		fmt.Println("ADULT")
	}

}
