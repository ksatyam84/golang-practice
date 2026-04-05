package main

import (
	"fmt"
	"sync"
)

func main() {
	// Channels to coordinate the order: a -> b -> c -> a
	chA := make(chan bool,1)
	chB := make(chan bool)
	chC := make(chan bool)

	var wg sync.WaitGroup
	wg.Add(3)

	// Goroutine A
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			<-chA // Wait for turn
			fmt.Print("a")
			chB <- true // Signal B
		}
	}()

	// Goroutine B
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			<-chB // Wait for A
			fmt.Print("b")
			chC <- true // Signal C
		}
	}()

	// Goroutine C
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			<-chC // Wait for B
			fmt.Print("c ")
			chA <- true // Signal A to start next round
		}
	}()

	// Start the chain
	chA <- true
	wg.Wait()
	fmt.Println()
}
// Output: abc abc abc 
