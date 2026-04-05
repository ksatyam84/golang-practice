package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// {
//    "data":[
//      {
//        "name":"satyam",
//        "id": 123,
//        "email": "ksatyam@gmail.com"
        
//      } 
//     ]
// }

type PersonInfo struct{
	Name string  `json="name"`
	Id   float32  `json="id"`
	Email string  `json="email`
}
type model struct{
  Data  []PersonInfo "json=`data`"
}
func main(){
     r,err:= os.ReadFile("/Users/kumarsatyam/Desktop/golang/system design/jsont/data.json")
     if(err!=nil){
		fmt.Println(err)
	 }
     data :=&model{}
	 err=json.Unmarshal(r,data)
	 if(err!=nil){
		fmt.Println(err)
	 }
     fmt.Println(data)

	 json.Marshal(data)

	 fmt.Println()
}