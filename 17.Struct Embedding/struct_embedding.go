package main

import (
	"fmt"
	"time"
)

type customer struct {
	name  string
	phone string
}

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer
}

func main() {
	newCustomer := customer{
		name:  "John",
		phone: "1234321",
	}

	newOrder := order{
		id:       "1",
		amount:   30.00,
		status:   "received",
		customer: newCustomer,
	}
	newOrder.customer.name = "Robin"
	fmt.Println(newOrder)
}
