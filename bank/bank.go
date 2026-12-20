package bank

import (
	"fmt"
)

type BankAccount struct {
	AccountNumber      string
	HolderName         string
	Balance            float64
	transactionHistory []string
}

func NewBankAccount(accountNumber, holderName string, initialBalance float64) *BankAccount {
	Account := BankAccount{
		AccountNumber:      accountNumber,
		HolderName:         holderName,
		Balance:            initialBalance,
		transactionHistory: []string{},
	}
	return &Account
}
func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}
	b.Balance += amount
	b.transactionHistory = append(b.transactionHistory, fmt.Sprintf("Deposited %.2f", amount))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}
	if amount > b.Balance {
		return fmt.Errorf("too much withdrawal")
	}
	b.Balance -= amount
	b.transactionHistory = append(b.transactionHistory, fmt.Sprintf("Withdrew %.2f", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
