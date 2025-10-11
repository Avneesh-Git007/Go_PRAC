package main

import (
	"fmt"
	"time"
)

func main() {
	// switch case

	i := 2
	switch i {
	case 1:
		fmt.Println("one")

	case 2:
		fmt.Println("two")

	default:
		fmt.Println("öther number")
	}

	// Multiple condition switch

	switch time.Now().Weekday() {
	case time.Sunday, time.Saturday:
		fmt.Println("it's Weekend")

	default:
		fmt.Println("it's working day")

	}

	// TYPE switch

	WhoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("it's INTEGER")
		case string:
			fmt.Println("it's STRING")
		case bool:
			fmt.Println("it's BOOLEAN")
		default:
			fmt.Println("other", t)
		}
	}
	WhoAmI("Avneesh chaudhary")

}
