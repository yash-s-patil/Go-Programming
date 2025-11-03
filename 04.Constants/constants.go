package main

import "fmt"

// allowed to be declared outside main
// const age = 50
// var name string = "golang"

func main() {
	// once declared and assigned it can't be changed afterwards
	const name = "Golang"
	const age = 30
	fmt.Println(age)
	fmt.Println(name)

	// multiple constant grouping
	const (
		port int    = 5000
		host string = "localhost"
	)
	fmt.Println(port, host)
}
