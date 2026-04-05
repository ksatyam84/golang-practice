package main

import (
	"encoding/json"
	"fmt"
	"os"
	"log"
)

type Root struct {
    User     User     `json:"user"`
    Orders   []Order  `json:"orders"`
    Metadata Metadata `json:"metadata"`
}

type User struct {
    ID       int      `json:"id"`
    Name     string   `json:"name"`
    Email    string   `json:"email"`
    IsActive bool     `json:"isActive"`
    Roles    []string `json:"roles"`
    Address  Address  `json:"address"`
}

type Address struct {
    Street  string `json:"street"`
    City    string `json:"city"`
    State   string `json:"state"`
    Zipcode string `json:"zipcode"`
}

type Order struct {
    OrderID  string  `json:"orderId"`
    Amount   float64 `json:"amount"`
    Currency string  `json:"currency"`
    Items    []Item  `json:"items"`
    Status   string  `json:"status"`
}

type Item struct {
    ProductID   string  `json:"productId"`
    ProductName string  `json:"productName"`
    Quantity    int     `json:"quantity"`
    Price       float64 `json:"price"`
}

type Metadata struct {
    CreatedAt  string `json:"createdAt"`
    LastLogin  string `json:"lastLogin"`
    LoginCount int    `json:"loginCount"`
}

func main() {
	data, err := os.ReadFile("/Users/kumarsatyam/Desktop/golang/system design/js/data.json")
	if err != nil {
		fmt.Println("reading file error:", err)
		return
	}

	// temp:= Root{}
	// if err := json.Unmarshal(data, &temp); err != nil {
	// 	fmt.Println("error:", err)
	// 	return
	// }

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		log.Fatal(err)
	}

	// user.name
	user := raw["user"].(map[string]any)
	name := user["name"].(string)

	// user.roles[0]
	roles := user["roles"].([]any)
	firstRole := roles[0].(string)

	// orders[0].items[1].productName
	orders := raw["orders"].([]any)
	order0 := orders[0].(map[string]any)
	items := order0["items"].([]any)
	item1 := items[1].(map[string]any)
	productName := item1["productName"].(string)

	// metadata.loginCount (numbers become float64 by default)
	metadata := raw["metadata"].(map[string]any)
	loginCount := int(metadata["loginCount"].(float64))

	fmt.Println(name, firstRole, productName, loginCount)

	
}
