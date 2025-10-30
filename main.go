package main

import (
	"fmt"
)

//TODO: declare WaitGroup var

func main() {
	//TODO: increment wait counter.
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Println("Random Processing ...")
		}
	}()
	//TODO: decrement the wait counter.

	//TODO: wait.
}

////// Additional info////////////////////////
// 1. what are anonymous functions !        //
// 2. defer key-word.                       //
//////////////////////////////////////////////
