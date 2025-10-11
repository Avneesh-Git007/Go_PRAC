package main

import "fmt"

// const grouping
const (
	port = 5000
	host = "locohost"
)

const age = 30
const name = "golang"

//name3:="cpp" //we can't declarare SHORTHAND out side the Function

func main() {
	const age1 = 32
	const name1 = "Java"
	name2 := "Python"

	fmt.Println(age)
	fmt.Println(name)
	//fmt.Println(name3)
	fmt.Println(age1)
	fmt.Println(name1)
	fmt.Println(name2)
	fmt.Println(port)
	fmt.Println(host)

}
