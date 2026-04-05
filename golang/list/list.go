package main

type Node struct {
	a    int
	next *Node
}

func (n *Node) AddNext(head *Node) *Node {
	if head == nil {
		head = n
	} else {
		current := head
		for {
			if current.next == nil {
				break
			}
			current = current.next
		}
		current.next = n
	}
	return head
}

func main() {
	b := &Node{a: 2, next: nil}
	a := &Node{a: 1, next: nil}

	head := a.AddNext(nil)
	head = b.AddNext(head)

	println(a.a)
}
