package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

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
