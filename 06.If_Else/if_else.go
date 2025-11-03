package main

import "fmt"

func main() {
	age := 14
	if age >= 18 {
		fmt.Println("Person is an adult")
	} else if age >= 12 {
		fmt.Println("Person is teenaager")
	} else {
		fmt.Println("Person is a kid")
	}

	// logical operator
	var role = "admin"
	var hasPermission = false
	if role == "admin" && hasPermission == true {
		fmt.Println("Yes")
	}

	// variable declaration inside if
	if age := 22; age >= 18 {
		fmt.Println("Person is an adult", age)
	} else if age >= 12 {
		fmt.Println("Person is a teenager", age)
	}

	// go does not have ternary operator, you will have to use normal if else
}
