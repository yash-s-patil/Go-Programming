package main

import "fmt"

// range is used for iterating over data structure
func main() {
	nums := []int{6, 7, 8}
	// for loop
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}
	// sum using range
	sum := 0
	for index, num := range nums {
		fmt.Println(index, num)
		sum = sum + num
	}
	fmt.Println("Sum:", sum)

	// iterator over map
	m := map[string]string{"fname": "john", "lname": "doe"}
	for key, value := range m {
		fmt.Println(key, value)
	}

	// range over string
	for i, c := range "golang" {
		fmt.Println(i, string(c))
	}

}
