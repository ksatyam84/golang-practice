package main

import (
	"fmt"
	"sync"
)

func main() {
	// Create two unbuffered channels for coordination.
	oddCh := make(chan bool,1)
	evenCh := make(chan bool)
	// Use a WaitGroup to ensure the main function waits for all goroutines to finish.
	var wg sync.WaitGroup
	limit := 10

	// Odd number goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= limit; i += 2 {
			<-oddCh            // Wait for signal from even goroutine or initial trigger
			fmt.Println(i)     // Print the odd number
			evenCh <- true     // Signal the even goroutine to proceed
		}
	}()

	// Even number goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 2; i <= limit; i += 2 {
			<-evenCh           // Wait for signal from odd goroutine
			fmt.Println(i)     // Print the even number
			oddCh <- true      // Signal the odd goroutine to proceed
		}
	}()

	// Initial trigger: start the sequence by signaling the odd goroutine
	oddCh <- true

	// Wait for all goroutines to complete
	wg.Wait()
	close(oddCh)
	close(evenCh)
}
