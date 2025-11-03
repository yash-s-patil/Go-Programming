package main

import "fmt"

func counter() func() int {
	var count int = 0
	return func() int {
		// A closure is a function value that references variables from outside its body
		count += 1
		return count
	}
}

func main() {
	increment := counter()
	fmt.Println(increment())
	fmt.Println(increment())
}
