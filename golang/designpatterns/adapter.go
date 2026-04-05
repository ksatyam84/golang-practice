package main

import "fmt"

// incompatible  interfaces to work together

type PaymentProcessor interface{
   ProcessPayment(amount float64) string
}

type StripeAPI struct{}

func (s *StripeAPI) CreateCharge(cents int) string{
	return fmt.Sprintf("charged %v money",float32(cents)/100)
}

type PayPalAPI struct{}

func (p * PayPalAPI) MakePayment(dollars float64,currency string) string{
   return fmt.Sprintf("payment successfull %v currency %v",dollars,currency)
}

type StripeAdapter struct {
    stripe *StripeAPI
}

func (sa *StripeAdapter) ProcessPayment(amount float64) string {
    cents := int(amount * 100)
    return sa.stripe.CreateCharge(cents)
}

type PayPalAdapter struct{
	payPalAPI  *PayPalAPI
}

func (pa *PayPalAdapter) ProcessPayment(amount float64) string{

    return pa.payPalAPI.MakePayment(amount,"USD");
}
type CheckoutService struct{
	processor PaymentProcessor
}
func (cs * CheckoutService) Checkout(amount float64) {
	println(cs.processor.ProcessPayment(amount))
}
func main(){
    StripeAdapter := &StripeAdapter{ stripe: &StripeAPI{}};
	cs := &CheckoutService{processor: StripeAdapter}
	cs.Checkout(99.99)

	PayPalAdapter := &PayPalAdapter{ payPalAPI: &PayPalAPI{}};
	cs = &CheckoutService{processor: PayPalAdapter }
	cs.Checkout(99.99)
	
}