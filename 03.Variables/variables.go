package main

import "fmt"

func main() {
	var name1 string = "golang"

	// type automatically infer
	var name2 = "golang"

	var is_adult bool = true
	var age int = 30

	// shorthand syntax
	subject := "Maths"
	fmt.Println(subject)

	var city string
	city = "Pune"
	fmt.Println(city)

	fmt.Println(name1)
	fmt.Println(name2)
	fmt.Println(is_adult)
	fmt.Println(age)

	var price float32 = 50.5
	var price2 = 50.6
	price3 := 50.7
	fmt.Println(price, price2, price3)

}
