package main
import(
  "fmt"
)
type Node struct{
   key int
   val int
   next *Node
   prev *Node
}

var m map[int]*Node

func deleteNode(node *Node) *Node{
   node.prev=node.next
   node.next.prev= node.prev
   return node
}

var cap int
func Add(node *Node) {
    node.next=head.next
    node.prev=head
    head.next=node
    node.next.prev=node
}
func get(key int) int {
     if _,ok := m[key] ; ok{
        node := deleteNode(m[key])
        Add(node)
        return m[key].val
     }
     return -1
}
var c int
func put(key,val int){
    if _,ok := m[key] ; ok{
        node := deleteNode(m[key])
        node.val=val
        Add(node)
     }else{
       node := &Node{
          key: key,
          val: val,
       }
       Add(node)
       m[key]=node  
       c++    
     }

     if c>cap{
       
      temp:=tail.prev.key
      deleteNode(tail.prev);
     
      delete(m,temp)
     }

}

var head *Node;
var tail *Node;

func Initialiaze(capacity int){
    c=0
    cap=capacity
    m=make(map[int]*Node)
    head=&Node{
      key: -1,
    }
    tail=&Node{
      key: -1,
    }
    head.next=tail
    tail.prev=head
}

func main(){
    Initialiaze(3)
    put(1,1)
    put(2,2)
    put(3,3)
    fmt.Println(get(3))
    put(3,4)
    fmt.Println(get(3))
    put(4,4)

 fmt.Println(get(1))
}