package main

import (
	"Bank/services"
	"fmt"
)

func main() {
	var user, pass string

	fmt.Print("Username: ")
	fmt.Scanln(&user)

	fmt.Print("Password: ")
	fmt.Scanln(&pass)

	account, err := services.Login(user, pass)

	if err != nil {
		fmt.Println("Login failed:", err)
		return
	} else {
		fmt.Printf("Welcome back, %s!", account.Username)
	}

	for {
		fmt.Println("\n1. Check Balancing")
		fmt.Println("2. Deposit")
		fmt.Println("3. Withdraw")
		fmt.Println("4. Sent Money")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Choose: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			fmt.Println("Checking balance...")
			fmt.Printf("Your balance is: $%.2f\n", account.Balance)
		case 2:
			var amount float64
			fmt.Print("Deposit amount: ")
			fmt.Scanln(&amount)
			err := services.Deposit(account, amount)
			if err != nil {
				fmt.Println("Deposit failed:", err)
			} else {
				fmt.Println("Deposit successful!")
			}
		case 3:
			var amount float64
			fmt.Print("Withdraw amount: ")
			fmt.Scanln(&amount)
			err := services.Withdraw(account, amount)
			if err != nil {
				fmt.Println("Withdraw failed:", err)
			} else {
				fmt.Println("Withdraw successful!")
			}
		case 4:
			var amount float64
			fmt.Print("Transfer amount: ")
			fmt.Scanln(&amount)
			var receiver string
			fmt.Print("Receiver: ")
			fmt.Scanln(&receiver)
			err := services.Transfer(account.Username, receiver, amount)
			if err != nil {
				fmt.Println("Transfer failed:", err)
			} else {
				updatedAccount, _ := services.Login(account.Username, account.Password)
				account = updatedAccount
				fmt.Println("Transfer completed.")
			}
		case 5:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
