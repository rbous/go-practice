package main

import (
	// TODO: import needed packages'
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	// TODO: signal done at the end
	// TODO: print "worker <id> done"
	fmt.Printf("id: %d", id)
	wg.Done()
}

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		// TODO: increment WaitGroup counter
		// TODO: launch worker as goroutine
		
		go worker(i, &wg)
	}
	// TODO: wait for all goroutines
	wg.Wait()
}
