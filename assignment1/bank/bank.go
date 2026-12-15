package bank

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprint("Deposit ", amount))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > b.Balance {
		return errors.New("not enough money")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprint("Withdraw ", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func Runbank() {

}