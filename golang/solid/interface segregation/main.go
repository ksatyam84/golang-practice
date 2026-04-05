package main

import (
	"fmt"
)

type  chef interface{
	cook()
	
}

type waiter interface{
	wait()
}

//waiter shouldnt be in chef

type restaurent interface{
   chef
   waiter
}

type ck struct {

}

func (ck *ck) cook(){
	fmt.Println("cook")
}

func (wk *ck) wait(){
	fmt.Println("cook")
}

func main(){
	var a restaurent
   a=&ck{ }
   a.cook()
    
}