// // You can edit this code!
// // Click here and start typing.
// package main

// import (
// 	"fmt"
// 	"sync"
// )

// var MAX_SIZE int

// type broker struct {
// 	buffer []int
// 	p      int
// 	c      int
// 	count  int
// }
// var l *sync.Mutex
// var once sync.Once
// var instance *broker
// var count int

// // 0 1 2 3 4  5
// // 1 1 1 1 1
// func Brokermaster() *broker {
// 	once.Do(func() {
// 		instance = &broker{
// 			buffer: make([]int, MAX_SIZE),
// 			p:      0,
// 			c:      0,
// 			count:  0,
// 		}
// 	})

// 	return instance
// }
// func (broker *broker) producer(val int) {

// 	l.Lock()

// 	if count >= 10 {
// 		fmt.Println("buffer is full trey again")
// 		l.Unlock()
// 		return
// 	}
// 	broker.buffer[(broker.p % MAX_SIZE)] = val
// 	fmt.Println(broker.buffer[(broker.p % MAX_SIZE)])
// 	broker.p++
// 	count++
//     l.Unlock()
// }
// func (broker *broker) consumer() {

// 	l.Lock()
// 	if count == 0 {
// 		fmt.Println("buffer is empty try again")
// 		l.Unlock()
// 		return
// 	}
// 	fmt.Println(broker.buffer[(broker.c % MAX_SIZE)])
// 	broker.c++
// 	count--
// 	l.Unlock()
// }

// func main() {
// 	l= &sync.Mutex{}
// 	MAX_SIZE = 10
// 	broker := Brokermaster()
// 	for i := 0; i < 10; i++ {
// 		broker.producer(i)
// 	}
// 	for i := 0; i < 2; i++ {
// 		broker.consumer()
// 	}
// 	for i := 0; i < 10; i++ {
// 		broker.producer(i)
// 	}
// 	for i := 0; i < 10; i++ {
// 		broker.consumer()
// 	}

// }

// 0 1 2
package main

import "fmt"

type KafkaManager struct{
	cc int
	pc int
	queue []int
	maxSize int
}

var km *KafkaManager
var elements int

func Initialize(maxSize int) *KafkaManager{
	if km!=nil {
       return km
	}
    elements=0
	q:= make([]int,maxSize)
	km=&KafkaManager{
		cc: 0,
		pc: 0,
		queue: q,
		maxSize: maxSize,
	}

	return km
}

func (km *KafkaManager) Consumer(){
	fmt.Println(elements,"hi")
	if elements==0{
		fmt.Println("elements full")
		return
	}
	fmt.Println(km.queue[km.cc % km.maxSize])
	km.cc++
	elements--
}

// 1 2 3 
func (km *KafkaManager) Producer(key int){
   if elements == km.maxSize{
	 fmt.Println( "queue full" )
	 return
   }
   km.queue[km.pc%km.maxSize]=key
   km.pc++
   elements++
}

func main(){
   km=Initialize(3)
   km.Producer(1)
   km.Producer(1)
   km.Producer(1)
   km.Producer(1)
   km.Consumer()
   km.Consumer()
   km.Consumer()
   km.Consumer()
}
