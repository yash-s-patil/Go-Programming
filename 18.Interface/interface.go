package main

import "fmt"

type paymenter interface {
	pay(amount float32)
}

type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// logic to make payment
	fmt.Println("making payment using razorpay", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe", amount)
}

type fakepayment struct{}

func (f fakepayment) pay(amount float32) {
	fmt.Println("making payment using fake gateway for testing purposes")
}

func main() {
	// stripePaymentGW := stripe{}
	razorpayPaymentGW := razorpay{}
	// fakepaymentGW := fakepayment{}
	newPayment := payment{
		gateway: razorpayPaymentGW,
	}
	newPayment.makePayment(100)
}
