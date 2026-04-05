package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func hash(file string, sem chan struct{}, result chan<- string, wg *sync.WaitGroup, rand *rand.Rand) {
	defer wg.Done()
	sem <- struct{}{}
	defer func() { <-sem }()
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(101)+50))
	result <- fmt.Sprintf("%s %x", file, sha256.Sum256([]byte(file)))
}

func main() {
	// 10 files
	// send to hash
	// buffered channel of strings :  make(string chan, 3)

	files := []string{"file1", "file2", "file3", "file4", "file5", "file6", "file7", "file8", "file9", "file10"}
	var wg sync.WaitGroup
	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	sem := make(chan struct{}, 3)
	result := make(chan string)

	for i := range files {
		wg.Add(1)
		go hash(files[i], sem, result, &wg, random)
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	for v := range result {
		fmt.Println(v)
	}
}
