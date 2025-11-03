package main

import "fmt"

// pass by value (copy is created) (we are changing the copy)
func changeNumByValue(num int) {
	num = 5
	fmt.Println("In chnagenumByValue", num)
}

// pass by reference(actual value address is passed) (modify the actual value)
func changeNumByReference(num *int) {
	*num = 5
	fmt.Println("In changeNumByReference", *num)
}

func main() {
	num := 1
	changeNumByValue(num)
	fmt.Println("after changenum in main(pass by value)", num)

	changeNumByReference(&num)
	fmt.Println("after changenum in main(pass by reference)", num)
}
