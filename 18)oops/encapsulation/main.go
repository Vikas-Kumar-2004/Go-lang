package main

import "fmt"

type BankAccount struct {
	balance float64 // private (unexported)
}

// Setter method
func (b *BankAccount) Deposit(amount float64) {
	b.balance += amount
}

// Getter method
func (b BankAccount) Balance() float64 {
	return b.balance
}

func main() {
	acc := BankAccount{}
	acc.Deposit(1000)

	fmt.Println(acc.Balance())
}