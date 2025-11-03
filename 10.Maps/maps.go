package main

import (
	"fmt"
	"maps"
)

// maps -> dict in python(key value pair)
func main() {
	// m := make(map[key data type]value data type)
	m := make(map[string]string)
	// add element
	m["name"] = "Golang"
	m["area"] = "Backend"

	// get an element
	fmt.Println(m["name"], m["area"])
	// if key value does not exist in the map it returns zero value
	fmt.Println(m["phone"]) // empty

	newmap := make(map[string]int)
	newmap["age"] = 30
	fmt.Println(newmap["age"])
	fmt.Println(newmap["phone"]) // 0 (zero value -> 0(if int), empty->if string, false-> if boolean)
	fmt.Println(len(newmap))     // 1
	newmap["price"] = 320
	fmt.Println(len(newmap)) // 2
	fmt.Println(newmap)      // map[age:30 price:320]
	// delete an element from map
	delete(newmap, "price")
	fmt.Println(newmap) // map[age:30]

	// delete all the elements from the map
	clear(newmap)
	fmt.Println(newmap) // map[]

	// one more way to declare map if you know elements
	m1 := map[string]int{"price": 30, "phones": 3}
	fmt.Println(m1) // map[phones:3 price:30]

	// to check if the element exist
	value, ok := m1["phones"]
	fmt.Println(value)
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok")
	}

	// check if two maps are equal
	fmt.Println(maps.Equal(m1, newmap))
}
