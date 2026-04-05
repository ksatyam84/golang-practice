package main

import (
	"math"
	"sync"
)

func test(c chan string, wg *sync.WaitGroup) {

	for msg := range c {
		println(msg)
	}
	wg.Done()
}

func main() {
	c := make(chan string)

	go func() {
		c <- "hello"
		close(c)
	}()

	println(math.Sqrt(5))

	var wg sync.WaitGroup
	wg.Add(1)
	go test(c, &wg)
	// Optional: close channel to end range loop
	wg.Wait()

}
