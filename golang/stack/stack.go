package main

import "fmt"



type Stack struct{
   item []int
}

func (s * Stack) Push(a int){
    s.item = append(s.item,a)
}

func (s * Stack) Pop(){ 
   s.item = s.item[:len(s.item)-1]
}

func (s * Stack ) Size() int{

	return len(s.item)
}

func (s * Stack) Top() int{
   return s.item[len(s.item)-1]
}

func (s * Stack) IsEmpty() bool{
   return len(s.item)==0
}


func main() {
	s := &Stack{
		item: []int{},
	}
	fmt.Println(s.IsEmpty())
    s.Push(1)
	fmt.Println(s.Top())
	s.Pop()
	
     fmt.Println(s.item)

}
