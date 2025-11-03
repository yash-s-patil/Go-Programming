// race condition -> it might occur when a single resource is been modified my multiple processes concurrently, one process will modify the change done by other process
// mutex -> when a resource is getting modified by one go routine it gets locked, at a particular time only goroutine can modify it. Other goroutine have to wait
package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()
	p.mu.Lock()
	p.views += 1
}

func main() {
	var wg sync.WaitGroup
	myPost := post{
		views: 0,
	}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go myPost.inc(&wg)
	}
	wg.Wait()

	fmt.Println(myPost.views)
}
