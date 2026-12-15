package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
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
	runing := true
	acc := &BankAccount{AccountNumber: "1", HolderName: "1"}
	reader := bufio.NewScanner(os.Stdin)
	fmt.Println("Bank")
	for runing {
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		reader.Scan()
		read := reader.Text()
		switch read {
		case "1":
			fmt.Println("Deposit")
			fmt.Print("Amount: ")
			reader.Scan()
			amount, _ := strconv.ParseFloat(reader.Text(), 64)
			err := acc.Deposit(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Deposited")
			}
		case "2":
			fmt.Println("Withdraw")
			fmt.Print("Amount: ")
			reader.Scan()
			amount, _ := strconv.ParseFloat(reader.Text(), 64)
			err := acc.Withdraw(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Withdrawn")
			}
		case "3":
			fmt.Println("Balance")
			fmt.Println(acc.GetBalance())
		case "4":
			fmt.Println("History")
			for _, t := range acc.Transactions {
				fmt.Println(t)
			}
		case "0":
			runing = false
		default:
			fmt.Println("wrong")
		}
	}
}
