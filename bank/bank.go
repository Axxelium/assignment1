package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0\"")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if b.Balance < amount {
		return fmt.Errorf("insufficient funds: balance is %.2f", b.Balance)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
