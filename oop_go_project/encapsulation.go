package main

import "fmt"

type BankAccount struct {
    owner   string
    balance float64
}

func (b *BankAccount) Deposit(amount float64) {
    if amount > 0 {
        b.balance += amount
    }
}

func (b *BankAccount) GetBalance() float64 {
    return b.balance
}

func main() {
    acc := BankAccount{owner: "Ivan", balance: 1000}
    acc.Deposit(500)
    fmt.Println(acc.GetBalance())
}
