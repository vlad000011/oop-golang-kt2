package main

import "fmt"

type PaymentMethod interface {
    Pay(amount float64)
}

type Card struct{}

func (c Card) Pay(amount float64) {
    fmt.Println("Оплата картой:", amount)
}

type PayPal struct{}

func (p PayPal) Pay(amount float64) {
    fmt.Println("Оплата через PayPal:", amount)
}

func ProcessPayment(p PaymentMethod, amount float64) {
    p.Pay(amount)
}

func main() {
    ProcessPayment(Card{}, 100)
    ProcessPayment(PayPal{}, 200)
}
