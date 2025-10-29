package main

import (
	"fmt"
)

var counter int = 0

func increment() {
	counter++
	//TODO: use WaitGroup to indicate go-routine end.
}

func main() {
	for range 500 {
		// TODO: use WaitGroup to indicate begining of a goroutine.
		go increment()
	}

	//TODO: use waitGroup to wait on all go-routines.
	fmt.Println(counter)
}
