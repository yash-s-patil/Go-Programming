package main

import (
	"fmt"
	"slices"
)

// slice - dynamic array, automatic expand, use if you dont know how many elements will be there in array
// lots of useful methods
func main() {
	// declare but not initialized(nil)
	var nums []int
	fmt.Println(nums)        //[]
	fmt.Println(nums == nil) //true
	fmt.Println(len(nums))   // 0

	// 2 = initial size, 5 = initial capacity
	var nums2 = make([]int, 2, 5)
	fmt.Println(cap(nums2))   // 5 capacity -> max no of elements that can fit (resize when elements added)
	fmt.Println(nums2)        // [0, 0]
	fmt.Println(nums2 == nil) // false
	nums2 = append(nums2, 1)
	fmt.Println(nums2)      // [0 0 1]
	fmt.Println(cap(nums2)) // capacity doubles if we add more than 5 elements

	var nums3 = make([]int, 0, 5)
	fmt.Println(nums3) // []
	nums3 = append(nums3, 33)
	fmt.Println(nums3) // [33]

	// other way to declare slice
	numbers := []int{}
	fmt.Println(numbers) // []
	numbers = append(numbers, 21)
	fmt.Println(numbers) // [21]

	nums2[0] = 111
	fmt.Println(nums2) // [111 0 1]
	nums2[1] = 4
	fmt.Println(nums2) // [111 4 1]

	// copy slice
	var newnumber1 = make([]int, 0)
	newnumber1 = append(newnumber1, 11)
	var newnumber2 = make([]int, len(newnumber1))
	copy(newnumber2, newnumber1)
	fmt.Println(newnumber1, newnumber2)

	// slice operator
	var a = []int{1, 2, 3, 4}
	fmt.Println(a[0:2]) // [1 2]
	fmt.Println(a[:3])  // [1 2 3]
	fmt.Println(a[2:])  // [3 4]

	// slice package
	var abc = []int{1, 2, 3}
	var xyz = []int{1, 2, 4}
	fmt.Println(slices.Equal(abc, xyz)) // false

	// 2d slice
	var num2d = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(num2d)
}
