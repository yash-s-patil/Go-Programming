// channels - multiple goroutines run concurrently, when goroutines want to send or receive data between them they use channels
// unbuffered channel -> they are blocking in nature, only one data can go at a time and when data is send it should be received on the other end and then next data will be send
// buffered channel -> limited amount of data can be send without blocking
package main

import (
	"fmt"
	"time"
)

func processNum(numChan chan int) {
	for num := range numChan {
		fmt.Println("processing number", num)
		time.Sleep(time.Second)
	}
}

func sum(result chan int, num1 int, num2 int) {
	numResult := num1 + num2
	result <- numResult
}

// channel goroutine synchronization
func task(done chan bool) {
	defer func() {
		done <- true
	}()
	fmt.Println("processing...")
}

func emailSender(emailChan <-chan string, done chan<- bool) {
	defer func() {
		done <- true
	}()
	for email := range emailChan {
		fmt.Println("sending email to", email)
		time.Sleep(time.Second)
	}
}

func main() {
	// buffered channel
	emailChan := make(chan string, 100)
	done := make(chan bool)
	go emailSender(emailChan, done)
	for i := 0; i < 100; i++ {
		emailChan <- fmt.Sprintf("%d@gmail.com", i)
	}
	fmt.Println("done sending")
	// imp to close the channel
	close(emailChan)
	<-done
	// emailChan <- "1@example.com"
	// emailChan <- "2@example.com"

	// fmt.Println(<-emailChan)
	// fmt.Println(<-emailChan)
	//done := make(chan bool)
	//go task(done)
	// <-done // blocking in nature

	// numChan := make(chan int)
	// go processNum(numChan)
	// for {
	// 	numChan <- rand.Intn(100)
	// }

	// result := make(chan int)
	// go sum(result, 4, 5)
	// res := <-result
	// fmt.Println(res)

	// time.Sleep(time.Second * 2)
	// messageChan := make(chan string)
	// messageChan <- "ping"
	// msg := <-messageChan
	// fmt.Println(msg)
}
