package main

import (
	"fmt"
	"sync"
	"time"
)

func task(id int, sem chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: acquire semaphore slot
	// TODO: release slot when done (use defer)
	defer func(){<-sem}()
	sem <- struct{}{}
	fmt.Printf("task %d running\n", id)
	time.Sleep(100 * time.Millisecond)
}

func main() {
	const maxConcurrent = 3
	// TODO: create semaphore channel
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go task(i, sem, &wg)
	}
	wg.Wait()
}