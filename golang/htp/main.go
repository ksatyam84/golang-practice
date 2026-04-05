// package main

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"

// 	"github.com/gorilla/mux"
// )

// func main() {
// 	r := mux.NewRouter()

// 	r.HandleFunc("/", GetAllUser).Methods("GET")
// 	r.HandleFunc("/{id}", GetUser).Methods("GET")
// 	r.HandleFunc("/{id}", CreateUser).Methods("POST")
// 	r.HandleFunc("/{id}", UpdateUser).Methods("PUT")
// 	r.HandleFunc("/{id}", DeleteUser).Methods("DELETE")

// 	er := http.ListenAndServe(":8081", r)
// 	if er != nil {
// 		log.Fatalf(er.Error(), "not started")
// 	}
// }

// type User struct {
// 	Id   string `json:"id"`
// 	Name string `json:"name"`
// }

// var users = make(map[string]User)

// func GetUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(users)
// 	w.WriteHeader(http.StatusOK)
// }

// func CreateUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	v := mux.Vars(r)
// 	id := v["id"]
// 	_, ok := users[id]
// 	if ok {
// 		http.Error(w, "user already present", http.StatusBadRequest)
// 	} else {
// 		var user User
// 		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
// 			http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 			return
// 		}
// 		users[id] = user
// 		w.WriteHeader(http.StatusCreated)
// 	}

// }

// func UpdateUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	v := mux.Vars(r)
// 	id := v["id"]
// 	_, ok := users[id]
// 	if ok {
// 		var user User
// 		json.NewDecoder(r.Body).Decode(&user)
// 		users[id] = user
// 		json.NewEncoder(w).Encode(users[id])
// 		w.WriteHeader(http.StatusCreated)

// 	} else {
// 		http.Error(w, "User not existed", http.StatusNotFound)
// 	}
// }

// func DeleteUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	v := mux.Vars(r)
// 	id := v["id"]
// 	delete(users, id)
// 	w.WriteHeader(http.StatusOK)

// }

// func GetAllUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(users)
// 	w.WriteHeader(http.StatusOK)
// }

package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type Model struct{
   Name string `"json:name"`
   Id   string  `"json:id"`
   Author string  `"json:author"`

}

var bookmap map[string]Model 
func main(){
	bookmap = make(map[string]Model)
	bookmap["1"]=Model{
		Name: "satyam",
		Id: "1",
		Author: "satyam",
	}
    r:= mux.NewRouter()
	r.HandleFunc("/books/{id}",GetUser).Methods("GET")
	r.HandleFunc("/books/{id}",InsertUser).Methods("POST")

	err:=http.ListenAndServe(":8081",r)
	if(err!=nil){
		fmt.Println("err",err)
	}

}

func InsertUser( w http.ResponseWriter, r *http.Request){
     vars := mux.Vars(r)
     id:=vars["id"]
	var model *Model
	 json.NewDecoder( r.Body).Decode(model)
     bookmap[id]=*model

}

func GetUser(w http.ResponseWriter, r * http.Request){
	vars := mux.Vars(r)
	id := vars["id"]
	
	book,ok := bookmap[id]
	
	if !ok{
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	bookobject,err := json.Marshal(book)
	if err != nil{
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.Write(bookobject)
    
	w.WriteHeader(http.StatusOK)

}