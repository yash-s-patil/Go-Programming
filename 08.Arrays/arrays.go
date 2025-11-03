package main

import "fmt"

// arrays - numbered sequence of specific length
func main() {
	var nums [4]int
	fmt.Println(nums) // all zero default [0 0 0 0]
	nums[0] = 1
	fmt.Println(nums[0])
	fmt.Println(nums) // [1 0 0 0]
	// array length
	fmt.Println(len(nums))

	var vals [4]bool
	fmt.Println(vals) // all false default [false false false false]
	vals[2] = true
	fmt.Println(vals) // [false false true false]

	var names [3]string
	fmt.Println(names) // [  ]
	names[0] = "golang"
	fmt.Println(names) // [golang  ]

	// add values at array declaraton
	nums1 := [3]int{1, 2, 3}
	fmt.Println(nums1) // [1 2 3]

	// 2d array
	nums2 := [3][2]int{{3, 4}, {5, 6}, {5, 4}}
	fmt.Println(nums2)

	// use array when fixed size, its predictable (memory optimization, constant time access)
}
