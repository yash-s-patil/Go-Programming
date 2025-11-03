package main

import "fmt"

func printSlice[T int | string](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

type stack[T any] struct {
	elements []T
}

func main() {
	nums := []int{1, 2, 3}
	names := []string{"golang", "TS", "Java"}
	printSlice(nums)
	printSlice(names)

	myStack := stack[int]{
		elements: []int{1, 2, 3},
	}
	myStack2 := stack[string]{
		elements: []string{"A", "B", "C"},
	}
	fmt.Println(myStack)
	fmt.Println(myStack2)
}
