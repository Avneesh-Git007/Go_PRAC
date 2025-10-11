package main

import (
	"fmt"
	"maps"
)

func main() {

	m := make(map[string]string)

	m["name"] = "golang"
	m["gender"] = "male"

	fmt.Println(m["name"], m["gender"])

	m1 := make(map[string]int)
	m1["age"] = 23
	m1["class"] = 12

	fmt.Println(m1["age"], m1["class"])

	// to find out the length of map
	fmt.Println(len(m))
	fmt.Println(len(m1))

	// other way to create MAP

	m2 := map[string]int{"price": 20000, "phones": 2}
	fmt.Println(m2)

	m3 := map[string]int{"price": 20000, "phones": 2}

	fmt.Println(maps.Equal(m2, m3))

}
