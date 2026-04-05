// Online Go compiler to run Golang program online
// Print "Try programiz.pro" message



package main
import (
    "fmt"
    "sort"
)
type liftManager struct{
    name string
    upperLift []int
    lowerLift []int
}

var liftGoing string

// 0,1,2,3,4,5,6
func (lm *liftManager) insert(floors []int,curFloor int){
    for i:=0;i<len(floors);i++{
        if floors[i]>curFloor{
            lm.upperLift=append(lm.upperLift,floors[i]);
        }else if floors[i]<curFloor{
            lm.lowerLift=append(lm.lowerLift,floors[i]);
        }else if(floors[i]==curFloor && liftGoing =="UP"){
             lm.upperLift=append(lm.upperLift,floors[i]);
        }else{
            lm.lowerLift=append(lm.lowerLift,floors[i]);
        }
    }
    sort.Slice(lm.upperLift,func ( i int, j int) bool{
        if lm.upperLift[i]<lm.upperLift[j]{
            return true
        }
        return false
    })
    sort.Slice(lm.lowerLift,func (i int,j int) bool{
        if lm.lowerLift[i]>lm.lowerLift[j]{
            return true
        }
        return false
    })
}

func (lm *liftManager) Play(){
    if(liftGoing == "Idle"){
        return;
    }
    if(liftGoing == "UP"){
        for i:=0;i<len(lm.upperLift);i++{
            fmt.Println("going up cuurently at this floor",lm.upperLift[i])
        }
        for i:=0;i<len(lm.lowerLift);i++{
            fmt.Println("going down cuurently at this floor",lm.lowerLift[i])
        }
    }
    if(liftGoing == "Down"){
         for i:=0;i<len(lm.lowerLift);i++{
            fmt.Println("going down cuurently at this floor",lm.lowerLift[i])
        }
         for i:=0;i<len(lm.upperLift);i++{
            fmt.Println("going up cuurently at this floor",lm.upperLift[i])
        }
    }
    lm.lowerLift=[]int{}
    lm.upperLift=[]int{}
}

// ->
// 3 ,-> 
// sort in 
// assecinding
// 3,4,5,6


// descending
// 2,1

// 

// <-
var lm *liftManager 
func Initialize() {
    if lm !=nil{
        return 
    }
    upperl :=[]int{}
    lowerl := []int{}
    lm=&liftManager{
         name: "building A",
         upperLift : upperl,
         lowerLift : lowerl,
    }
}
func main() {
  fmt.Println("Try programiz.pro")
  Initialize()
  floors:=[]int{0,1,2,3,4,5,6}
  liftGoing = "UP"
  lm.insert(floors,3)
  lm.Play()
}