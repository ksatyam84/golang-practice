package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)
type Model struct{
    Name string `json:"name"`
    Email string `json:"email"`
    Id    float64  `json:"id`
}


var m map[int]Model

func main() {
  m= make(map[int]Model)
  fmt.Println("Try programiz.pro")
  r:=mux.NewRouter()
  r.HandleFunc("/{id}",CreateUser).Methods("POST")
  err:=http.ListenAndServe(":8080",r)
  if err!=nil {
	 return 
  }
  
}

func CreateUser(w http.ResponseWriter,r * http.Request){
	 var model Model
     err:=json.NewDecoder(r.Body).Decode(&model)
	 if(err!=nil){
		w.WriteHeader(http.StatusBadRequest)
		return
	 }
     vars := mux.Vars(r)
	 id,err:=strconv.Atoi(vars["id"])

	 m[id] = model
     body,_:= json.Marshal(model)
	 w.Write(body)
     
}


// var users map[string]Model

// func main(){
// 	users = make(map[string]Model)
//     r:=mux.NewRouter()
// 	r.HandleFunc("/books",CreateUser).Methods("POST")
// 	err:=http.ListenAndServe(":8081",r)
// 	if(err!=nil){
// 	   log.Fatalf("got error",err)
// 	}

// }

// type Model struct{
// 	Id   float64 `json:"id"`
// 	Name string `json:"name"`
// 	Email string `json:"email"`
// }


// func CreateUser( w http.ResponseWriter, r *http.Request )  {
// 	//  vars := mux.Vars(r)
// 	//  id:= vars["id"]
// 	//  w.Header().Set("Content-Type", "application/json")

// 	 user:=&Model{}
// 	 err:=json.NewDecoder(r.Body).Decode(user)
// 	 if(err!=nil){
// 		fmt.Println(fmt.Sprint(err))
// 		http.Error(w,fmt.Sprint(err),http.StatusBadRequest)
// 		return
// 	 }
// 	 _,ok:=users[fmt.Sprint(user.Id)]
// 	 if(ok){
// 		http.Error(w,"user already existed",http.StatusBadRequest)
// 		return
// 	 }
// 	 users[fmt.Sprint(user.Id)]=*user
//      json.NewEncoder(w).Encode(users[fmt.Sprint(user.Id)])
// 	 w.WriteHeader(http.StatusCreated)
// }