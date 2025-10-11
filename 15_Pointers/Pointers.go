package main

import "fmt"

// to change the passed arguement we have to send the reference(address) of the main function num

func changenumber(num *int) {
	*num = 5 // this num is the copy of the passed num
	fmt.Println("Change number in new function :", *num)
}

func main() {
	num := 1

	// to check the memory  address
	fmt.Println("memory address", &num)

	changenumber(&num)
	fmt.Println("number in the main function : ", num)

}
