package services

import (
	"Bank/models"
	"errors"
)

func Login(username, password string) (*models.Account, error) {
	accounts, _ := LoadAccounts()

	for _, account := range accounts {
		if account.Username == username && account.Password == password {
			return &account, nil
		}

	}
	return nil, errors.New("invalid username or password")
}
