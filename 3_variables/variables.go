package main

import "fmt"

func main() {
	//var var_name var_type

	var name1 string = "golang"
	var is_adult1 bool = true
	var age1 int = 23
	var price float32 = 500.99

	//infer

	var name = "golanguage"
	var is_adult = false
	var age = 25
	var price1 = 600.99

	// Shorthand Syntax

	name2 := "Golang"
	price3 := 500.99

	var name3 string
	name3 = "Coding"

	fmt.Println(name1)
	fmt.Println(is_adult1)
	fmt.Println(name)
	fmt.Println(is_adult)
	fmt.Println(age)
	fmt.Println(age1)
	fmt.Println(name3)
	fmt.Println(name2)
	fmt.Println(price)
	fmt.Println(price1)
	fmt.Println(price3)

}
