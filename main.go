package main

import (
	"fmt"
)

func main() {
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Println("Random Processing ...")
		}
	}()
}

////// Additional info////////////////////////
// 1. what are anonymous functions !        //
// 2. defer key-word.                       //
//////////////////////////////////////////////
