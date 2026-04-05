package main

import(
	"fmt"
	"math/rand"
)

func getDiceNumber() int {
	a:=rand.Int()
	return a%6 + 1
}

type SnakeLadder struct{
   ladders map[int]int
   snakes map[int]int
   users []*user
}

type user struct{
	name string
	place int
}

func Initialize(users []string) * SnakeLadder{
	ladder := make(map[int]int)
	snake := make(map[int]int)
	var userInfo []*user
    for _,v := range users{
       userInfo = append(userInfo,&user{
		  name : v,
		  place: 1,
	   })
	}

	
    snl := &SnakeLadder{
        ladders: ladder,
		snakes: snake,
		users: userInfo,
	}
	return snl

}

func (snl *SnakeLadder)Play(){
	for{
	   for i,v:=range snl.users{
		    temp:=getDiceNumber()
			if(temp+v.place >100){
             fmt.Println("user ",v.name,"cant run")
			}else if(temp+v.place==100){
		     fmt.Println("user ",v.name," : wins")
			  return
	       }else{
			 newPlace := temp+v.place 
			 n,ok := snl.snakes[newPlace]
			 m,ok2 := snl.ladders[newPlace]
			 if ok{
				newPlace=n
				snl.users[i].place=newPlace
				fmt.Println("user ",v.name," : is at after got cut by sanke : ",v.place)
			 }else if ok2{
				newPlace =m
				snl.users[i].place=newPlace
				fmt.Println("user ",v.name," : is at after ladder : ",v.place)
			 }else{
				snl.users[i].place=newPlace
				fmt.Println("user ",v.name," : is at : ",v.place)
			 }		 
		   }
          
	   }
	}
    
}

func main(){
	users:= []string{"satyam","apurv"}
	snl := Initialize(users)
	ladder := map[int]int{
		5:10,
		14:45,
		66:99,
		35:70,
	}
	snake := map[int]int{
		20:9,
		40:33,
	    95:3,
		63:53,
	}
	snl.ladders=ladder
	snl.snakes=snake
    snl.Play()
}
