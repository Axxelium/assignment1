package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func readFloat(scanner *bufio.Scanner, prompt string) (float64, error) {
	input := readLine(scanner, prompt)
	return strconv.ParseFloat(input, 64)
}

func (b *BankAccount) RunBankMenu(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Bank Menu ---")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")

		choice := readLine(scanner, "> ")

		switch choice {
		case "1":
			amount, err := readFloat(scanner, "Amount: ")
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := b.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f\n", amount)
			}

		case "2":
			amount, err := readFloat(scanner, "Amount: ")
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := b.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f\n", amount)
			}

		case "3":
			fmt.Printf("Account %s (%s) - Balance: %.2f\n", b.AccountNumber, b.HolderName, b.GetBalance())

		case "4":
			if len(b.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			fmt.Println("Transaction history:")
			for i, t := range b.Transactions {
				fmt.Printf("%d. %s\n", i+1, t)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
