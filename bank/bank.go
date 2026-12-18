package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount > 0 {
		b.Balance += amount
	} else {
		return fmt.Errorf("the amount of deposit must be greater than 0")
	}
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount < 0 {
		return fmt.Errorf("the amount of deposit must be greater than 0")
	}
	if b.Balance < amount {
		return fmt.Errorf("in your balance not enough money")
	}
	b.Balance -= amount
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
