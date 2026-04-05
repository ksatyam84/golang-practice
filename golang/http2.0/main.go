package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type Model struct{
	Id string "`json=id`"
	Name string "`json=name`"
	Email string "`json=email`"
}

var m map[string]Model

func Initialize() {
	if m==nil{
       m=make(map[string]Model)
	   return
	}
}
func main(){
   r:=mux.NewRouter()
   Initialize()
   r.HandleFunc("/{id}",GetUserById).Methods("GET")
   r.HandleFunc("/users",GetAllUser).Methods("GET")
   r.HandleFunc("/{id}",CreateUser).Methods("POST")
   r.HandleFunc("/{id}",UpdateUser).Methods("PUT")
   r.HandleFunc("/{id}",DeleteUser).Methods("DELETE")

   err:=http.ListenAndServe(":8085",r)
   if err!=nil{
   fmt.Println("cant start",err)
	 return 
   }

}

func UpdateUser(w http.ResponseWriter,r * http.Request){
	vars := mux.Vars(r)
	id:=vars["id"]

	_,ok:=m[id]
	if(!ok){
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("user not present")
		return
	}
     user := &Model{}
	 json.NewDecoder(r.Body).Decode(user)
	 m[id]=*user
	 json.NewEncoder(w).Encode(user)
	 w.WriteHeader(http.StatusOK)
}


func DeleteUser(w http.ResponseWriter,r * http.Request){
	vars := mux.Vars(r)
	id:=vars["id"]
	delete(m,id)
	w.WriteHeader(http.StatusOK)
}


func CreateUser(w http.ResponseWriter,r * http.Request){
	vars := mux.Vars(r)
	id:=vars["id"]

	_,ok:=m[id]
	if(ok){
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("user already present")
		return
	}
     user := &Model{}
	 json.NewDecoder(r.Body).Decode(user)
	 m[id]=*user
	 json.NewEncoder(w).Encode(user)
	 w.WriteHeader(http.StatusOK)
}


func GetAllUser(w http.ResponseWriter,r * http.Request){
	var users []Model
	for _,v := range m{
		users=append(users,v)
	}
	
	err:=json.NewEncoder(w).Encode(users)
	
	if err!=nil{
		w.WriteHeader(http.StatusBadRequest)
		return 
	}

}


func GetUserById(w http.ResponseWriter,r * http.Request){
    vars := mux.Vars(r)
	id:=vars["id"]

	v,ok:=m[id]
	if(!ok){
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("user not present")
		return
	}
     
	err:=json.NewEncoder(w).Encode(v)
	if err!=nil {
       fmt.Println(err)
	}

	 w.WriteHeader(http.StatusOK)
}