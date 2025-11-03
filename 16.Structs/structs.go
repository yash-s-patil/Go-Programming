package main

import (
	"fmt"
	"time"
)

// struct -> to group multiple fields together, it's like a blueprint
// order struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
}

// constructor
func newOrder(id string, amount float32, status string) *order {
	// initial setup goes here...
	MyOrder3 := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &MyOrder3
}

// methods
// receiver type
// when changing struct value use pointer when just getting the value dont use pointer
func (o *order) changeStatus(status string) {
	o.status = status
}

func (o order) getAmount() float32 {
	return o.amount
}

func main() {

	// if using struct only one time - inline struct
	language := struct {
		name   string
		isGood bool
	}{"golang", true}

	fmt.Println(language)

	// call constuctor
	myOrderNew := newOrder("1", 30.50, "received")
	fmt.Println(*myOrderNew) 
	fmt.Println(myOrderNew.amount)

	// order struct instance
	// if a particular field is not set, then zero value is set (0 for int & float, "" for string, false for bool)
	myOrder := order{
		id:     "1",
		amount: 50.00,
		status: "received",
	}

	myOrder.changeStatus("confirmed")
	fmt.Println(myOrder)
	fmt.Println(myOrder.getAmount())

	myOrder.createdAt = time.Now()
	fmt.Println(myOrder.status)
	myOrder.status = "paid"
	fmt.Println("myOrder instance", myOrder)

	myOrder2 := order{
		id:        "2",
		amount:    100,
		status:    "delivered",
		createdAt: time.Now(),
	}
	fmt.Println("myOrder2 instance", myOrder2)
}
