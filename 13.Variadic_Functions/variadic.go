package main

import "fmt"

// interface{} - for any type
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total = total + num
	}
	return total
}

func main() {
	// variadic functions - unlimited no of parameter can be passed
	fmt.Println(1, 2, 3, 4, 5, 76, "Hello") 
	nums := []int{3, 4, 5, 6}
	result := sum(nums...) // spread operator
	fmt.Println(result)
}
 