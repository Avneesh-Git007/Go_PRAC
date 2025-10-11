package main

import "fmt"

func add(a int, b int) int {
	// ans := a+b
	return a + b
}

// we can return multiple values from a function
func getlang() (string, string, string) {
	return "golang", "java", "cpp"
}

func main() {

	result := add(3, 6)
	fmt.Println(result)

	lang1, lang2, lang3 := getlang()
	fmt.Println(lang1, lang2, lang3)
	//fmt.Println(getlang())

	// if we dont want any value so we can use under_scor on the place of them ex- we don't need langa3 we use like this

	// lang1 ,lang2 , _ := getlang()
	// fmt.Println(lang1 , lang2)

}
