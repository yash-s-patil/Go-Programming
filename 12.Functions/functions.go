package main

import "fmt"

func add(a, b int) int {
	return a + b
}

// multiple return
func getLanguages() (string, string, string) {
	return "golang", "java", "c++"
}

// function returns function
func processIt() func(a int) int {
	return func(a int) int {
		return 4
	}
}

func main() {
	result := add(3, 5)
	fmt.Println(result)
	fmt.Println(getLanguages())
	lang1, lang2, lang3 := getLanguages()
	fmt.Println(lang1, lang2, lang3)
	fn := processIt()
	fmt.Println(fn(5))
}
