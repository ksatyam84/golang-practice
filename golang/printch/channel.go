package main

import (
	"fmt"
	"sync"
)

func main() {
	a := make(chan string)
	b := make(chan string)
	c := make(chan string)

	output := ""
	var wg sync.WaitGroup
	times := 3

	wg.Add(3)

	go func() {
		defer wg.Done()
		for i := 0; i < times; i++ {
			<-a
			output += "A"
			b <- "go"
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < times; i++ {
			<-b
			output += "B"
			c <- "go"
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < times; i++ {
			<-c
			output += "C"
			if i < times-1 {
				a <- "go"
			}
		}
	}()

	// start chain
	a <- "go"

	wg.Wait()
	fmt.Println(output) // ABCABCABC
}