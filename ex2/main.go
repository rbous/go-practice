package main

import "fmt"

func producer(ch chan<- int) {
	// TODO: send integers 1 to 10
	// TODO: close the channel when done
	defer close(ch)
	for i := 1; i <= 10; i++ {
		ch <- i
	}
}

func consumer(ch <-chan int) {
	// TODO: receive from ch until closed
	// TODO: print each value * 2
	for i := range ch {
		fmt.Println(i * 2)
	}
}

func main() {
	ch := make(chan int) // unbuffered
	// TODO: run producer and consumer
	// Hint: one must be a goroutine
	go producer(ch)
	consumer(ch)
}