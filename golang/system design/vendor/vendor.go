// Functional Requirements

// The vending machine should:

// Display available products with price and quantity.

// Allow users to select a product.

// Accept coins (e.g., 1, 5, 10, 25).

// Track inserted money.

// Dispense the selected product if sufficient money is inserted.

// Return change if excess money is inserted.

// Refund money if the transaction is cancelled.

// If:

// The product is out of stock → show “Out of Stock”.

// Inserted money is insufficient → prompt for more money.

// Exact change cannot be provided → cancel transaction and refund.

// The machine should support multiple products
package main

import (
	"fmt"
	"sync"
)

type Model struct{
  productID string
  price float64
  productNmae string
  stock int
}

type Vendor struct{
	m map[string]Model
}
var v  *Vendor 

func Initialize() *Vendor{
   if v==nil{
	 m:= make(map[string]Model)
	 return  &Vendor{
		m: m,
	 }
   }
   return v
}

func (v *Vendor) AddProduct(id , productNmae string, price float64 ){
     p:=Model{
		productID: id,
		productNmae: productNmae,
		price: price,
		stock: 1,
	 }
     
	 v.m[id]=p
}

var m sync.Mutex
func (v *Vendor) GetItem(id string){
	defer m.Unlock()
    m.Lock()
	if v.m[id].stock >0{
		val:= v.m[id]
		val.stock --
        v.m[id]=val
        fmt.Println("got the procut",id,v.m[id].productNmae)
		return
	}
    fmt.Println("Out of stock")
	
}

func main(){
    v:=Initialize()
	fmt.Println(v)
	v.AddProduct("1","biscuit",64.0)
	v.AddProduct("2","cold drink",64.0)
    v.GetItem("1")
	v.GetItem("1")
}