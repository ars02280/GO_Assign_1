package bank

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
		Balance:            0,
		transactionHistory: []string{},
	}
	return &Account
}
