package services

import (
	"Bank/models"
	"errors"
)

func UpdateAccount(updated models.Account) error {
	accounts, _ := LoadAccounts()

	for i, account := range accounts {
		if account.Username == updated.Username {
			accounts[i] = updated
			return SaveAccounts(accounts)
		}
	}

	return errors.New("Account not found")
}
func Deposit(account *models.Account, amount float64) error {
	if amount <= 0 {
		return errors.New("Invalid deposit amount")
	}
	account.Balance += amount
	return UpdateAccount(*account)
}
func Withdraw(account *models.Account, amount float64) error {
	if amount <= 0 {
		return errors.New("Invalid withdraw amount")
	}
	if amount > account.Balance {
		return errors.New("You don't have enough money")
	}
	account.Balance -= amount
	return UpdateAccount(*account)
}

func Transfer(fromUser, toUser string, amount float64) error {
	accounts, _ := LoadAccounts()

	var sender *models.Account
	var receiver *models.Account

	for i, account := range accounts {
		if account.Username == fromUser {
			sender = &accounts[i]
		}
		if account.Username == toUser {
			receiver = &accounts[i]
		}
	}

	if sender == nil {
		return errors.New("Sender not found")
	}
	if receiver == nil {
		return errors.New("Receiver not found")
	}

	if amount <= 0 {
		return errors.New("Invalid transfer amount")
	}
	if amount > sender.Balance {
		return errors.New("You don't have enough money")
	}

	sender.Balance -= amount
	receiver.Balance += amount

	return SaveAccounts(accounts)
}
