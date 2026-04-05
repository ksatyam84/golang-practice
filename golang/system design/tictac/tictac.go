package main

import (
	"fmt"
)

type Model struct{
	tictacmatrix [3][3]int
}
func InitializeMatrix() *Model{

  a:=[3][3]int{}
  for i:=0;i<=2;i++{
	for j:=0;j<=2;j++{
		a[i][j]=-1;
	}
  }
  return &Model{
	 tictacmatrix: a,
  }
}
//   0 1 2
// 0 
// 1
// 2
func  (m *Model) DoesPlayerwin(player string) bool{
	fmt.Println(m.tictacmatrix[2][2])
    a:=0;
	if(player == "B"){
       a=1
	}
   for i:=0;i< len(m.tictacmatrix);i++{
	 c:=0
	 r:=0
	for j:=0;j<len(m.tictacmatrix[0]);j++{
        if m.tictacmatrix[i][j]==a{
			c++
		}
		if m.tictacmatrix[j][i]==a{
			r++
		}
	}
	if c==3{
		return true
	}
	if r==3{
		return true
	}
   }
   
   c:=0
   for i:=0;i<len(m.tictacmatrix);i++{
      if m.tictacmatrix[i][i]==a {
		c++
	  }
   }
   if c==3{
	 return true
   }
   c=0
   j:=2
   for i:=0;i<len(m.tictacmatrix);i++{
      if m.tictacmatrix[i][j]==a {
		c++
	  }
	  j--
   }
   if c==3{
	 return true
   }
   return false
}
//player a 0
// player b 1
func main(){
    m:=InitializeMatrix()
	m.tictacmatrix[0][0]=0
	m.tictacmatrix[1][1]=0
	m.tictacmatrix[2][2]=0
	if(m.DoesPlayerwin("A")){
		fmt.Println("player A wins")
	}
	m.tictacmatrix[0][0]=1
	m.tictacmatrix[0][1]=1
	m.tictacmatrix[0][2]=0
	if(m.DoesPlayerwin("B")){
		fmt.Println("player B wins")
	}
}