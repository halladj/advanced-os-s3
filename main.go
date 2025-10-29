package main

import (
	"fmt"
	"sync"
)

var counter int = 0
var wg sync.WaitGroup

func increment() {
	counter++
	wg.Done()
}

func main() {
	for range 500 {
		wg.Add(1)
		go increment()
	}

	wg.Wait()
	fmt.Println(counter)
}
