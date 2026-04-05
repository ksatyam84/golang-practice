package main

import "fmt"

type Observer interface {
	Notify(message string)
}

type NewsAgency struct {
	subscribers []Observer
}

func (n *NewsAgency) Subscribe(observer Observer) {
	n.subscribers = append(n.subscribers, observer)
}

type Customer struct {
	name string
}

func (c *Customer) Notify(message string) {
	fmt.Printf("notified %v to %v ", message, c.name)
}

func (n *NewsAgency) PublishMessage(message string) {
	for _, v := range n.subscribers {
		v.Notify(message)
	}
}

func main() {
	alice := &Customer{
		name: "alice",
	}
	bob := &Customer{
		name: "bob",
	}
	n := &NewsAgency{
		subscribers: []Observer{},
	}
	n.Subscribe(alice)
	n.Subscribe(bob)
	n.PublishMessage("hola")
}
