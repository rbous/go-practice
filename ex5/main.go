package main

import (
	"fmt"
	"sync"
)

func square(in <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: read from in, square each, send to out
	for i := range in {
		out <- i * i
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}

	// Fan-out: 4 worker channels
	channels := make([]chan int, 4)
	for i := range channels {
		channels[i] = make(chan int, 2)
	}

	// TODO: distribute nums across worker channels
	// TODO: close each worker channel after sending
	for i:=0; i<4; i++ {
		channels[i] <- nums[i*2]
		channels[i] <- nums[i*2+1]
	}
	
	out := make(chan int, 8)
	var wg sync.WaitGroup

	// TODO: launch 4 square goroutines
	for i:=0; i<4; i++ {
		wg.Add(1)
		go square(channels[i], out, &wg)
		close(channels[i])
	}

	// TODO: close out when all workers done (hint: goroutine + wg.Wait)
	wg.Wait()
	close(out)

	// TODO: collect and print all results from out
	for v := range out {
		fmt.Println(v)
	}
}


// Given a slice of 8 integers, fan-out the work to 4 goroutines (2 items each), have each goroutine square its items, then fan-in all results to a single channel and print them.