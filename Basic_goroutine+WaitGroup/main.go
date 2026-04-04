package main

import (
	// TODO: import needed packages'
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	// TODO: signal done at the end
	// TODO: print "worker <id> done"
	defer wg.Done()
	fmt.Printf("id: %d\n", id)
}

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		// TODO: increment WaitGroup counter
		// TODO: launch worker as goroutine
		wg.Add(1)
		go worker(i, &wg)
	}
	// TODO: wait for all goroutines
	wg.Wait()
}
