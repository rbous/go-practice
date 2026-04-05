package main

import (
	"errors"
	"fmt"
	"time"
)

func slowFetch(result chan<- string) {
	time.Sleep(200 * time.Millisecond)
	result <- "data from server"
}

func fetchWithTimeout(timeout time.Duration) (string, error) {
	result := make(chan string, 1)
	go slowFetch(result)
	// TODO: use select to either:
	//   - return the result when it arrives
	//   - return an error after timeout
	select {
		case data := <- result:
			return data, nil
		case <-time.After(timeout):
			return "", errors.New("timeout")
	}
}

func main() {
	// Test 1: should succeed
	v, err := fetchWithTimeout(500 * time.Millisecond)
	fmt.Println(v, err)

	// Test 2: should time out
	v, err = fetchWithTimeout(100 * time.Millisecond)
	fmt.Println(v, err)
}


// Write a function fetchWithTimeout(url string, timeout time.Duration) that simulates a slow HTTP fetch (sleep 200ms 
// then send result on a channel). Use select to return the result if it arrives in time, or an error if it times out.